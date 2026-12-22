package main

import (
	"slices"

	"github.com/spf13/cobra"

	"github.com/unstablehumans/gateproof/internal/i18n"
)

type commandLine struct {
	*cobra.Command
	locale            string
	started           bool
	invalidHelpLocale bool
}

func buildCLI(translator *i18n.Translator) *commandLine {
	root := &commandLine{Command: &cobra.Command{
		Use:           "gateproof",
		Short:         translator.Message(i18n.DefaultLocale, "cli.root.short"),
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
	}}
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().StringVar(&root.locale, "locale", "", translator.Message(i18n.DefaultLocale, "cli.flag.locale"))
	validLocale := func() bool {
		return !root.PersistentFlags().Changed("locale") || slices.Contains(translator.Locales(), root.locale)
	}
	root.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		if !validLocale() {
			return exitError{usageError(cmd.ErrOrStderr(), translator, "")}
		}
		root.started = true
		return nil
	}

	root.SetHelpFunc(func(cmd *cobra.Command, _ []string) {
		// Cobra handles --help before PersistentPreRunE and discards errors.
		if !validLocale() {
			root.invalidHelpLocale = true
			return
		}
		_, _ = cmd.OutOrStdout().Write([]byte(helpText(cmd, translator, root.locale)))
	})
	root.RunE = func(cmd *cobra.Command, _ []string) error { return cmd.Help() }
	root.SetHelpCommand(newHelpCommand(root.Command, translator))
	root.AddCommand(newVersionCommand(translator, releaseTag()))
	root.AddCommand(newUpdateCommand(translator, releaseTag(), nil))
	root.AddCommand(newInitCommand(translator))
	root.AddCommand(newValidateCommand(translator))
	root.AddCommand(newScenariosCommand(translator))
	root.AddCommand(newScanCommand(translator))
	root.AddCommand(newReportCommand(translator))
	return root
}
