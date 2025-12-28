//go:build linux

// Package backend implements the Linux native execution backend.
package backend

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jetpack-io/jetpack/internal/domain/backend"
	"github.com/jetpack-io/jetpack/internal/domain/instance"
	"github.com/jetpack-io/jetpack/internal/domain/project"
	"github.com/jetpack-io/jetpack/internal/platform/linux/cgroups"
	"github.com/jetpack-io/jetpack/internal/platform/linux/container"
	"github.com/jetpack-io/jetpack/internal/platform/linux/nvidia"
	"github.com/jetpack-io/jetpack/internal/platform/linux/rootfs"
	"github.com/jetpack-io/jetpack/internal/storage/logs"
	"github.com/jetpack-io/jetpack/internal/storage/paths"
	"github.com/jetpack-io/jetpack/internal/storage/state"
)

// LinuxNativeBackend implements the ExecutionBackend interface for Linux.
type LinuxNativeBackend struct {
	layout        *paths.Layout
	rootfsCache   *rootfs.Cache
	cgroupManager *cgroups.Manager
	nvidiaDetector *nvidia.Detector
	stateStore    *state.Store
	mu            sync.RWMutex
	containers    map[instance.InstanceID]*runningContainer
}

type runningContainer struct {
	instance  *instance.Instance
	container *container.Container
	cancel    context.CancelFunc
}

// NewLinuxNativeBackend creates a new Linux native backend.
func NewLinuxNativeBackend(layout *paths.Layout) (*LinuxNativeBackend, error) {
	// Ensure directories exist
	if err := layout.EnsureDirectories(); err != nil {
		return nil, fmt.Errorf("ensure directories: %w", err)
	}

	// Create rootfs cache
	rootfsCache, err := rootfs.NewCache(layout.RootfsCacheDir())
	if err != nil {
		return nil, fmt.Errorf("create rootfs cache: %w", err)
	}

	// Create cgroups manager
	cgroupManager, err := cgroups.NewManager()
	if err != nil {
		return nil, fmt.Errorf("create cgroups manager: %w", err)
	}

	// Create state store
	stateStore, err := state.NewStore(layout.InstancesStateDir())
	if err != nil {
		return nil, fmt.Errorf("create state store: %w", err)
	}

	// Create NVIDIA detector
	nvidiaDetector := nvidia.NewDetector()

	return &LinuxNativeBackend{
		layout:         layout,
		rootfsCache:    rootfsCache,
		cgroupManager:  cgroupManager,
		nvidiaDetector: nvidiaDetector,
		stateStore:     stateStore,
		containers:     make(map[instance.InstanceID]*runningContainer),
	}, nil
}

// Name returns the backend name.
func (b *LinuxNativeBackend) Name() string {
	return "linux-native"
}

// Build prepares a project for execution.
func (b *LinuxNativeBackend) Build(ctx context.Context, proj *project.Project) (*project.BuildArtifact, error) {
	// Prepare rootfs
	rootfsPath, err := b.rootfsCache.Prepare(ctx, proj)
	if err != nil {
		return nil, fmt.Errorf("prepare rootfs: %w", err)
	}

	// Compute config hash
	configHash, err := proj.ConfigHash()
	if err != nil {
		return nil, fmt.Errorf("compute config hash: %w", err)
	}

	// Resolve mounts to absolute paths
	resolvedMounts := make([]project.ResolvedMount, len(proj.Mounts))
	for i, mount := range proj.Mounts {
		hostPath := mount.Src
		if !filepath.IsAbs(hostPath) {
			absPath, err := filepath.Abs(hostPath)
			if err != nil {
				return nil, fmt.Errorf("resolve mount path %s: %w", hostPath, err)
			}
			hostPath = absPath
		}

		resolvedMounts[i] = project.ResolvedMount{
			Type:      mount.Type,
			HostPath:  hostPath,
			GuestPath: mount.Dst,
			Readonly:  mount.Readonly,
		}
	}

	// Build environment
	env := make(map[string]string)
	for k, v := range proj.Env {
		env[k] = v
	}

	return &project.BuildArtifact{
		ProjectName:    proj.Name,
		ConfigHash:     configHash,
		RootfsPath:     rootfsPath,
		ResolvedMounts: resolvedMounts,
		Environment:    env,
	}, nil
}

// Run starts an instance from a run spec.
func (b *LinuxNativeBackend) Run(ctx context.Context, runSpec *instance.RunSpec) (*instance.Instance, error) {
	if err := runSpec.Validate(); err != nil {
		return nil, fmt.Errorf("invalid run spec: %w", err)
	}

	// Generate instance ID
	instanceID := instance.InstanceID(uuid.New().String())

	// Create instance record
	inst := &instance.Instance{
		ID:          instanceID,
		ProjectName: runSpec.ProjectName,
		State:       instance.StateCreating,
		CreatedAt:   time.Now(),
		Labels:      runSpec.Labels,
	}

	// Save initial state
	if err := b.stateStore.Save(inst); err != nil {
		return nil, fmt.Errorf("save instance state: %w", err)
	}

	// Create cgroup
	if err := b.cgroupManager.Create(instanceID, runSpec.Resources); err != nil {
		inst.State = instance.StateError
		inst.ErrorMessage = fmt.Sprintf("create cgroup: %v", err)
		b.stateStore.Save(inst)
		return nil, fmt.Errorf("create cgroup: %w", err)
	}

	// Build environment with GPU configuration
	envList := buildEnvList(runSpec.Env)
	if runSpec.GPU.Enable && runSpec.GPU.Vendor == "nvidia" {
		envList = nvidia.ConfigureEnvironment(envList, runSpec.GPU.VisibleDevices)
	}

	// Create launch spec
	launchSpec := container.LaunchSpec{
		RootfsPath:   runSpec.RootfsPath,
		Workdir:      runSpec.Workdir,
		Cmd:          runSpec.Cmd,
		Env:          envList,
		Isolation:    container.FromDomainIsolation(runSpec.Isolation),
		UsePivotRoot: true, // Prefer pivot_root
	}

	// Launch container
	containerCtx, cancel := context.WithCancel(context.Background())
	cont, err := container.Launch(containerCtx, launchSpec)
	if err != nil {
		cancel()
		b.cgroupManager.Delete(instanceID)
		inst.State = instance.StateError
		inst.ErrorMessage = fmt.Sprintf("launch container: %v", err)
		b.stateStore.Save(inst)
		return nil, fmt.Errorf("launch container: %w", err)
	}

	// Attach to cgroup
	if err := b.cgroupManager.Attach(instanceID, cont.PID()); err != nil {
		cancel()
		cont.Kill()
		b.cgroupManager.Delete(instanceID)
		inst.State = instance.StateError
		inst.ErrorMessage = fmt.Sprintf("attach to cgroup: %v", err)
		b.stateStore.Save(inst)
		return nil, fmt.Errorf("attach to cgroup: %w", err)
	}

	// Update instance state
	inst.State = instance.StateRunning
	inst.PID = cont.PID()
	inst.StartedAt = time.Now()
	if err := b.stateStore.Save(inst); err != nil {
		// Non-fatal
	}

	// Track running container
	b.mu.Lock()
	b.containers[instanceID] = &runningContainer{
		instance:  inst,
		container: cont,
		cancel:    cancel,
	}
	b.mu.Unlock()

	// Start background goroutine to wait for exit
	go b.waitForExit(instanceID, cont, cancel)

	return inst, nil
}

// Stop stops a running instance.
func (b *LinuxNativeBackend) Stop(ctx context.Context, instanceID instance.InstanceID, options instance.StopOptions) error {
	b.mu.RLock()
	running, exists := b.containers[instanceID]
	b.mu.RUnlock()

	if !exists {
		return fmt.Errorf("instance not found")
	}

	// Cancel context to signal shutdown
	running.cancel()

	// Wait for graceful shutdown or force kill
	if options.Timeout > 0 {
		time.Sleep(options.Timeout)
	}

	if options.Force {
		running.container.Kill()
	}

	return nil
}

// GetStats retrieves runtime statistics for an instance.
func (b *LinuxNativeBackend) GetStats(ctx context.Context, instanceID instance.InstanceID) (*instance.Stats, error) {
	// Get cgroup stats
	stats, err := b.cgroupManager.GetStats(instanceID)
	if err != nil {
		return nil, fmt.Errorf("get cgroup stats: %w", err)
	}

	stats.Timestamp = time.Now()

	// Get GPU stats if enabled
	b.mu.RLock()
	running, exists := b.containers[instanceID]
	b.mu.RUnlock()

	if exists && running.instance.Labels["gpu.enable"] == "true" {
		visibleDevices := []string{} // Parse from labels
		if b.nvidiaDetector.Available() {
			gpuStats, err := b.nvidiaDetector.GetStats(visibleDevices)
			if err == nil {
				stats.GPU = gpuStats
			}
		}
	}

	return stats, nil
}

// List returns all instances managed by this backend.
func (b *LinuxNativeBackend) List(ctx context.Context) ([]*instance.Instance, error) {
	return b.stateStore.List(), nil
}

// Close releases resources held by the backend.
func (b *LinuxNativeBackend) Close() error {
	// Stop all running containers
	b.mu.Lock()
	defer b.mu.Unlock()

	for id, running := range b.containers {
		running.cancel()
		running.container.Kill()
		b.cgroupManager.Delete(id)
	}

	return nil
}

// waitForExit waits for a container to exit and updates state.
func (b *LinuxNativeBackend) waitForExit(instanceID instance.InstanceID, cont *container.Container, cancel context.CancelFunc) {
	defer cancel()

	err := cont.Wait()

	// Update instance state
	inst, _ := b.stateStore.Get(instanceID)
	if inst != nil {
		inst.State = instance.StateStopped
		inst.StoppedAt = time.Now()

		if err != nil {
			inst.State = instance.StateError
			inst.ErrorMessage = err.Error()
		}

		b.stateStore.Save(inst)
	}

	// Cleanup
	b.cgroupManager.Delete(instanceID)

	b.mu.Lock()
	delete(b.containers, instanceID)
	b.mu.Unlock()
}

// buildEnvList converts a map to a list of "KEY=VALUE" strings.
func buildEnvList(env map[string]string) []string {
	list := make([]string, 0, len(env))
	for k, v := range env {
		list = append(list, k+"="+v)
	}
	return list
}

var _ backend.ExecutionBackend = (*LinuxNativeBackend)(nil)


