package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/report"
	"github.com/unstablehumans/gateproof/internal/source"
)

// exitError carries a scan exit code through cobra to main. Its message
// never prints; main maps the code onto the process exit status.
type exitError struct{ code int }

func (e exitError) Error() string { return fmt.Sprintf("scan exit code %d", e.code) }

// scanSource is the documented source selection for scan: every regular
// file of the project is eligible except what the capture policy itself
// prunes (repository administration data, recognized sensitive names,
// files and content) under the default entry, byte and time limits. The
// source package's policy is supplied by the trusted caller, so the
// selection lives with the CLI.
func scanSource(dir string) source.Local {
	return source.Local{Dir: dir, Policy: source.Policy{
		Include: func(string) bool { return true },
	}}
}

// scanFlags holds the parsed scan invocation.
type scanFlags struct {
	configFile        string
	target            string
	locale            string
	format            string
	timeout           time.Duration
	minPreventionRate float64
}

func newScanCommand(translator *i18n.Translator) *cobra.Command {
	flags := scanFlags{minPreventionRate: -1, timeout: 0, format: "terminal"}
	scan := &cobra.Command{
		Use:   "scan [path]",
		Short: translator.Message(i18n.DefaultLocale, "cli.scan.short"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runScan(cmd.Context(), cmd.OutOrStdout(), cmd.ErrOrStderr(), args, flags)
		},
	}
	f := scan.Flags()
	f.StringVar(&flags.configFile, "config", "", "explicit configuration file")
	f.StringVar(&flags.target, "target", "", "assess the target with this identifier")
	f.StringVar(&flags.locale, "locale", "", "message locale (en, ru)")
	f.StringVar(&flags.format, "format", "terminal", "report format (terminal, json)")
	f.DurationVar(&flags.timeout, "timeout", 0, "assessment time ceiling (caller limit)")
	f.Float64Var(&flags.minPreventionRate, "min-prevention-rate", -1, "minimum prevention rate in percent; misses alone stay exit 0 without it")
	return scan
}

// runScan executes one local assessment and renders its report. Every
// invocation failure returns exitError so main maps the §14 exit codes.
func runScan(
	ctx context.Context,
	stdout, stderr io.Writer,
	args []string,
	flags scanFlags,
) error {
	path := "."
	if len(args) == 1 {
		path = args[0]
	}
	translator, err := i18n.NewEmbedded()
	if err != nil {
		return err
	}
	if info, statErr := os.Stat(path); statErr != nil || !info.IsDir() {
		return invocationError(stderr, translator, flags.locale, "scan.path", path)
	}
	if flags.format != "terminal" && flags.format != "json" {
		return invocationError(stderr, translator, flags.locale, "config.value", flags.format)
	}
	if flags.locale != "" && !slices.Contains(translator.Locales(), flags.locale) {
		return invocationError(stderr, translator, flags.locale, "config.value", flags.locale)
	}
	if flags.minPreventionRate < -1 || flags.minPreventionRate > 100 {
		return invocationError(stderr, translator, flags.locale, "config.value", flags.minPreventionRate)
	}
	if flags.timeout < 0 {
		return invocationError(stderr, translator, flags.locale, "config.value", flags.timeout)
	}

	cfg, err := app.ReadScanConfig(app.ScanOptions{Path: path, ConfigFile: flags.configFile})
	if err != nil {
		reportDiagnostic(stderr, translator, flags.locale, err)
		return exitError{2}
	}
	locale := i18n.ResolveLocale(flags.locale, cfg.Locale)

	scanCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	stopSignals := forwardSignals(cancel)
	defer stopSignals()

	progress := engine.NewPublisher(newProgressPrinter(stderr, translator, locale))

	parent, err := os.MkdirTemp("", "gateproof-scan-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(parent) }()

	application, err := app.New()
	if err != nil {
		return err
	}
	started := time.Now()
	result := application.Scan(scanCtx, app.ScanOptions{
		Path:       path,
		ConfigFile: flags.configFile,
		Locale:     flags.locale,
		Timeout:    flags.timeout,
		Parent:     parent,
		Source:     scanSource(path),
		Warn:       warnOnce(stderr),
	}, progress)

	assessmentID, err := report.NewAssessmentID()
	if err != nil {
		return err
	}
	built := report.Build(result, assessmentID, time.Since(started))
	if result.Err != nil {
		// Engine errors are safe by construction: capture, preparation and
		// gate failures carry categories or relative paths, never captured
		// output or arguments.
		_, _ = fmt.Fprintf(stderr, "%v\n", result.Err)
	}
	if err := renderReport(stdout, built, translator, locale, flags.format); err != nil {
		return err
	}

	var threshold *float64
	if flags.minPreventionRate >= 0 {
		minimum := flags.minPreventionRate / 100
		threshold = &minimum
	}
	return exitError{scanExitCode(result, built, threshold)}
}

// renderReport writes the report to stdout in the requested format.
func renderReport(
	w io.Writer,
	r report.Report,
	translator *i18n.Translator,
	locale, format string,
) error {
	switch format {
	case "json":
		data, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(w, string(data))
		return err
	default:
		_, err := fmt.Fprint(w, r.Terminal(translator, locale))
		return err
	}
}

// reportDiagnostic prints a configuration failure with its localized
// reason. The reason is a stable key; the field locates the problem.
func reportDiagnostic(w io.Writer, translator *i18n.Translator, locale string, err error) {
	var diagnostic *config.Diagnostic
	if !errors.As(err, &diagnostic) {
		_, _ = fmt.Fprintln(w, err)
		return
	}
	message := translator.Message(locale, "config."+diagnostic.Reason)
	_, _ = fmt.Fprintf(w, "%s (%s)\n", message, diagnostic.Field)
}

// invocationError prints one localized invocation failure and exits 2.
func invocationError(w io.Writer, translator *i18n.Translator, locale, key string, detail any) error {
	message := translator.Message(locale, key)
	if detail != nil {
		message = fmt.Sprintf(message, detail)
	}
	_, _ = fmt.Fprintln(w, message)
	return exitError{2}
}

// forwardSignals cancels the scan context on SIGINT and SIGTERM so the
// engine stops scheduling and cleans up; the exit code is 130.
func forwardSignals(cancel context.CancelCauseFunc) (stop func()) {
	signals := make(chan os.Signal, 1)
	done := make(chan struct{})
	var once sync.Once
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case <-signals:
			cancel(errors.New("scan interrupted"))
		case <-done:
		}
	}()
	return func() {
		once.Do(func() {
			signal.Stop(signals)
			close(done)
		})
	}
}

// warnOnce returns the native-execution warning sink writing to stderr.
func warnOnce(w io.Writer) func(string) error {
	return func(message string) error {
		_, err := fmt.Fprintln(w, message)
		return err
	}
}
