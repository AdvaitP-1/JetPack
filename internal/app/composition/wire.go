// Package composition provides dependency injection wiring.
// All service construction happens here in one place.
package composition

import (
	"fmt"

	"github.com/jetpack-io/jetpack/internal/app/controlplane"
	"github.com/jetpack-io/jetpack/internal/domain/scheduler"
	"github.com/jetpack-io/jetpack/internal/observability/logging"
	"github.com/jetpack-io/jetpack/internal/platform/detect"
	"github.com/jetpack-io/jetpack/internal/storage/paths"
)

// Services contains all wired dependencies.
type Services struct {
	ControlPlane *controlplane.ControlPlane
	Layout       *paths.Layout
	Logger       *logging.Logger
}

// Wire wires up all dependencies based on the platform.
func Wire() (*Services, error) {
	// Create logger
	logger := logging.NewLogger(logging.LevelInfo, nil, nil)

	// Create layout
	layout, err := paths.NewLayout("")
	if err != nil {
		return nil, fmt.Errorf("create layout: %w", err)
	}

	// Detect platform
	platform, err := detect.Detect()
	if err != nil {
		return nil, fmt.Errorf("detect platform: %w", err)
	}

	logger.Info("Platform detected", "os", platform.OS, "arch", platform.Arch)

	// Select backend based on platform (implemented in platform-specific wire files)
	executionBackend, err := wirePlatformBackend(layout, logger)
	if err != nil {
		return nil, fmt.Errorf("wire backend: %w", err)
	}

	// Create scheduler
	localNode := scheduler.Node{
		ID:     "local",
		Name:   "Local Node",
		OS:     platform.OS,
		Arch:   platform.Arch,
		HasGPU: platform.HasNVIDIA,
		Online: true,
	}
	sched := scheduler.NewLocalOnlyScheduler(localNode)

	// Create control plane
	cp, err := controlplane.NewControlPlane(executionBackend, sched)
	if err != nil {
		return nil, fmt.Errorf("create control plane: %w", err)
	}

	return &Services{
		ControlPlane: cp,
		Layout:       layout,
		Logger:       logger,
	}, nil
}

// wirePlatformBackend is implemented in platform-specific files:
// - wire_linux.go (//go:build linux)
// - wire_darwin.go (//go:build darwin)
// - wire_windows.go (//go:build windows)

