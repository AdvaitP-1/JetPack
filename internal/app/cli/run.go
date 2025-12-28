package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/jetpack-io/jetpack/internal/app/composition"
	"github.com/jetpack-io/jetpack/internal/domain/project"
	"github.com/spf13/cobra"
)

var (
	detach bool
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run a project",
	Long:  "Starts an instance from a jetpack.yaml configuration.",
	RunE:  runRun,
}

func init() {
	runCmd.Flags().BoolVarP(&detach, "detach", "d", false, "run in detached mode")
}

func runRun(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Load project
	proj, err := project.LoadFromFile(configFile)
	if err != nil {
		return fmt.Errorf("load project: %w", err)
	}

	fmt.Printf("Running project: %s\n", proj.Name)

	// Wire dependencies
	services, err := composition.Wire()
	if err != nil {
		return fmt.Errorf("wire services: %w", err)
	}
	defer services.ControlPlane.Close()

	// Run project
	inst, err := services.ControlPlane.Run(ctx, proj)
	if err != nil {
		return fmt.Errorf("run project: %w", err)
	}

	fmt.Printf("Instance started: %s\n", inst.ID)
	fmt.Printf("  PID: %d\n", inst.PID)
	fmt.Printf("  State: %s\n", inst.State)

	if !detach {
		fmt.Println("\nPress Ctrl+C to stop the instance.")
		// In production, this would tail logs and wait for signals
	}

	return nil
}


