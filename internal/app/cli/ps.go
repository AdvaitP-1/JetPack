package cli

import (
	"context"
	"fmt"
	"text/tabwriter"
	"time"

	"github.com/jetpack-io/jetpack/internal/app/composition"
	"github.com/spf13/cobra"
)

var psCmd = &cobra.Command{
	Use:   "ps",
	Short: "List instances",
	Long:  "Lists all running and stopped instances.",
	RunE:  runPs,
}

func runPs(cmd *cobra.Command, args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Wire dependencies
	services, err := composition.Wire()
	if err != nil {
		return fmt.Errorf("wire services: %w", err)
	}
	defer services.ControlPlane.Close()

	// List instances
	instances, err := services.ControlPlane.List(ctx)
	if err != nil {
		return fmt.Errorf("list instances: %w", err)
	}

	if len(instances) == 0 {
		fmt.Println("No instances found.")
		return nil
	}

	// Print table
	w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "INSTANCE ID\tPROJECT\tSTATE\tPID\tCREATED")

	for _, inst := range instances {
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\n",
			inst.ID,
			inst.ProjectName,
			inst.State,
			inst.PID,
			inst.CreatedAt.Format("2006-01-02 15:04:05"),
		)
	}

	w.Flush()
	return nil
}


