// Package llm provides interfaces for LLM provider integration.
// MVP: null provider only. Future: resource orchestration based on LLM workloads.
package llm

import (
	"context"
	"errors"

	"github.com/jetpack-io/jetpack/internal/domain/project"
)

// ErrProviderNotAvailable is returned when an LLM provider is not available.
var ErrProviderNotAvailable = errors.New("llm provider not available")

// ModelSpec specifies a model to use.
type ModelSpec struct {
	Provider string // "openai", "anthropic", etc.
	Model    string // "gpt-4", "claude-3", etc.
	Version  string // Optional version
}

// ResolvedModel is a fully resolved model with resource requirements.
type ResolvedModel struct {
	Provider         string
	Model            string
	Version          string
	MinMemoryBytes   uint64
	MinGPUMemoryMB   uint64
	RecommendedCPUs  float64
	RequiresGPU      bool
}

// WorkloadSpec describes an LLM workload.
type WorkloadSpec struct {
	Type         string // "inference", "training", "fine-tuning"
	Model        ModelSpec
	BatchSize    int
	MaxTokens    int
}

// ResourcePlan is a recommended resource allocation for a workload.
type ResourcePlan struct {
	CPUCores      float64
	MemoryBytes   uint64
	RequiresGPU   bool
	GPUCount      int
	Confidence    float64 // 0.0-1.0, how confident the planner is
}

// RunMutations are modifications to apply to a project run spec.
type RunMutations struct {
	EnvVars     map[string]string
	Resources   *ResourcePlan
	GPUSettings *GPUSettings
}

// GPUSettings specifies GPU configuration.
type GPUSettings struct {
	Enable         bool
	Vendor         string
	VisibleDevices []string
}

// Provider is the interface for LLM provider integration.
type Provider interface {
	// Name returns the provider name.
	Name() string

	// ResolveModel resolves a model spec to a fully specified model with resource requirements.
	ResolveModel(ctx context.Context, spec ModelSpec) (*ResolvedModel, error)

	// PlanResources recommends resource allocation for a workload.
	// MVP: may return ErrProviderNotAvailable.
	PlanResources(ctx context.Context, workload WorkloadSpec) (*ResourcePlan, error)

	// BuildRunMutations generates mutations to apply to a project for LLM workloads.
	// MVP: may return empty mutations.
	BuildRunMutations(ctx context.Context, proj *project.Project) (*RunMutations, error)
}

// NullProvider is a Provider that does nothing.
type NullProvider struct{}

// Name returns "null".
func (n *NullProvider) Name() string {
	return "null"
}

// ResolveModel always returns ErrProviderNotAvailable.
func (n *NullProvider) ResolveModel(ctx context.Context, spec ModelSpec) (*ResolvedModel, error) {
	return nil, ErrProviderNotAvailable
}

// PlanResources always returns ErrProviderNotAvailable.
func (n *NullProvider) PlanResources(ctx context.Context, workload WorkloadSpec) (*ResourcePlan, error) {
	return nil, ErrProviderNotAvailable
}

// BuildRunMutations returns empty mutations.
func (n *NullProvider) BuildRunMutations(ctx context.Context, proj *project.Project) (*RunMutations, error) {
	return &RunMutations{}, nil
}


