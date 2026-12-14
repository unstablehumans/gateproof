package main

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/report"
)

func newReportCommand(t *i18n.Translator) *cobra.Command {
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
			return renderReport(cmd.OutOrStdout(), saved.Report, t, locale, format)
		},
	}
	cmd.Flags().StringVar(&format, "format", "terminal", t.Message(i18n.DefaultLocale, "cli.flag.format"))
	return cmd
}

func renderReport(w io.Writer, r report.Report, t *i18n.Translator, locale, format string) error {
	if format == "html" {
		return report.WriteHTML(w, r)
	}
	if format == "json" {
		return report.WriteJSON(w, r)
	}
	_, err := io.WriteString(w, r.Terminal(t, locale))
	return err
}
