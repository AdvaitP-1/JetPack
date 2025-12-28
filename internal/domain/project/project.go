package project

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"
)

type Project struct {
	Name      string
	Rootfs    RootfsConfig
	Workdir   string
	Cmd       []string
	Env       map[string]string
	Mounts    []MountConfig
	Isolation IsolationConfig
	Resources ResourcesConfig
	GPU       GPUConfig
}

type RootfsMode string

const (
	RootfsModeOCI RootfsMode = "oci"
	RootfsModeDir RootfsMode = "dir"
)

type RootfsConfig struct {
	Mode  RootfsMode
	Image string
	Dir   string
}

type MountType string

const (
	MountTypeBind MountType = "bind"
)

type MountConfig struct {
	Type     MountType
	Src      string
	Dst      string
	Readonly bool
}

type IsolationConfig struct {
	PID   bool
	Mount bool
	UTS   bool
	IPC   bool
	Net   bool
}

type ResourcesConfig struct {
	CPUCores  float64
	MemoryMax string
	PidsMax   int
}

type GPUVendor string

const (
	GPUVendorNone   GPUVendor = "none"
	GPUVendorNVIDIA GPUVendor = "nvidia"
)

type GPUConfig struct {
	Enable         bool
	Vendor         GPUVendor
	VisibleDevices []string
	RequireGPU     bool
}

func (p *Project) ConfigHash() (string, error) {
	data, err := yaml.Marshal(p)
	if err != nil {
		return "", fmt.Errorf("marshal project for hashing: %w", err)
	}
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:]), nil
}

func (p *Project) Validate() error {
	if p.Name == "" {
		return errors.New("project name is required")
	}

	if err := p.Rootfs.Validate(); err != nil {
		return fmt.Errorf("rootfs config invalid: %w", err)
	}

	if len(p.Cmd) == 0 {
		return errors.New("cmd is required")
	}

	for i, mount := range p.Mounts {
		if err := mount.Validate(); err != nil {
			return fmt.Errorf("mount[%d] invalid: %w", i, err)
		}
	}

	if err := p.Resources.Validate(); err != nil {
		return fmt.Errorf("resources config invalid: %w", err)
	}

	if err := p.GPU.Validate(); err != nil {
		return fmt.Errorf("gpu config invalid: %w", err)
	}

	return nil
}

func (r *RootfsConfig) Validate() error {
	switch r.Mode {
	case RootfsModeOCI:
		if r.Image == "" {
			return errors.New("image is required when mode is oci")
		}
	case RootfsModeDir:
		if r.Dir == "" {
			return errors.New("dir is required when mode is dir")
		}
	default:
		return fmt.Errorf("unknown rootfs mode: %s", r.Mode)
	}
	return nil
}

func (m *MountConfig) Validate() error {
	if m.Type != MountTypeBind {
		return fmt.Errorf("unsupported mount type: %s", m.Type)
	}
	if m.Src == "" {
		return errors.New("mount src is required")
	}
	if m.Dst == "" {
		return errors.New("mount dst is required")
	}
	return nil
}

func (r *ResourcesConfig) Validate() error {
	if r.CPUCores < 0 {
		return errors.New("cpuCores cannot be negative")
	}
	if r.PidsMax < 0 {
		return errors.New("pidsMax cannot be negative")
	}
	return nil
}

func (g *GPUConfig) Validate() error {
	if !g.Enable {
		return nil
	}

	if g.Vendor != GPUVendorNVIDIA && g.Vendor != GPUVendorNone {
		return fmt.Errorf("unsupported gpu vendor: %s", g.Vendor)
	}

	if g.RequireGPU && g.Vendor == GPUVendorNone {
		return errors.New("requireGpu is true but vendor is none")
	}

	return nil
}

type BuildArtifact struct {
	ProjectName    string
	ConfigHash     string
	RootfsPath     string
	ResolvedMounts []ResolvedMount
	Environment    map[string]string
}

type ResolvedMount struct {
	Type      MountType
	HostPath  string
	GuestPath string
	Readonly  bool
}


