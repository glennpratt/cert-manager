package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"text/template"
)

const (
	registryTemplate = `// This file is auto generated, DO NOT EDIT.
package libdnsregistry

import (
	{{- range .}}
	{{.ModuleAlias}} "{{.ModulePath}}"
	{{- end}}
)

var registry = RegistryStore{
	{{- range .}}
	"{{.Name}}": &RegistryProvider{
		Init: func(conf [][]byte) (Provider, error) {
			return initProvider[{{.ModuleAlias}}.Provider](conf)
		},
	},
	{{- end}}
}
`
)

type providerSource struct {
	Repo              string `json:"repo"`
	ModulePath        string `json:"module_path"`
	LibdnsRequirement string `json:"libdns_requirement"`
	Status            string `json:"status"`
	Reason            string `json:"reason"`
}

type providerTemplate struct {
	Name        string
	ModuleAlias string
	ModulePath  string
}

func main() {
	args := os.Args[1:]
	if len(args) < 3 {
		panic("Usage: go run generate code <json path> <output path> [extra json path...]")
	}

	// The first list is the libdns org compatibility scan. Extra lists add
	// providers that live outside the libdns org; they must not reuse a name.
	providers, err := readProviders(args[1])
	if err != nil {
		panic(err)
	}
	seen := map[string]string{}
	for _, p := range providers {
		seen[p.Repo] = args[1]
	}
	for _, path := range args[3:] {
		extra, err := readProviders(path)
		if err != nil {
			panic(err)
		}
		for _, p := range extra {
			if prev, ok := seen[p.Repo]; ok {
				panic(fmt.Sprintf("provider %q from %s is already defined in %s", p.Repo, path, prev))
			}
			seen[p.Repo] = path
			providers = append(providers, p)
		}
	}
	sort.SliceStable(providers, func(i, j int) bool { return providers[i].Repo < providers[j].Repo })

	filteredProviders := []providerTemplate{}
	re := regexp.MustCompile(`[^a-z0-9]`)
	for _, provider := range providers {
		if provider.Status == "compatible" {
			filteredProviders = append(filteredProviders, providerTemplate{
				Name:        provider.Repo,
				ModulePath:  provider.ModulePath,
				ModuleAlias: fmt.Sprintf("libdns%s", re.ReplaceAllString(provider.Repo, `_`)),
			})
		}
	}

	switch args[0] {
	case "code":
		generateCode(args[2], filteredProviders)

	default:
		panic("type not supported")
	}
}

func readProviders(path string) ([]providerSource, error) {
	listJSON, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var providers []providerSource
	if err := json.Unmarshal(listJSON, &providers); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	return providers, nil
}

func generateCode(path string, providers []providerTemplate) {
	registryTpl, err := template.New("libdns").Parse(registryTemplate)
	if err != nil {
		panic(err)
	}

	content := &bytes.Buffer{}
	if err := registryTpl.Execute(content, providers); err != nil {
		panic(err)
	}

	//nolint:gosec,mnd
	if err := os.WriteFile(path, content.Bytes(), 0o644); err != nil {
		panic(err)
	}
}
