package detect

import (
	"fmt"
	"os"
	"runtime"
)

type Platform struct {
	OS           string
	Arch         string
	HasCgroupsV2 bool
	HasNVIDIA    bool
	CanIsolate   bool
}

func Detect() (*Platform, error) {
	p := &Platform{
		OS:   runtime.GOOS,
		Arch: runtime.GOARCH,
	}

	switch p.OS {
	case "linux":
		p.CanIsolate = true
		p.HasCgroupsV2 = detectCgroupsV2()
		p.HasNVIDIA = detectNVIDIA()
	case "darwin":
		p.CanIsolate = false
	case "windows":
		p.CanIsolate = false
	default:
		return nil, fmt.Errorf("unsupported OS: %s", p.OS)
	}

	return p, nil
}

func detectCgroupsV2() bool {
	_, err := os.Stat("/sys/fs/cgroup/cgroup.controllers")
	return err == nil
}

func detectNVIDIA() bool {
	if _, err := os.Stat("/dev/nvidia0"); err == nil {
		return true
	}
	if _, err := os.Stat("/usr/bin/nvidia-smi"); err == nil {
		return true
	}
	return false
}

func SupportedArchitectures(os string) []string {
	switch os {
	case "linux":
		return []string{"amd64", "arm64"}
	case "darwin":
		return []string{"arm64"} // Apple Silicon only
	case "windows":
		return []string{"amd64"}
	default:
		return nil
	}
}

func IsSupported() bool {
	p, err := Detect()
	if err != nil {
		return false
	}

	supported := SupportedArchitectures(p.OS)
	for _, arch := range supported {
		if arch == p.Arch {
			return true
		}
	}

	return false
}


