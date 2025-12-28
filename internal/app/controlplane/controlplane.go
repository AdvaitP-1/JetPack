// Package controlplane implements the host-side orchestration layer.
package controlplane

import (
	"context"
	"fmt"

	"github.com/jetpack-io/jetpack/internal/domain/backend"
	"github.com/jetpack-io/jetpack/internal/domain/instance"
	"github.com/jetpack-io/jetpack/internal/domain/project"
	"github.com/jetpack-io/jetpack/internal/domain/scheduler"
	"github.com/jetpack-io/jetpack/internal/platform/detect"
)

// ControlPlane orchestrates workload execution across backends.
type ControlPlane struct {
	backend   backend.ExecutionBackend
	scheduler scheduler.Scheduler
	platform  *detect.Platform
}

// NewControlPlane creates a new control plane with the appropriate backend.
func NewControlPlane(executionBackend backend.ExecutionBackend, sched scheduler.Scheduler) (*ControlPlane, error) {
	platform, err := detect.Detect()
	if err != nil {
		return nil, fmt.Errorf("detect platform: %w", err)
	}

	return &ControlPlane{
		backend:   executionBackend,
		scheduler: sched,
		platform:  platform,
	}, nil
}

// Build prepares a project for execution.
func (cp *ControlPlane) Build(ctx context.Context, proj *project.Project) (*project.BuildArtifact, error) {
	return cp.backend.Build(ctx, proj)
}

// Run starts an instance from a project.
func (cp *ControlPlane) Run(ctx context.Context, proj *project.Project) (*instance.Instance, error) {
	// Build the project first
	artifact, err := cp.Build(ctx, proj)
	if err != nil {
		return nil, fmt.Errorf("build project: %w", err)
	}

	// Convert project to run spec
	runSpec := projectToRunSpec(proj, artifact)

	// Run the instance
	return cp.backend.Run(ctx, runSpec)
}

// Stop stops a running instance.
func (cp *ControlPlane) Stop(ctx context.Context, instanceID instance.InstanceID, options instance.StopOptions) error {
	return cp.backend.Stop(ctx, instanceID, options)
}

// GetStats retrieves runtime statistics for an instance.
func (cp *ControlPlane) GetStats(ctx context.Context, instanceID instance.InstanceID) (*instance.Stats, error) {
	return cp.backend.GetStats(ctx, instanceID)
}

// List returns all instances.
func (cp *ControlPlane) List(ctx context.Context) ([]*instance.Instance, error) {
	return cp.backend.List(ctx)
}

// Close releases resources.
func (cp *ControlPlane) Close() error {
	return cp.backend.Close()
}

// Platform returns the detected platform information.
func (cp *ControlPlane) Platform() *detect.Platform {
	return cp.platform
}

// projectToRunSpec converts a project and build artifact to a run spec.
func projectToRunSpec(proj *project.Project, artifact *project.BuildArtifact) *instance.RunSpec {
	// Convert mounts
	mounts := make([]instance.Mount, len(artifact.ResolvedMounts))
	for i, m := range artifact.ResolvedMounts {
		mounts[i] = instance.Mount{
			Type:      instance.MountType(m.Type),
			HostPath:  m.HostPath,
			GuestPath: m.GuestPath,
			Readonly:  m.Readonly,
		}
	}

	return &instance.RunSpec{
		ProjectName: proj.Name,
		RootfsPath:  artifact.RootfsPath,
		Workdir:     proj.Workdir,
		Cmd:         proj.Cmd,
		Env:         artifact.Environment,
		Mounts:      mounts,
		Isolation: instance.IsolationSpec{
			PID:   proj.Isolation.PID,
			Mount: proj.Isolation.Mount,
			UTS:   proj.Isolation.UTS,
			IPC:   proj.Isolation.IPC,
			Net:   proj.Isolation.Net,
		},
		Resources: instance.ResourcesSpec{
			CPUCores:  proj.Resources.CPUCores,
			MemoryMax: proj.Resources.MemoryMax,
			PidsMax:   proj.Resources.PidsMax,
		},
		GPU: instance.GPUSpec{
			Enable:         proj.GPU.Enable,
			Vendor:         string(proj.GPU.Vendor),
			VisibleDevices: proj.GPU.VisibleDevices,
		},
		SchedulingHint: instance.SchedulingHint{
			RequireGPU: proj.GPU.RequireGPU,
		},
	}
}


