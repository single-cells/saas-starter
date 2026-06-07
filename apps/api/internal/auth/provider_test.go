package auth

import "testing"

func TestEmptyRegistryHasNoOAuthProviders(t *testing.T) {
	registry := NewRegistry()
	if len(registry.Names()) != 0 {
		t.Fatal("empty registry must not expose OAuth providers")
	}
	if _, ok := registry.Get("google"); ok {
		t.Fatal("unregistered provider must not be returned")
	}
}
