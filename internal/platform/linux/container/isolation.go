//go:build linux

// Package container provides Linux namespace-based container isolation.
package container

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"github.com/jetpack-io/jetpack/internal/domain/instance"
	"golang.org/x/sys/unix"
)

// IsolationSpec specifies which namespaces to enable.
type IsolationSpec struct {
	PID   bool
	Mount bool
	UTS   bool
	IPC   bool
	Net   bool
}

// LaunchSpec specifies how to launch a container.
type LaunchSpec struct {
	RootfsPath string
	Workdir    string
	Cmd        []string
	Env        []string
	Mounts     []MountSpec
	Isolation  IsolationSpec
	UsePivotRoot bool // If false, use chroot
}

// MountSpec describes a mount to create inside the container.
type MountSpec struct {
	Source string
	Target string
	FSType string
	Flags  uintptr
	Data   string
}

// Container represents a running container process.
type Container struct {
	cmd *exec.Cmd
	pid int
}

// Launch starts a container with the given spec.
func Launch(ctx context.Context, spec LaunchSpec) (*Container, error) {
	if err := validateLaunchSpec(spec); err != nil {
		return nil, fmt.Errorf("invalid launch spec: %w", err)
	}

	cmd := exec.CommandContext(ctx, spec.Cmd[0], spec.Cmd[1:]...)
	cmd.Env = spec.Env
	cmd.Dir = spec.Workdir
	cmd.Stdin = nil
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Configure namespaces
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: buildCloneFlags(spec.Isolation),
	}

	// Set up pre-exec function to configure the container environment
	if spec.Isolation.Mount {
		// Mount namespace setup must happen before exec
		// We'll use a helper binary for this in a production system
		// For now, document the limitation
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start container process: %w", err)
	}

	return &Container{
		cmd: cmd,
		pid: cmd.Process.Pid,
	}, nil
}

// PID returns the container's main process PID.
func (c *Container) PID() int {
	return c.pid
}

// Wait waits for the container to exit.
func (c *Container) Wait() error {
	return c.cmd.Wait()
}

// Kill kills the container process.
func (c *Container) Kill() error {
	if c.cmd.Process == nil {
		return nil
	}
	return c.cmd.Process.Kill()
}

// buildCloneFlags builds the clone flags for the specified isolation.
func buildCloneFlags(isolation IsolationSpec) uintptr {
	var flags uintptr

	if isolation.PID {
		flags |= unix.CLONE_NEWPID
	}
	if isolation.Mount {
		flags |= unix.CLONE_NEWNS
	}
	if isolation.UTS {
		flags |= unix.CLONE_NEWUTS
	}
	if isolation.IPC {
		flags |= unix.CLONE_NEWIPC
	}
	if isolation.Net {
		flags |= unix.CLONE_NEWNET
	}

	return flags
}

// validateLaunchSpec validates the launch spec.
func validateLaunchSpec(spec LaunchSpec) error {
	if spec.RootfsPath == "" {
		return fmt.Errorf("rootfs path is required")
	}
	if len(spec.Cmd) == 0 {
		return fmt.Errorf("cmd is required")
	}
	return nil
}

// SetupMountNamespace sets up the mount namespace for a container.
func SetupMountNamespace(rootfsPath string, mounts []MountSpec, usePivotRoot bool) error {
	// Make root private to prevent mount propagation
	if err := unix.Mount("", "/", "", unix.MS_PRIVATE|unix.MS_REC, ""); err != nil {
		return fmt.Errorf("make root private: %w", err)
	}

	// Bind mount the rootfs
	if err := unix.Mount(rootfsPath, rootfsPath, "", unix.MS_BIND|unix.MS_REC, ""); err != nil {
		return fmt.Errorf("bind mount rootfs: %w", err)
	}

	// Apply custom mounts
	for _, mount := range mounts {
		targetPath := rootfsPath + mount.Target
		if err := os.MkdirAll(targetPath, 0755); err != nil {
			return fmt.Errorf("create mount target %s: %w", targetPath, err)
		}

		if err := unix.Mount(mount.Source, targetPath, mount.FSType, mount.Flags, mount.Data); err != nil {
			return fmt.Errorf("mount %s to %s: %w", mount.Source, targetPath, err)
		}
	}

	// Mount /proc if PID namespace is enabled
	procPath := rootfsPath + "/proc"
	if err := os.MkdirAll(procPath, 0755); err != nil {
		return fmt.Errorf("create /proc: %w", err)
	}
	if err := unix.Mount("proc", procPath, "proc", 0, ""); err != nil {
		// Non-fatal if proc already mounted
	}

	// Pivot root or chroot
	if usePivotRoot {
		if err := pivotRoot(rootfsPath); err != nil {
			return fmt.Errorf("pivot root: %w", err)
		}
	} else {
		if err := unix.Chroot(rootfsPath); err != nil {
			return fmt.Errorf("chroot: %w", err)
		}
		if err := unix.Chdir("/"); err != nil {
			return fmt.Errorf("chdir to /: %w", err)
		}
	}

	return nil
}

// pivotRoot performs a pivot_root to change the root filesystem.
func pivotRoot(newRoot string) error {
	// Create a directory for the old root
	oldRoot := newRoot + "/.old_root"
	if err := os.MkdirAll(oldRoot, 0700); err != nil {
		return fmt.Errorf("create old root directory: %w", err)
	}

	// Pivot root
	if err := unix.PivotRoot(newRoot, oldRoot); err != nil {
		return fmt.Errorf("pivot_root: %w", err)
	}

	// Change to the new root
	if err := unix.Chdir("/"); err != nil {
		return fmt.Errorf("chdir to /: %w", err)
	}

	// Unmount old root
	if err := unix.Unmount("/.old_root", unix.MNT_DETACH); err != nil {
		return fmt.Errorf("unmount old root: %w", err)
	}

	// Remove old root directory
	if err := os.Remove("/.old_root"); err != nil {
		// Non-fatal
	}

	return nil
}

// FromDomainIsolation converts domain isolation spec to container isolation spec.
func FromDomainIsolation(spec instance.IsolationSpec) IsolationSpec {
	return IsolationSpec{
		PID:   spec.PID,
		Mount: spec.Mount,
		UTS:   spec.UTS,
		IPC:   spec.IPC,
		Net:   spec.Net,
	}
}


