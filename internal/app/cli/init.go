package cli

import (
	"fmt"
	"os"

	"github.com/jetpack-io/jetpack/internal/domain/project"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new jetpack.yaml",
	Long:  "Creates a template jetpack.yaml file in the current directory.",
	RunE:  runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	targetPath := "jetpack.yaml"

	// Check if file already exists
	if _, err := os.Stat(targetPath); err == nil {
		return fmt.Errorf("jetpack.yaml already exists")
	}

	// Generate template
	template := project.GenerateTemplate()

	// Write to file
	if err := os.WriteFile(targetPath, template, 0644); err != nil {
		return fmt.Errorf("write template: %w", err)
	}

	fmt.Printf("Created %s\n", targetPath)
	fmt.Println("Edit the file and run 'jetpack run' to start your workload.")

	return nil
}


