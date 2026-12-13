package main

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/unstablehumans/gateproof/internal/domain"
)

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print GateProof engine and catalog versions",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return printVersions(cmd.OutOrStdout())
		},
	}
}

func printVersions(w io.Writer) error {
	_, err := fmt.Fprintf(w, "engine version: %s\ncatalog version: %s\n", domain.EngineVersion, domain.CatalogVersion)
	return err
}
