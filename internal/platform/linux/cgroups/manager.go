//go:build linux

// Package cgroups provides cgroups v2 management for resource isolation.
package cgroups

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jetpack-io/jetpack/internal/domain/instance"
	"github.com/jetpack-io/jetpack/internal/domain/resources"
)

const (
	// CgroupRoot is the cgroups v2 mount point.
	CgroupRoot = "/sys/fs/cgroup"
	// JetpackCgroupPrefix is the prefix for all Jetpack cgroups.
	JetpackCgroupPrefix = "jetpack"
)

// Manager manages cgroups for instances.
type Manager struct {
	basePath string
}

// NewManager creates a new cgroups manager.
func NewManager() (*Manager, error) {
	basePath := filepath.Join(CgroupRoot, JetpackCgroupPrefix)

	// Ensure base cgroup exists
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, fmt.Errorf("create base cgroup: %w", err)
	}

	// Enable controllers in the base cgroup
	if err := enableControllers(basePath, []string{"cpu", "memory", "pids"}); err != nil {
		return nil, fmt.Errorf("enable controllers: %w", err)
	}

	return &Manager{basePath: basePath}, nil
}

// Create creates a new cgroup for an instance.
func (m *Manager) Create(instanceID instance.InstanceID, resources instance.ResourcesSpec) error {
	cgroupPath := m.cgroupPath(instanceID)

	// Create cgroup directory
	if err := os.MkdirAll(cgroupPath, 0755); err != nil {
		return fmt.Errorf("create cgroup: %w", err)
	}

	// Apply resource limits
	if err := m.applyLimits(cgroupPath, resources); err != nil {
		return fmt.Errorf("apply limits: %w", err)
	}

	return nil
}

// Attach attaches a process to a cgroup.
func (m *Manager) Attach(instanceID instance.InstanceID, pid int) error {
	cgroupPath := m.cgroupPath(instanceID)
	procsPath := filepath.Join(cgroupPath, "cgroup.procs")

	if err := os.WriteFile(procsPath, []byte(strconv.Itoa(pid)), 0644); err != nil {
		return fmt.Errorf("attach process to cgroup: %w", err)
	}

	return nil
}

// Delete removes a cgroup.
func (m *Manager) Delete(instanceID instance.InstanceID) error {
	cgroupPath := m.cgroupPath(instanceID)

	// Kill all processes in the cgroup first
	if err := m.killAll(cgroupPath); err != nil {
		// Log warning but continue
	}

	// Remove cgroup directory
	if err := os.Remove(cgroupPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove cgroup: %w", err)
	}

	return nil
}

// GetStats retrieves cgroup statistics.
func (m *Manager) GetStats(instanceID instance.InstanceID) (*instance.Stats, error) {
	cgroupPath := m.cgroupPath(instanceID)

	stats := &instance.Stats{
		InstanceID: instanceID,
	}

	// Read CPU stats
	cpuStats, err := m.readCPUStats(cgroupPath)
	if err != nil {
		return nil, fmt.Errorf("read cpu stats: %w", err)
	}
	stats.CPU = cpuStats

	// Read memory stats
	memStats, err := m.readMemoryStats(cgroupPath)
	if err != nil {
		return nil, fmt.Errorf("read memory stats: %w", err)
	}
	stats.Memory = memStats

	// Read PIDs stats
	pidsStats, err := m.readPIDsStats(cgroupPath)
	if err != nil {
		return nil, fmt.Errorf("read pids stats: %w", err)
	}
	stats.PIDs = pidsStats

	return stats, nil
}

// cgroupPath returns the cgroup path for an instance.
func (m *Manager) cgroupPath(instanceID instance.InstanceID) string {
	return filepath.Join(m.basePath, string(instanceID))
}

// applyLimits applies resource limits to a cgroup.
func (m *Manager) applyLimits(cgroupPath string, res instance.ResourcesSpec) error {
	// CPU limit
	if res.CPUCores > 0 {
		quota, period := resources.CPUQuota(res.CPUCores)
		cpuMax := fmt.Sprintf("%d %d", quota, period)
		if err := writeCgroupFile(cgroupPath, "cpu.max", cpuMax); err != nil {
			return fmt.Errorf("set cpu.max: %w", err)
		}
	}

	// Memory limit
	if res.MemoryMax != "" {
		memBytes, err := resources.ParseMemory(res.MemoryMax)
		if err != nil {
			return fmt.Errorf("parse memory limit: %w", err)
		}
		if err := writeCgroupFile(cgroupPath, "memory.max", strconv.FormatUint(memBytes, 10)); err != nil {
			return fmt.Errorf("set memory.max: %w", err)
		}
	}

	// PIDs limit
	if res.PidsMax > 0 {
		if err := writeCgroupFile(cgroupPath, "pids.max", strconv.Itoa(res.PidsMax)); err != nil {
			return fmt.Errorf("set pids.max: %w", err)
		}
	}

	return nil
}

// readCPUStats reads CPU statistics from a cgroup.
func (m *Manager) readCPUStats(cgroupPath string) (instance.CPUStats, error) {
	data, err := os.ReadFile(filepath.Join(cgroupPath, "cpu.stat"))
	if err != nil {
		return instance.CPUStats{}, fmt.Errorf("read cpu.stat: %w", err)
	}

	var usageNanos uint64
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "usage_usec ") {
			parts := strings.Fields(line)
			if len(parts) == 2 {
				usageUsec, _ := strconv.ParseUint(parts[1], 10, 64)
				usageNanos = usageUsec * 1000
			}
		}
	}

	return instance.CPUStats{
		UsageNanos:   usageNanos,
		UsagePercent: 0, // Percentage calculation requires time-series data
	}, nil
}

// readMemoryStats reads memory statistics from a cgroup.
func (m *Manager) readMemoryStats(cgroupPath string) (instance.MemoryStats, error) {
	currentData, err := os.ReadFile(filepath.Join(cgroupPath, "memory.current"))
	if err != nil {
		return instance.MemoryStats{}, fmt.Errorf("read memory.current: %w", err)
	}

	usageBytes, err := strconv.ParseUint(strings.TrimSpace(string(currentData)), 10, 64)
	if err != nil {
		return instance.MemoryStats{}, fmt.Errorf("parse memory.current: %w", err)
	}

	maxData, err := os.ReadFile(filepath.Join(cgroupPath, "memory.max"))
	if err != nil {
		return instance.MemoryStats{}, fmt.Errorf("read memory.max: %w", err)
	}

	limitBytes := uint64(0)
	maxStr := strings.TrimSpace(string(maxData))
	if maxStr != "max" {
		limitBytes, _ = strconv.ParseUint(maxStr, 10, 64)
	}

	return instance.MemoryStats{
		UsageBytes: usageBytes,
		LimitBytes: limitBytes,
	}, nil
}

// readPIDsStats reads PIDs statistics from a cgroup.
func (m *Manager) readPIDsStats(cgroupPath string) (instance.PIDsStats, error) {
	currentData, err := os.ReadFile(filepath.Join(cgroupPath, "pids.current"))
	if err != nil {
		return instance.PIDsStats{}, fmt.Errorf("read pids.current: %w", err)
	}

	current, err := strconv.Atoi(strings.TrimSpace(string(currentData)))
	if err != nil {
		return instance.PIDsStats{}, fmt.Errorf("parse pids.current: %w", err)
	}

	maxData, err := os.ReadFile(filepath.Join(cgroupPath, "pids.max"))
	if err != nil {
		return instance.PIDsStats{}, fmt.Errorf("read pids.max: %w", err)
	}

	limit := 0
	maxStr := strings.TrimSpace(string(maxData))
	if maxStr != "max" {
		limit, _ = strconv.Atoi(maxStr)
	}

	return instance.PIDsStats{
		Current: current,
		Limit:   limit,
	}, nil
}

// killAll kills all processes in a cgroup.
func (m *Manager) killAll(cgroupPath string) error {
	killPath := filepath.Join(cgroupPath, "cgroup.kill")
	return os.WriteFile(killPath, []byte("1"), 0644)
}

// enableControllers enables controllers in a cgroup.
func enableControllers(cgroupPath string, controllers []string) error {
	subtreeControlPath := filepath.Join(cgroupPath, "cgroup.subtree_control")

	for _, controller := range controllers {
		enable := "+" + controller
		if err := os.WriteFile(subtreeControlPath, []byte(enable), 0644); err != nil {
			return fmt.Errorf("enable controller %s: %w", controller, err)
		}
	}

	return nil
}

// writeCgroupFile writes a value to a cgroup file.
func writeCgroupFile(cgroupPath, filename, value string) error {
	path := filepath.Join(cgroupPath, filename)
	return os.WriteFile(path, []byte(value), 0644)
}


