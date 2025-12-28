package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var uiCmd = &cobra.Command{
	Use:   "ui",
	Short: "Launch desktop UI",
	Long:  "Launches the Jetpack desktop application.",
	RunE:  runUI,
}

func runUI(cmd *cobra.Command, args []string) error {
	fmt.Println("Launching desktop UI...")
	fmt.Println("(Desktop UI not yet implemented - run 'jetpack-desktop' binary instead)")
	return nil
}


