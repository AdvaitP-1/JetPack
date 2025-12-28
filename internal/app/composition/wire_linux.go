//go:build linux

package composition

import (
	"github.com/jetpack-io/jetpack/internal/domain/backend"
	"github.com/jetpack-io/jetpack/internal/observability/logging"
	linuxbackend "github.com/jetpack-io/jetpack/internal/platform/linux/backend"
	"github.com/jetpack-io/jetpack/internal/storage/paths"
)

// wirePlatformBackend wires the Linux native backend on Linux systems.
func wirePlatformBackend(layout *paths.Layout, logger *logging.Logger) (backend.ExecutionBackend, error) {
	logger.Info("Initializing Linux native backend")
	return linuxbackend.NewLinuxNativeBackend(layout)
}


