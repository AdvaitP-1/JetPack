package project

import (
	"testing"
)

func TestProjectValidation(t *testing.T) {
	tests := []struct {
		name    string
		project *Project
		wantErr bool
	}{
		{
			name: "valid project",
			project: &Project{
				Name: "test",
				Rootfs: RootfsConfig{
					Mode:  RootfsModeOCI,
					Image: "alpine:3.20",
				},
				Cmd: []string{"echo", "hello"},
				Resources: ResourcesConfig{
					CPUCores:  1.0,
					MemoryMax: "1G",
					PidsMax:   100,
				},
				GPU: GPUConfig{
					Enable: false,
					Vendor: GPUVendorNone,
				},
			},
			wantErr: false,
		},
		{
			name: "missing name",
			project: &Project{
				Rootfs: RootfsConfig{
					Mode:  RootfsModeOCI,
					Image: "alpine:3.20",
				},
				Cmd: []string{"echo", "hello"},
			},
			wantErr: true,
		},
		{
			name: "missing cmd",
			project: &Project{
				Name: "test",
				Rootfs: RootfsConfig{
					Mode:  RootfsModeOCI,
					Image: "alpine:3.20",
				},
				Cmd: []string{},
			},
			wantErr: true,
		},
		{
			name: "invalid rootfs mode",
			project: &Project{
				Name: "test",
				Rootfs: RootfsConfig{
					Mode: "invalid",
				},
				Cmd: []string{"echo", "hello"},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.project.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Project.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRootfsConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  RootfsConfig
		wantErr bool
	}{
		{
			name: "valid oci mode",
			config: RootfsConfig{
				Mode:  RootfsModeOCI,
				Image: "alpine:3.20",
			},
			wantErr: false,
		},
		{
			name: "valid dir mode",
			config: RootfsConfig{
				Mode: RootfsModeDir,
				Dir:  "/path/to/rootfs",
			},
			wantErr: false,
		},
		{
			name: "oci mode missing image",
			config: RootfsConfig{
				Mode: RootfsModeOCI,
			},
			wantErr: true,
		},
		{
			name: "dir mode missing dir",
			config: RootfsConfig{
				Mode: RootfsModeDir,
			},
			wantErr: true,
		},
		{
			name: "invalid mode",
			config: RootfsConfig{
				Mode: "invalid",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("RootfsConfig.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGPUConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		config  GPUConfig
		wantErr bool
	}{
		{
			name: "disabled gpu",
			config: GPUConfig{
				Enable: false,
			},
			wantErr: false,
		},
		{
			name: "enabled nvidia",
			config: GPUConfig{
				Enable:         true,
				Vendor:         GPUVendorNVIDIA,
				VisibleDevices: []string{"0"},
			},
			wantErr: false,
		},
		{
			name: "invalid vendor",
			config: GPUConfig{
				Enable: true,
				Vendor: "invalid",
			},
			wantErr: true,
		},
		{
			name: "require gpu but vendor none",
			config: GPUConfig{
				Enable:     true,
				Vendor:     GPUVendorNone,
				RequireGPU: true,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("GPUConfig.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

