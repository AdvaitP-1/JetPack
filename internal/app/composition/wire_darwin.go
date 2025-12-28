//go:build darwin

package composition

import (
	"github.com/jetpack-io/jetpack/internal/domain/backend"
	"github.com/jetpack-io/jetpack/internal/observability/logging"
	darwinvm "github.com/jetpack-io/jetpack/internal/platform/darwin/vm"
	"github.com/jetpack-io/jetpack/internal/storage/paths"
)

// wirePlatformBackend wires the macOS VM backend on Darwin systems.
func wirePlatformBackend(layout *paths.Layout, logger *logging.Logger) (backend.ExecutionBackend, error) {
	logger.Info("Initializing macOS VM backend with Lima")
	logger.Info("Lima VM provides Linux environment on macOS")
	return darwinvm.NewVMLinuxBackend("default")
}


