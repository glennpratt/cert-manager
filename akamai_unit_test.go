package main

import (
	"testing"

	"github.com/cert-manager/cert-manager/pkg/acme/webhook/apis/acme/v1alpha1"
	akamai "github.com/glennpratt/libdns-akamai"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

// TestGetProviderAkamaiFromSecret checks that EdgeGrid credentials stored
// under the Akamai provider's JSON keys in a Secret reach the provider.
func TestGetProviderAkamaiFromSecret(t *testing.T) {
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "akamai-creds", Namespace: "cert-manager"},
		Data: map[string][]byte{
			"host":          []byte("akab-host.luna.akamaiapis.net"),
			"client_token":  []byte("akab-client-token"),
			"client_secret": []byte("client-secret"),
			"access_token":  []byte("akab-access-token"),
		},
	}
	solver := &libdnsSolver{client: fake.NewSimpleClientset(secret)}
	ch := &v1alpha1.ChallengeRequest{
		ResolvedFQDN:      "_acme-challenge.example.com.",
		ResolvedZone:      "example.com.",
		ResourceNamespace: "cert-manager",
		Config:            challengeConfigJSON(t, "akamai", "akamai-creds", "", 0),
	}

	provider, zone, _, err := solver.getProvider(ch)
	if err != nil {
		t.Fatalf("getProvider failed: %v", err)
	}
	p, ok := provider.(*akamai.Provider)
	if !ok {
		t.Fatalf("expected *akamai.Provider, got %T", provider)
	}
	if p.Host != "akab-host.luna.akamaiapis.net" || p.ClientToken != "akab-client-token" ||
		p.ClientSecret != "client-secret" || p.AccessToken != "akab-access-token" {
		t.Fatalf("credentials not applied: %+v", p)
	}
	if zone != "example.com" {
		t.Fatalf("unexpected zone %q", zone)
	}
}
