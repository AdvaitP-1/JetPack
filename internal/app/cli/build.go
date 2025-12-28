package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/jetpack-io/jetpack/internal/app/composition"
	"github.com/jetpack-io/jetpack/internal/domain/project"
	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build a project",
	Long:  "Prepares a project for execution (pulls/unpacks rootfs, etc.).",
	RunE:  runBuild,
}

func runBuild(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Load project
	proj, err := project.LoadFromFile(configFile)
	if err != nil {
		return fmt.Errorf("load project: %w", err)
	}

	fmt.Printf("Building project: %s\n", proj.Name)

	// Wire dependencies
	services, err := composition.Wire()
	if err != nil {
		return fmt.Errorf("wire services: %w", err)
	}
	defer services.ControlPlane.Close()

	// Build project
	artifact, err := services.ControlPlane.Build(ctx, proj)
	if err != nil {
		return fmt.Errorf("build project: %w", err)
	}

	fmt.Printf("Build complete!\n")
	fmt.Printf("  Rootfs: %s\n", artifact.RootfsPath)
	fmt.Printf("  Config Hash: %s\n", artifact.ConfigHash)

	return nil
}


