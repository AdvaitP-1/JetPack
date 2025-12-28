// Package scheduler provides interfaces for scheduling workloads across nodes.
// MVP: local-only scheduler. Future: multi-node load balancing.
package scheduler

import (
	"context"
	"errors"

	"github.com/jetpack-io/jetpack/internal/domain/instance"
)

// ErrNoSuitableNode is returned when no node can satisfy the requirements.
var ErrNoSuitableNode = errors.New("no suitable node found")

// Node represents a compute node that can run instances.
type Node struct {
	ID            string
	Name          string
	OS            string
	Arch          string
	HasGPU        bool
	GPUVendor     string
	GPUCount      int
	CPUCores      int
	MemoryBytes   uint64
	Online        bool
	Labels        map[string]string
}

// Scheduler is the interface for selecting nodes to run instances.
type Scheduler interface {
	// SelectNode selects the best node for a run spec from a list of candidates.
	SelectNode(ctx context.Context, runSpec *instance.RunSpec, candidates []Node) (*Node, error)
}

// LocalOnlyScheduler is a Scheduler that always selects the local node.
type LocalOnlyScheduler struct {
	localNode Node
}

// NewLocalOnlyScheduler creates a new LocalOnlyScheduler.
func NewLocalOnlyScheduler(localNode Node) *LocalOnlyScheduler {
	return &LocalOnlyScheduler{localNode: localNode}
}

// SelectNode always returns the local node if it's online.
func (l *LocalOnlyScheduler) SelectNode(ctx context.Context, runSpec *instance.RunSpec, candidates []Node) (*Node, error) {
	if !l.localNode.Online {
		return nil, ErrNoSuitableNode
	}

	// Check GPU requirement
	if runSpec.GPU.Enable && runSpec.SchedulingHint.RequireGPU {
		if !l.localNode.HasGPU {
			return nil, ErrNoSuitableNode
		}
	}

	return &l.localNode, nil
}


