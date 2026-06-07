package auth

import (
	"context"
	"errors"
)

var ErrProviderNotConfigured = errors.New("authentication provider is not configured")

type Identity struct {
	Provider       string
	ProviderUserID string
	Email          string
	DisplayName    string
	Profile        map[string]any
}

// OAuthProvider is the extension boundary for Google, GitHub, Microsoft, and
// other authorization-code providers. Local password authentication remains
// implemented by the account service and shares the same user/session model.
type OAuthProvider interface {
	Name() string
	AuthorizationURL(state, redirectURI string) (string, error)
	Exchange(ctx context.Context, code, redirectURI string) (Identity, error)
}

type Registry struct {
	providers map[string]OAuthProvider
}

func NewRegistry(providers ...OAuthProvider) *Registry {
	registry := &Registry{providers: make(map[string]OAuthProvider, len(providers))}
	for _, provider := range providers {
		registry.providers[provider.Name()] = provider
	}
	return registry
}

func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.providers))
	for name := range r.providers {
		names = append(names, name)
	}
	return names
}

func (r *Registry) Get(name string) (OAuthProvider, bool) {
	provider, ok := r.providers[name]
	return provider, ok
}
