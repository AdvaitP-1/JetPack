//go:build windows

package composition

import (
	"github.com/jetpack-io/jetpack/internal/domain/backend"
	"github.com/jetpack-io/jetpack/internal/observability/logging"
	windowsbackend "github.com/jetpack-io/jetpack/internal/platform/windows/backend"
	"github.com/jetpack-io/jetpack/internal/storage/paths"
)

// wirePlatformBackend wires the Windows backend stub on Windows systems.
func wirePlatformBackend(layout *paths.Layout, logger *logging.Logger) (backend.ExecutionBackend, error) {
	logger.Warn("Windows platform is not supported in MVP")
	return windowsbackend.NewWindowsBackend(), nil
}


