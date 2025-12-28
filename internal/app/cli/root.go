// Package cli implements the Jetpack CLI commands.
package cli

import (
	"github.com/spf13/cobra"
)

var (
	// Global flags
	configFile string
	verbose    bool
)

// rootCmd is the root command for the CLI.
var rootCmd = &cobra.Command{
	Use:   "jetpack",
	Short: "Jetpack - Fast, isolated workload execution",
	Long: `Jetpack runs container-like isolated workloads with fast dev iteration.
No Docker daemon required. Direct namespace and cgroups control on Linux.
VM-backed execution on macOS.`,
	SilenceUsage: true,
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configFile, "config", "c", "jetpack.yaml", "config file path")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")

	// Add subcommands
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(buildCmd)
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(psCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(uiCmd)
}


