package backend

import (
	"context"
	"errors"

	"github.com/jetpack-io/jetpack/internal/domain/instance"
	"github.com/jetpack-io/jetpack/internal/domain/project"
)

var ErrPlatformNotSupported = errors.New("platform not supported")

type ExecutionBackend interface {
	Name() string
	Build(ctx context.Context, proj *project.Project) (*project.BuildArtifact, error)
	Run(ctx context.Context, runSpec *instance.RunSpec) (*instance.Instance, error)
	Stop(ctx context.Context, instanceID instance.InstanceID, options instance.StopOptions) error
	GetStats(ctx context.Context, instanceID instance.InstanceID) (*instance.Stats, error)
	List(ctx context.Context) ([]*instance.Instance, error)
	Close() error
}


