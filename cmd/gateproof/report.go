package main

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/report"
)

func newReportCommand(t *i18n.Translator, width terminalWidth) *cobra.Command {
	var plain bool
	var format string
	cmd := &cobra.Command{
		Use:   "report FILE",
		Short: t.Message(i18n.DefaultLocale, "cli.report.short"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			locale, _ := cmd.Flags().GetString("locale")
			reject := func() error {
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), t.Message(locale, "report.invalid"))
				return exitError{2}
			}
			if format != "terminal" && format != "json" {
				return reject()
			}
			saved, err := report.ReadFile(args[0])
			if err != nil {
				return reject()
			}
			locale = i18n.ResolveLocale(locale, saved.Selection.Locale)
			setOutputLocale(cmd.OutOrStdout(), locale)
			if format == "json" {
				return saved.WriteJSON(cmd.OutOrStdout())
			}
			columns := 0
			if !plain {
				columns = width.columns()
			}
			return renderReport(cmd.OutOrStdout(), saved.Report, t, locale, format, columns)
		},
	}
	cmd.Flags().BoolVar(&plain, "plain", false, t.Message(i18n.DefaultLocale, "cli.flag.plain"))
	cmd.Flags().StringVar(&format, "format", "terminal", t.Message(i18n.DefaultLocale, "cli.flag.format"))
	return cmd
}

func renderReport(w io.Writer, r report.Report, t *i18n.Translator, locale, format string, columns int) error {
	if format == "json" {
		return report.WriteJSON(w, r)
	}
	_, err := io.WriteString(w, r.TerminalWithWidth(t, locale, columns))
	return err
}
