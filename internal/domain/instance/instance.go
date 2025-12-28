package instance

import (
	"errors"
	"time"
)

type InstanceID string

type State string

const (
	StateCreating State = "creating"
	StateRunning  State = "running"
	StateStopping State = "stopping"
	StateStopped  State = "stopped"
	StateError    State = "error"
)

type Instance struct {
	ID           InstanceID
	ProjectName  string
	State        State
	PID          int
	ExitCode     int
	CreatedAt    time.Time
	StartedAt    time.Time
	StoppedAt    time.Time
	ErrorMessage string
	Labels       map[string]string
	NodeID       string
}

type RunSpec struct {
	ProjectName    string
	RootfsPath     string
	Workdir        string
	Cmd            []string
	Env            map[string]string
	Mounts         []Mount
	Isolation      IsolationSpec
	Resources      ResourcesSpec
	GPU            GPUSpec
	Labels         map[string]string
	SchedulingHint SchedulingHint
}

type Mount struct {
	Type      MountType
	HostPath  string
	GuestPath string
	Readonly  bool
}

type MountType string

const (
	MountTypeBind MountType = "bind"
)

type IsolationSpec struct {
	PID   bool
	Mount bool
	UTS   bool
	IPC   bool
	Net   bool
}

type ResourcesSpec struct {
	CPUCores  float64
	MemoryMax string
	PidsMax   int
}

type GPUSpec struct {
	Enable         bool
	Vendor         string
	VisibleDevices []string
}

type SchedulingHint struct {
	PreferredNodeID string
	RequireGPU      bool
	Affinity        map[string]string
}

type StopOptions struct {
	Timeout time.Duration
	Force   bool
}

type Stats struct {
	InstanceID     InstanceID
	Timestamp      time.Time
	CPU            CPUStats
	Memory         MemoryStats
	PIDs           PIDsStats
	GPU            []GPUStats
	NetworkRxBytes uint64
	NetworkTxBytes uint64
}

type CPUStats struct {
	UsageNanos   uint64
	UsagePercent float64
}

type MemoryStats struct {
	UsageBytes uint64
	LimitBytes uint64
}

type PIDsStats struct {
	Current int
	Limit   int
}

type GPUStats struct {
	Index          string
	Name           string
	UtilizationPct float64
	MemoryUsedMB   uint64
	MemoryTotalMB  uint64
}

func (r *RunSpec) Validate() error {
	if r.ProjectName == "" {
		return errors.New("project name is required")
	}
	if r.RootfsPath == "" {
		return errors.New("rootfs path is required")
	}
	if len(r.Cmd) == 0 {
		return errors.New("cmd is required")
	}
	return nil
}

func (i *Instance) IsRunning() bool {
	return i.State == StateRunning
}

func (i *Instance) IsStopped() bool {
	return i.State == StateStopped || i.State == StateError
}


