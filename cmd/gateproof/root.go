package main

import "github.com/spf13/cobra"

func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:          "gateproof",
		Short:        "Evaluate quality gates through deterministic defect injection",
		SilenceUsage: true,
	}

	root.AddCommand(newVersionCommand())

	return root
}
