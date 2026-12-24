package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/language"
)

func newScenariosCommand(translator *i18n.Translator) *cobra.Command {
	scenarios := &cobra.Command{
		Use:   "scenarios",
		Short: translator.Message(i18n.DefaultLocale, "cli.scenarios.short"),
		Args:  cobra.NoArgs,
		RunE:  func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	run := func(cmd *cobra.Command, args []string) error {
		application, err := app.New()
		if err != nil {
			return err
		}
		cat := application.Catalog()
		locale, _ := cmd.Flags().GetString("locale")
		locale = i18n.ResolveLocale(locale, "")
		message := func(key string) string { return translator.Message(locale, key) }
		var text strings.Builder
		fmt.Fprintf(&text, "%s: %s\n", message("cli.version.catalog"), cat.Version())
		const row = "%-12s %-9s %-10s %-10s %-13s %s\n"
		fmt.Fprintf(&text, row, "ID", message("cli.catalog.version"), message("cli.catalog.category"),
			message("cli.catalog.severity"), message("cli.catalog.optional"), message("cli.catalog.description"))
		summary := func(s catalog.Scenario) {
			optional := message("cli.catalog.no")
			if s.Optional {
				optional = message("cli.catalog.yes")
			}
			fmt.Fprintf(&text, row, s.ID, s.Version, s.Category, s.Severity, optional, s.Description[locale])
		}
		if len(args) == 0 {
			for _, s := range cat.All() {
				summary(s)
			}
		} else {
			s, err := cat.ByID(args[0])
			if err != nil {
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), message("config.reference"))
				return exitError{2}
			}
			summary(s)
			scenarioDetails(&text, s, application.Languages(), message, locale)
		}
		_, err = io.WriteString(cmd.OutOrStdout(), text.String())
		return err
	}
	scenarios.AddCommand(
		&cobra.Command{Use: "list", Short: translator.Message(i18n.DefaultLocale, "cli.list.short"), Args: cobra.NoArgs, RunE: run},
		&cobra.Command{Use: "show ID", Short: translator.Message(i18n.DefaultLocale, "cli.show.short"), Args: cobra.ExactArgs(1), RunE: run},
	)
	return scenarios
}

func scenarioDetails(text *strings.Builder, scenario catalog.Scenario, registry *language.Registry, message func(string) string, locale string) {
	if scenario.CWE != "" {
		fmt.Fprintln(text, scenario.CWE)
	}
	for _, id := range registry.Supported() {
		implementation, ok := scenario.ImplementationFor(id)
		if !ok {
			continue
		}
		// Embedded predicates are pure. With no project facts they identify
		// the requirement (if any) without discovery or toolchain preparation.
		condition := message("cli.catalog.unconditional")
		if applies, reason := implementation.Applicability(language.Facts{Language: id}); !applies {
			condition = message(fmt.Sprintf("cli.catalog.%s", reason))
		}
		fmt.Fprintf(text, "%s: %s\n%s: %s\n", message("cli.catalog.implementation"), id, message("cli.catalog.applicability"), condition)
	}
	fmt.Fprintln(text, message("cli.catalog.evidence"))
	for _, file := range scenario.Evidence.Files {
		fmt.Fprintf(text, "  %s: %s\n", message("cli.catalog.file"), file)
	}
	for _, rule := range scenario.Evidence.Rules {
		fmt.Fprintf(text, "  %s: %s\n", message("cli.catalog.rule"), rule)
	}
	for _, pattern := range scenario.Evidence.Messages {
		fmt.Fprintf(text, "  %s: %q\n", message("cli.catalog.message"), pattern)
	}
	for _, d := range scenario.Evidence.Diagnostics {
		fmt.Fprintf(text, "  %s: %q\n", message("cli.catalog.diagnostic"), d.Prefix())
	}
	fmt.Fprintf(text, "%s: %s\n", message("cli.catalog.guidance"), scenario.Recommendations[locale])
}
