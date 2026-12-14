package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/i18n"
)

func newVersionCommand(translator *i18n.Translator) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: translator.Message(i18n.DefaultLocale, "cli.version.short"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			locale, _ := cmd.Flags().GetString("locale")
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "%s: %s\n%s: %s\n",
				translator.Message(locale, "cli.version.engine"), domain.EngineVersion,
				translator.Message(locale, "cli.version.catalog"), domain.CatalogVersion)
			return err
		},
	}
}
