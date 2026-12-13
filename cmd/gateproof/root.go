package main

import (
	"github.com/spf13/cobra"

	"github.com/unstablehumans/gateproof/internal/i18n"
)

func newRootCommand() *cobra.Command {
	translator, err := i18n.NewEmbedded()
	if err != nil {
		// The CLI cannot start without its locale bundles.
		panic(err) //nolint:forbidigo // composition failure before any output
	}
	root := &cobra.Command{
		Use:           "gateproof",
		Short:         translator.Message(i18n.DefaultLocale, "cli.root.short"),
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.AddCommand(newVersionCommand())
	root.AddCommand(newScanCommand(translator))

	return root
}
