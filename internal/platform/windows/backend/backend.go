//go:build windows

// Package backend provides a stub Windows backend.
// Windows support is not implemented in MVP but the architecture supports future addition.
package backend

import (
	"context"

	"github.com/jetpack-io/jetpack/internal/domain/backend"
	"github.com/jetpack-io/jetpack/internal/domain/instance"
	"github.com/jetpack-io/jetpack/internal/domain/project"
)

// WindowsBackend implements the ExecutionBackend interface for Windows.
type WindowsBackend struct{}

// NewWindowsBackend creates a new Windows backend.
func NewWindowsBackend() *WindowsBackend {
	return &WindowsBackend{}
}

// Name returns the backend name.
func (b *WindowsBackend) Name() string {
	return "windows"
}

// Build returns ErrPlatformNotSupported.
func (b *WindowsBackend) Build(ctx context.Context, proj *project.Project) (*project.BuildArtifact, error) {
	return nil, backend.ErrPlatformNotSupported
}

// Run returns ErrPlatformNotSupported.
func (b *WindowsBackend) Run(ctx context.Context, runSpec *instance.RunSpec) (*instance.Instance, error) {
	return nil, backend.ErrPlatformNotSupported
}

// Stop returns ErrPlatformNotSupported.
func (b *WindowsBackend) Stop(ctx context.Context, instanceID instance.InstanceID, options instance.StopOptions) error {
	return backend.ErrPlatformNotSupported
}

// GetStats returns ErrPlatformNotSupported.
func (b *WindowsBackend) GetStats(ctx context.Context, instanceID instance.InstanceID) (*instance.Stats, error) {
	return nil, backend.ErrPlatformNotSupported
}

// List returns ErrPlatformNotSupported.
func (b *WindowsBackend) List(ctx context.Context) ([]*instance.Instance, error) {
	return nil, backend.ErrPlatformNotSupported
}

// Close does nothing.
func (b *WindowsBackend) Close() error {
	return nil
}

var _ backend.ExecutionBackend = (*WindowsBackend)(nil)


