package cli

import "github.com/spf13/cobra"

func Execute() error {
	root := &cobra.Command{
		Use:   "infra-agent",
		Short: "Infrastructure monitoring agent",
	}

	root.AddCommand(newRunCommand())
	root.AddCommand(newStatusCommand())

	return root.Execute()
}
