package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/i18n"
)

// Delimit the entire linker value so offline verification distinguishes
// preview.1 from preview.10 even in a cross-compiled, trimmed binary.
var releaseMarker string

func releaseTag() string {
	tag, ok := strings.CutPrefix(releaseMarker, "GateProofCLI[")
	if !ok {
		return ""
	}
	tag, ok = strings.CutSuffix(tag, "]")
	if !ok || !validTag(tag) {
		return ""
	}
	return tag
}

func newVersionCommand(translator *i18n.Translator, tag string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: translator.Message(i18n.DefaultLocale, "cli.version.short"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			locale, _ := cmd.Flags().GetString("locale")
			if tag != "" {
				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s: %s\n", translator.Message(locale, "cli.version.release"), tag); err != nil {
					return err
				}
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "%s: %s\n%s: %s\n",
				translator.Message(locale, "cli.version.engine"), domain.EngineVersion,
				translator.Message(locale, "cli.version.catalog"), domain.CatalogVersion)
			return err
		},
	}
}
