//go:build darwin

// Package vm provides macOS VM management using Lima.
// This enables running Linux workloads on Apple Silicon Macs.
package vm

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jetpack-io/jetpack/internal/domain/backend"
	"github.com/jetpack-io/jetpack/internal/domain/instance"
	"github.com/jetpack-io/jetpack/internal/domain/project"
)

// ErrVMNotRunning is returned when the VM is not running.
var ErrVMNotRunning = errors.New("vm not running")

// Controller manages the lifecycle of a Linux VM on macOS.
// For MVP, we use Lima which handles VM management for us.
type Controller struct {
	lima *LimaController
}

// NewController creates a new VM controller using Lima.
func NewController(vmName string) *Controller {
	return &Controller{
		lima: NewLimaController(vmName),
	}
}

// Start ensures the Linux VM is running.
func (c *Controller) Start(ctx context.Context) error {
	return c.lima.EnsureRunning(ctx)
}

// Stop stops the Linux VM.
func (c *Controller) Stop(ctx context.Context) error {
	return c.lima.Stop(ctx)
}

// Execute runs a command in the VM.
func (c *Controller) Execute(ctx context.Context, command string) (string, error) {
	return c.lima.Execute(ctx, command)
}

// Status returns the VM status.
func (c *Controller) Status() VMStatus {
	if c.lima.IsRunning() {
		return VMStatusRunning
	}
	return VMStatusStopped
}

// VMStatus represents the VM status.
type VMStatus string

const (
	// VMStatusRunning indicates the VM is running.
	VMStatusRunning VMStatus = "running"
	// VMStatusStopped indicates the VM is stopped.
	VMStatusStopped VMStatus = "stopped"
	// VMStatusStarting indicates the VM is starting.
	VMStatusStarting VMStatus = "starting"
	// VMStatusStopping indicates the VM is stopping.
	VMStatusStopping VMStatus = "stopping"
)

// VMLinuxBackend implements the ExecutionBackend interface for macOS using Lima.
type VMLinuxBackend struct {
	controller *Controller
}

// NewVMLinuxBackend creates a new VM-backed Linux backend for macOS using Lima.
func NewVMLinuxBackend(vmName string) (*VMLinuxBackend, error) {
	controller := NewController(vmName)
	return &VMLinuxBackend{
		controller: controller,
	}, nil
}

// Name returns the backend name.
func (b *VMLinuxBackend) Name() string {
	return "vm-linux-lima"
}

// Build prepares a project for execution.
func (b *VMLinuxBackend) Build(ctx context.Context, proj *project.Project) (*project.BuildArtifact, error) {
	// Ensure VM is running
	if err := b.controller.Start(ctx); err != nil {
		return nil, fmt.Errorf("ensure vm running: %w", err)
	}

	// For MVP: Just validate the project and prepare paths
	// Full implementation would use jetpackd in VM
	
	configHash, err := proj.ConfigHash()
	if err != nil {
		return nil, fmt.Errorf("compute config hash: %w", err)
	}

	// For dir mode, just return the directory path
	rootfsPath := proj.Rootfs.Dir
	if proj.Rootfs.Mode == project.RootfsModeOCI {
		return nil, errors.New("OCI mode not yet implemented - use dir mode")
	}

	return &project.BuildArtifact{
		ProjectName:    proj.Name,
		ConfigHash:     configHash,
		RootfsPath:     rootfsPath,
		ResolvedMounts: []project.ResolvedMount{},
		Environment:    proj.Env,
	}, nil
}

// Run starts an instance from a run spec.
func (b *VMLinuxBackend) Run(ctx context.Context, runSpec *instance.RunSpec) (*instance.Instance, error) {
	// Ensure VM is running
	if err := b.controller.Start(ctx); err != nil {
		return nil, fmt.Errorf("ensure vm running: %w", err)
	}

	// Build command to execute in VM
	// For MVP: simple execution without full jetpackd integration
	cmdStr := fmt.Sprintf("cd %s && %s", runSpec.Workdir, strings.Join(runSpec.Cmd, " "))
	
	// Execute in VM (this is simplified for MVP demo)
	output, err := b.controller.Execute(ctx, cmdStr)
	if err != nil {
		return nil, fmt.Errorf("execute in vm: %w", err)
	}

	// Create instance record
	inst := &instance.Instance{
		ID:          instance.InstanceID("lima-" + time.Now().Format("20060102-150405")),
		ProjectName: runSpec.ProjectName,
		State:       instance.StateRunning,
		CreatedAt:   time.Now(),
	}

	fmt.Println("VM Output:", output)

	return inst, nil
}

// Stop stops a running instance.
func (b *VMLinuxBackend) Stop(ctx context.Context, instanceID instance.InstanceID, options instance.StopOptions) error {
	// For MVP: instances run to completion
	// Full implementation would track PIDs and kill them
	return nil
}

// GetStats retrieves runtime statistics for an instance.
func (b *VMLinuxBackend) GetStats(ctx context.Context, instanceID instance.InstanceID) (*instance.Stats, error) {
	return &instance.Stats{
		InstanceID: instanceID,
	}, nil
}

// List returns all instances managed by this backend.
func (b *VMLinuxBackend) List(ctx context.Context) ([]*instance.Instance, error) {
	// For MVP: return empty list
	// Full implementation would query jetpackd
	return []*instance.Instance{}, nil
}

// Close releases resources held by the backend.
func (b *VMLinuxBackend) Close() error {
	// Don't stop the VM - keep it running for reuse
	return nil
}

var _ backend.ExecutionBackend = (*VMLinuxBackend)(nil)


