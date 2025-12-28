// Package registry provides an interface for retrieving registry credentials.
// MVP: anonymous access only. Future: keychain, docker config, etc.
package registry

import (
	"context"
	"errors"
)

// ErrCredentialsNotFound is returned when credentials are not found.
var ErrCredentialsNotFound = errors.New("credentials not found")

// Credentials represents registry authentication credentials.
type Credentials struct {
	Username string
	Password string
	Token    string // For token-based auth
}

// Provider is the interface for retrieving registry credentials.
type Provider interface {
	// CredentialsFor retrieves credentials for a registry host.
	CredentialsFor(ctx context.Context, registryHost string) (*Credentials, error)
}

// AnonymousProvider is a Provider that always returns ErrCredentialsNotFound.
type AnonymousProvider struct{}

// CredentialsFor always returns ErrCredentialsNotFound.
func (a *AnonymousProvider) CredentialsFor(ctx context.Context, registryHost string) (*Credentials, error) {
	return nil, ErrCredentialsNotFound
}


