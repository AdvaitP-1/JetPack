//go:build darwin

// Package vm provides Lima-based VM integration for macOS.
package vm

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// LimaController manages Lima VM lifecycle.
type LimaController struct {
	vmName  string
	running bool
}

// NewLimaController creates a new Lima controller.
func NewLimaController(vmName string) *LimaController {
	if vmName == "" {
		vmName = "default"
	}
	return &LimaController{
		vmName: vmName,
	}
}

// EnsureRunning ensures the Lima VM is running.
func (lc *LimaController) EnsureRunning(ctx context.Context) error {
	// Check if VM exists
	cmd := exec.CommandContext(ctx, "limactl", "list", "-q")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("list lima vms: %w", err)
	}

	// Check if our VM is in the list
	vms := strings.Split(strings.TrimSpace(string(output)), "\n")
	vmExists := false
	for _, vm := range vms {
		if strings.Contains(vm, lc.vmName) {
			vmExists = true
			break
		}
	}

	if !vmExists {
		// VM doesn't exist, create it
		return fmt.Errorf("lima vm '%s' not found - run: limactl start %s", lc.vmName, lc.vmName)
	}

	// Check if VM is running
	cmd = exec.CommandContext(ctx, "limactl", "list", lc.vmName, "--format", "{{.Status}}")
	statusBytes, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("check vm status: %w", err)
	}

	status := strings.TrimSpace(string(statusBytes))
	if status != "Running" {
		// Start the VM
		startCmd := exec.CommandContext(ctx, "limactl", "start", lc.vmName)
		if err := startCmd.Run(); err != nil {
			return fmt.Errorf("start lima vm: %w", err)
		}
	}

	lc.running = true
	return nil
}

// Execute runs a command in the Lima VM.
func (lc *LimaController) Execute(ctx context.Context, command string) (string, error) {
	cmd := exec.CommandContext(ctx, "lima", "bash", "-c", command)
	
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("execute in vm: %w (stderr: %s)", err, stderr.String())
	}

	return stdout.String(), nil
}

// IsRunning returns true if the VM is running.
func (lc *LimaController) IsRunning() bool {
	return lc.running
}

// Stop stops the Lima VM.
func (lc *LimaController) Stop(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "limactl", "stop", lc.vmName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("stop lima vm: %w", err)
	}

	lc.running = false
	return nil
}

