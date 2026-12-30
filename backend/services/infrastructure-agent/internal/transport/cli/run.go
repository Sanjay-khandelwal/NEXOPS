package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newRunCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "run",
		Short: "Start infrastructure monitoring",
		RunE: func(cmd *cobra.Command, args []string) error {

			fmt.Println("Starting infrastructure agent...")

			// Next:
			// Load configuration
			// Initialize dependencies
			// Start collectors

			return nil
		},
	}
}
