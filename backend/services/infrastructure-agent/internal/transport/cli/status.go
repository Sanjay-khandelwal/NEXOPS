package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Check agent status",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Checking infrastructure agent status...")
		},
	}
}
