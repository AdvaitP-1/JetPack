package paths

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jetpack-io/jetpack/internal/domain/instance"
)

type Layout struct {
	root string
}

func NewLayout(root string) (*Layout, error) {
	if root == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("get home directory: %w", err)
		}
		root = filepath.Join(homeDir, ".jetpack")
	}

	return &Layout{root: root}, nil
}

// Root returns the root directory.
func (l *Layout) Root() string {
	return l.root
}

// CacheDir returns the cache directory.
func (l *Layout) CacheDir() string {
	return filepath.Join(l.root, "cache")
}

// RootfsCacheDir returns the rootfs cache directory.
func (l *Layout) RootfsCacheDir() string {
	return filepath.Join(l.CacheDir(), "rootfs")
}

// RootfsCachePath returns the path for a cached rootfs by digest.
func (l *Layout) RootfsCachePath(digest string) string {
	return filepath.Join(l.RootfsCacheDir(), digest)
}

// StateDir returns the state directory.
func (l *Layout) StateDir() string {
	return filepath.Join(l.root, "state")
}

// InstancesStateDir returns the instances state directory.
func (l *Layout) InstancesStateDir() string {
	return filepath.Join(l.StateDir(), "instances")
}

// InstanceStatePath returns the path to an instance's state file.
func (l *Layout) InstanceStatePath(id instance.InstanceID) string {
	return filepath.Join(l.InstancesStateDir(), string(id)+".json")
}

// ProjectsStateFile returns the path to the projects state file.
func (l *Layout) ProjectsStateFile() string {
	return filepath.Join(l.StateDir(), "projects.json")
}

// LogsDir returns the logs directory.
func (l *Layout) LogsDir() string {
	return filepath.Join(l.root, "logs")
}

// InstanceLogPath returns the path to an instance's combined log file.
func (l *Layout) InstanceLogPath(id instance.InstanceID) string {
	return filepath.Join(l.LogsDir(), string(id)+".log")
}

// InstanceStdoutLogPath returns the path to an instance's stdout log file.
func (l *Layout) InstanceStdoutLogPath(id instance.InstanceID) string {
	return filepath.Join(l.LogsDir(), string(id)+".stdout.log")
}

// InstanceStderrLogPath returns the path to an instance's stderr log file.
func (l *Layout) InstanceStderrLogPath(id instance.InstanceID) string {
	return filepath.Join(l.LogsDir(), string(id)+".stderr.log")
}

// VMDir returns the VM directory (macOS only).
func (l *Layout) VMDir() string {
	return filepath.Join(l.root, "vm")
}

// VMImagePath returns the path to the VM image.
func (l *Layout) VMImagePath() string {
	return filepath.Join(l.VMDir(), "image.img")
}

// VMSocketPath returns the path to the VM vsock socket.
func (l *Layout) VMSocketPath() string {
	return filepath.Join(l.VMDir(), "jetpackd.sock")
}

// EnsureDirectories creates all necessary directories.
func (l *Layout) EnsureDirectories() error {
	dirs := []string{
		l.Root(),
		l.CacheDir(),
		l.RootfsCacheDir(),
		l.StateDir(),
		l.InstancesStateDir(),
		l.LogsDir(),
		l.VMDir(),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create directory %s: %w", dir, err)
		}
	}

	return nil
}


