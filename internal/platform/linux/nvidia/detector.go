//go:build linux

// Package nvidia provides NVIDIA GPU detection and telemetry.
package nvidia

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/jetpack-io/jetpack/internal/domain/instance"
)

// Detector detects NVIDIA GPU availability and provides telemetry.
type Detector struct {
	available bool
	devices   []Device
}

// Device represents an NVIDIA GPU device.
type Device struct {
	Index string
	Name  string
}

// NewDetector creates a new NVIDIA GPU detector.
func NewDetector() *Detector {
	d := &Detector{}
	d.detect()
	return d
}

// Available returns true if NVIDIA GPUs are available.
func (d *Detector) Available() bool {
	return d.available
}

// Devices returns the list of available GPU devices.
func (d *Detector) Devices() []Device {
	return d.devices
}

// GetStats queries GPU statistics using nvidia-smi.
func (d *Detector) GetStats(visibleDevices []string) ([]instance.GPUStats, error) {
	if !d.available {
		return nil, fmt.Errorf("nvidia gpus not available")
	}

	// Query nvidia-smi
	cmd := exec.Command(
		"nvidia-smi",
		"--query-gpu=index,name,utilization.gpu,memory.used,memory.total",
		"--format=csv,noheader,nounits",
	)

	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = nil

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("run nvidia-smi: %w", err)
	}

	// Parse output
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	stats := make([]instance.GPUStats, 0, len(lines))

	for _, line := range lines {
		fields := strings.Split(line, ",")
		if len(fields) != 5 {
			continue
		}

		index := strings.TrimSpace(fields[0])

		// Filter by visible devices if specified
		if len(visibleDevices) > 0 {
			visible := false
			for _, dev := range visibleDevices {
				if dev == index {
					visible = true
					break
				}
			}
			if !visible {
				continue
			}
		}

		name := strings.TrimSpace(fields[1])
		utilPct, _ := strconv.ParseFloat(strings.TrimSpace(fields[2]), 64)
		memUsedMB, _ := strconv.ParseUint(strings.TrimSpace(fields[3]), 10, 64)
		memTotalMB, _ := strconv.ParseUint(strings.TrimSpace(fields[4]), 10, 64)

		stats = append(stats, instance.GPUStats{
			Index:          index,
			Name:           name,
			UtilizationPct: utilPct,
			MemoryUsedMB:   memUsedMB,
			MemoryTotalMB:  memTotalMB,
		})
	}

	return stats, nil
}

// ConfigureEnvironment configures environment variables for GPU selection.
func ConfigureEnvironment(env []string, visibleDevices []string) []string {
	if len(visibleDevices) == 0 {
		return env
	}

	// Remove existing CUDA_VISIBLE_DEVICES
	filtered := make([]string, 0, len(env))
	for _, e := range env {
		if !strings.HasPrefix(e, "CUDA_VISIBLE_DEVICES=") {
			filtered = append(filtered, e)
		}
	}

	// Add new CUDA_VISIBLE_DEVICES
	devices := strings.Join(visibleDevices, ",")
	filtered = append(filtered, "CUDA_VISIBLE_DEVICES="+devices)

	return filtered
}

// detect detects NVIDIA GPU availability.
func (d *Detector) detect() {
	// Check if nvidia-smi is available
	if _, err := exec.LookPath("nvidia-smi"); err != nil {
		d.available = false
		return
	}

	// Check if /dev/nvidia0 exists
	if _, err := os.Stat("/dev/nvidia0"); err != nil {
		d.available = false
		return
	}

	// Query available devices
	cmd := exec.Command("nvidia-smi", "--query-gpu=index,name", "--format=csv,noheader")
	var stdout bytes.Buffer
	cmd.Stdout = &stdout

	if err := cmd.Run(); err != nil {
		d.available = false
		return
	}

	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	devices := make([]Device, 0, len(lines))

	for _, line := range lines {
		fields := strings.Split(line, ",")
		if len(fields) == 2 {
			devices = append(devices, Device{
				Index: strings.TrimSpace(fields[0]),
				Name:  strings.TrimSpace(fields[1]),
			})
		}
	}

	d.available = len(devices) > 0
	d.devices = devices
}


