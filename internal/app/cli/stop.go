package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/jetpack-io/jetpack/internal/app/composition"
	"github.com/jetpack-io/jetpack/internal/domain/instance"
	"github.com/spf13/cobra"
)

var (
	force          bool
	timeoutSeconds int
)

var stopCmd = &cobra.Command{
	Use:   "stop <instance-id>",
	Short: "Stop an instance",
	Long:  "Stops a running instance gracefully or forcefully.",
	Args:  cobra.ExactArgs(1),
	RunE:  runStop,
}

func init() {
	stopCmd.Flags().BoolVarP(&force, "force", "f", false, "force stop (kill)")
	stopCmd.Flags().IntVarP(&timeoutSeconds, "timeout", "t", 30, "graceful shutdown timeout")
}

func runStop(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSeconds+10)*time.Second)
	defer cancel()

	instanceID := instance.InstanceID(args[0])

	// Wire dependencies
	services, err := composition.Wire()
	if err != nil {
		return fmt.Errorf("wire services: %w", err)
	}
	defer services.ControlPlane.Close()

	// Stop instance
	options := instance.StopOptions{
		Timeout: time.Duration(timeoutSeconds) * time.Second,
		Force:   force,
	}

	if err := services.ControlPlane.Stop(ctx, instanceID, options); err != nil {
		return fmt.Errorf("stop instance: %w", err)
	}

	fmt.Printf("Instance %s stopped.\n", instanceID)
	return nil
}


