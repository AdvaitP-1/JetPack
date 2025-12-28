// Package secrets provides an interface for retrieving secrets.
// MVP: environment variables only. Future: keychain integration, vault, etc.
package secrets

import (
	"context"
	"errors"
)

// SecretKey is a unique identifier for a secret.
type SecretKey string

// ErrSecretNotFound is returned when a secret is not found.
var ErrSecretNotFound = errors.New("secret not found")

// Provider is the interface for retrieving secrets.
type Provider interface {
	// Get retrieves a secret by key.
	Get(ctx context.Context, key SecretKey) (value string, err error)
}

// NoopProvider is a Provider that always returns ErrSecretNotFound.
type NoopProvider struct{}

// Get always returns ErrSecretNotFound.
func (n *NoopProvider) Get(ctx context.Context, key SecretKey) (string, error) {
	return "", ErrSecretNotFound
}

// EnvVarProvider retrieves secrets from environment variables.
type EnvVarProvider struct {
	envFunc func(string) string // Injected for testing
}

// NewEnvVarProvider creates a new EnvVarProvider that reads from os.Getenv.
func NewEnvVarProvider(envFunc func(string) string) *EnvVarProvider {
	return &EnvVarProvider{envFunc: envFunc}
}

// Get retrieves a secret from an environment variable.
func (e *EnvVarProvider) Get(ctx context.Context, key SecretKey) (string, error) {
	value := e.envFunc(string(key))
	if value == "" {
		return "", ErrSecretNotFound
	}
	return value, nil
}


