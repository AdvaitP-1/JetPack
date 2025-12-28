package project

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// RawConfig is the on-disk representation of jetpack.yaml.
// It uses yaml tags for explicit field mapping.
type RawConfig struct {
	Name      string                 `yaml:"name"`
	Rootfs    RawRootfsConfig        `yaml:"rootfs"`
	Workdir   string                 `yaml:"workdir"`
	Cmd       []string               `yaml:"cmd"`
	Env       map[string]string      `yaml:"env"`
	Mounts    []RawMountConfig       `yaml:"mounts"`
	Isolation RawIsolationConfig     `yaml:"isolation"`
	Resources RawResourcesConfig     `yaml:"resources"`
	GPU       RawGPUConfig           `yaml:"gpu"`
}

// RawRootfsConfig is the raw rootfs configuration.
type RawRootfsConfig struct {
	Mode  string `yaml:"mode"`
	Image string `yaml:"image"`
	Dir   string `yaml:"dir"`
}

// RawMountConfig is the raw mount configuration.
type RawMountConfig struct {
	Type     string `yaml:"type"`
	Src      string `yaml:"src"`
	Dst      string `yaml:"dst"`
	Readonly bool   `yaml:"readonly"`
}

// RawIsolationConfig is the raw isolation configuration.
type RawIsolationConfig struct {
	PID   bool `yaml:"pid"`
	Mount bool `yaml:"mount"`
	UTS   bool `yaml:"uts"`
	IPC   bool `yaml:"ipc"`
	Net   bool `yaml:"net"`
}

// RawResourcesConfig is the raw resources configuration.
type RawResourcesConfig struct {
	CPUCores  float64 `yaml:"cpuCores"`
	MemoryMax string  `yaml:"memoryMax"`
	PidsMax   int     `yaml:"pidsMax"`
}

// RawGPUConfig is the raw GPU configuration.
type RawGPUConfig struct {
	Enable         bool     `yaml:"enable"`
	Vendor         string   `yaml:"vendor"`
	VisibleDevices []string `yaml:"visibleDevices"`
	RequireGPU     bool     `yaml:"requireGpu"`
}

// LoadFromFile reads and parses a jetpack.yaml file.
func LoadFromFile(path string) (*Project, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var raw RawConfig
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse yaml: %w", err)
	}

	project, err := fromRaw(&raw, filepath.Dir(path))
	if err != nil {
		return nil, fmt.Errorf("convert config: %w", err)
	}

	if err := project.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return project, nil
}

// fromRaw converts a RawConfig to a validated Project.
func fromRaw(raw *RawConfig, baseDir string) (*Project, error) {
	project := &Project{
		Name:    raw.Name,
		Workdir: raw.Workdir,
		Cmd:     raw.Cmd,
		Env:     raw.Env,
	}

	// Apply defaults
	if project.Workdir == "" {
		project.Workdir = "/app"
	}
	if project.Env == nil {
		project.Env = make(map[string]string)
	}

	// Convert rootfs config
	project.Rootfs = RootfsConfig{
		Mode:  RootfsMode(raw.Rootfs.Mode),
		Image: raw.Rootfs.Image,
		Dir:   raw.Rootfs.Dir,
	}

	// Make relative dir paths absolute based on config file location
	if project.Rootfs.Mode == RootfsModeDir && !filepath.IsAbs(project.Rootfs.Dir) {
		project.Rootfs.Dir = filepath.Join(baseDir, project.Rootfs.Dir)
	}

	// Convert mounts
	project.Mounts = make([]MountConfig, len(raw.Mounts))
	for i, m := range raw.Mounts {
		src := m.Src
		if !filepath.IsAbs(src) {
			src = filepath.Join(baseDir, src)
		}
		project.Mounts[i] = MountConfig{
			Type:     MountType(m.Type),
			Src:      src,
			Dst:      m.Dst,
			Readonly: m.Readonly,
		}
	}

	// Copy isolation config
	project.Isolation = IsolationConfig{
		PID:   raw.Isolation.PID,
		Mount: raw.Isolation.Mount,
		UTS:   raw.Isolation.UTS,
		IPC:   raw.Isolation.IPC,
		Net:   raw.Isolation.Net,
	}

	// Apply isolation defaults
	if !raw.Isolation.PID && !raw.Isolation.Mount && !raw.Isolation.UTS && !raw.Isolation.IPC && !raw.Isolation.Net {
		// Default: enable most isolation
		project.Isolation.PID = true
		project.Isolation.Mount = true
		project.Isolation.UTS = true
		project.Isolation.IPC = true
		project.Isolation.Net = false // Default: share host network
	}

	// Copy resources config
	project.Resources = ResourcesConfig{
		CPUCores:  raw.Resources.CPUCores,
		MemoryMax: raw.Resources.MemoryMax,
		PidsMax:   raw.Resources.PidsMax,
	}

	// Apply resource defaults
	if project.Resources.PidsMax == 0 {
		project.Resources.PidsMax = 512
	}

	// Copy GPU config
	project.GPU = GPUConfig{
		Enable:         raw.GPU.Enable,
		Vendor:         GPUVendor(raw.GPU.Vendor),
		VisibleDevices: raw.GPU.VisibleDevices,
		RequireGPU:     raw.GPU.RequireGPU,
	}

	// Apply GPU defaults
	if project.GPU.Vendor == "" {
		project.GPU.Vendor = GPUVendorNone
	}

	return project, nil
}

// GenerateTemplate creates a template jetpack.yaml file.
func GenerateTemplate() []byte {
	template := `name: "my-project"
rootfs:
  mode: "oci"
  image: "alpine:3.20"
  # Or use a local directory:
  # mode: "dir"
  # dir: "./rootfs"
workdir: "/app"
cmd: ["sh", "-c", "echo hello world"]
env:
  MESSAGE: "Hello from Jetpack"
mounts:
  - type: "bind"
    src: "./"
    dst: "/app"
    readonly: false
isolation:
  pid: true
  mount: true
  uts: true
  ipc: true
  net: false  # false = share host network
resources:
  cpuCores: 2.0
  memoryMax: "8G"
  pidsMax: 512
gpu:
  enable: false
  vendor: "none"  # "nvidia" on Linux with NVIDIA GPU
  visibleDevices: []
  requireGpu: false
`
	return []byte(template)
}


