package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/report"
	"github.com/unstablehumans/gateproof/internal/source"
	"github.com/unstablehumans/gateproof/internal/storage"
	"github.com/unstablehumans/gateproof/internal/usage"
	"github.com/unstablehumans/gateproof/internal/workspace"
)

// exitError carries a scan exit code through cobra to main. Its message
// never prints; main maps the code onto the process exit status.
type exitError struct{ code int }

func (e exitError) Error() string { return fmt.Sprintf("exit code %d", e.code) }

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
	configFile                           string
	target, targetPath                   string
	locale                               string
	format                               string
	timeout                              time.Duration
	minimum, ref, profile                string
	parallel                             string
	trusted                              bool
	includeIDs, excludeIDs               []string
	includeCategories, excludeCategories []string
}

func newScanCommand(translator *i18n.Translator) *cobra.Command {
	flags := scanFlags{}
	scan := &cobra.Command{
		Use:   "scan [source]",
		Short: translator.Message(i18n.DefaultLocale, "cli.scan.short"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			flags.locale, _ = cmd.Flags().GetString("locale")
			if cmd.Flags().Changed("timeout") && flags.timeout == 0 || cmd.Flags().Changed("trust-remote") && !flags.trusted {
				return exitError{usageError(cmd.ErrOrStderr(), translator, flags.locale)}
			}
			byID, byPath := cmd.Flags().Changed("target"), cmd.Flags().Changed("target-path")
			if byID && byPath || byID && flags.target == "" || byPath && flags.targetPath == "" {
				return invocationError(cmd.ErrOrStderr(), translator, flags.locale, "scan.selectors")
			}
			for _, name := range []string{"config", "format", "profile", "ref", "min-prevention-rate"} {
				f := cmd.Flags().Lookup(name)
				if f.Changed && f.Value.String() == "" {
					return exitError{usageError(cmd.ErrOrStderr(), translator, flags.locale)}
				}
			}
			return runScan(translator, cmd.Context(), cmd.OutOrStdout(), cmd.ErrOrStderr(), args, flags)
		},
	}
	f := scan.Flags()
	f.StringVar(&flags.configFile, "config", "", "explicit configuration file")
	f.StringVar(&flags.target, "target", "", "assess the target with this identifier")
	f.StringVar(&flags.targetPath, "target-path", "", translator.Message(i18n.DefaultLocale, "cli.flag.target_path"))
	f.StringVar(&flags.format, "format", "", translator.Message(i18n.DefaultLocale, "cli.scan.format"))
	f.DurationVar(&flags.timeout, "timeout", 0, "assessment time ceiling (caller limit)")
	f.StringVar(&flags.minimum, "min-prevention-rate", "", "minimum prevention percent")
	f.StringVar(&flags.ref, "ref", "", "Git ref")
	f.StringVar(&flags.parallel, "parallel", "", "maximum scenarios executing at once (1-32, default 1)")
	f.BoolVar(&flags.trusted, "trust-remote", false, "acknowledge a trusted remote workload")
	f.StringVar(&flags.profile, "profile", "", "selection profile")
	f.StringArrayVar(&flags.includeIDs, "include-id", nil, "include scenario")
	f.StringArrayVar(&flags.excludeIDs, "exclude-id", nil, "exclude scenario")
	f.StringArrayVar(&flags.includeCategories, "include-category", nil, "include category")
	f.StringArrayVar(&flags.excludeCategories, "exclude-category", nil, "exclude category")
	return scan
}

// runScan executes one assessment and renders its report. Every
// invocation failure returns exitError so main maps the §14 exit codes.
func runScan(
	translator *i18n.Translator,
	ctx context.Context,
	stdout, stderr io.Writer,
	args []string,
	flags scanFlags,
) error {
	path := "."
	if len(args) == 1 {
		path = args[0]
	}
	locale := i18n.ResolveLocale(flags.locale, "")
	invalid := func() error { return exitError{usageError(stderr, translator, locale)} }
	// The scenario concurrency limit is a trusted caller decision: an
	// integer between 1 and 32, defaulting to sequential execution.
	parallel := 1
	if flags.parallel != "" {
		n, parseErr := strconv.Atoi(flags.parallel)
		if parseErr != nil || n < 1 || n > 32 {
			return invalid()
		}
		parallel = n
	}
	if !slices.Contains(translator.Locales(), locale) || flags.timeout < 0 || !slices.Contains([]string{"", "terminal", "json", "html"}, flags.format) || flags.minimum != "" && !report.ValidMinimum(flags.minimum) {
		return invalid()
	}
	selection, err := flags.selection()
	if err != nil {
		return invalid()
	}
	var src engine.SourceProvider
	kind := "local"
	var name string
	if strings.Contains(path, "://") {
		remote := source.Git{URL: path, Ref: flags.ref, Policy: scanSource("").Policy}
		if !flags.trusted || remote.Validate() != nil {
			return invocationError(stderr, translator, locale, "scan.remote")
		}
		u, _ := url.Parse(path)
		name = strings.TrimSuffix(filepath.Base(u.Path), ".git")
		kind = "git"
		src = remote
	} else {
		if flags.ref != "" || flags.trusted {
			return invalid()
		}
		if info, err := os.Stat(path); err != nil || !info.IsDir() {
			return invocationError(stderr, translator, locale, "scan.path")
		}
		abs, err := workspace.ResolveSource(path)
		if err != nil || workspace.CheckTempParent(abs, os.TempDir()) != nil {
			scanDiagnostic(stderr, translator, locale, workspace.ErrStorage)
			return exitError{4}
		}
		name = filepath.Base(abs)
		src = scanSource(abs)
	}
	scanCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	stopSignals := forwardSignals(cancel)
	defer stopSignals()

	printer := &pendingProgress{printer: newProgressPrinter(stderr, translator, locale)}
	progress := engine.NewPublisher(printer)

	application, err := app.New()
	if err != nil {
		return err
	}
	started := time.Now()
	scanCtx, scope := usage.Begin(scanCtx, true)
	defer scope.Stop()
	result := application.Scan(scanCtx, app.ScanOptions{
		ConfigFile:          flags.configFile,
		Target:              flags.target,
		TargetPath:          flags.targetPath,
		Preview:             func(p app.ScanPreview) error { return printScanPreview(stderr, translator, p) },
		Locale:              flags.locale,
		Timeout:             flags.timeout,
		Parent:              os.TempDir(),
		Source:              src,
		Selection:           selection,
		Format:              flags.format,
		ScenarioConcurrency: parallel,
		OnLocale:            printer.resolve,
		Warn:                warnOnce(stderr),
	}, progress)

	scope.Stop()
	format := flags.format
	if result.Settings != nil {
		locale = result.Settings.Locale
		format = result.Settings.Format
	}
	printer.resolve(locale)
	setOutputLocale(stdout, locale)
	if result.Err != nil {
		scanDiagnostic(stderr, translator, locale, result.Err)
	}
	var diagnostic *config.Diagnostic
	var pathErr *engine.PathError
	if errors.As(result.Err, &diagnostic) || errors.As(result.Err, &pathErr) {
		return exitError{2}
	}
	assessmentID, err := report.NewAssessmentID()
	if err != nil {
		return err
	}
	built := report.Build(result, assessmentID, time.Since(started))
	built.ResourceUsage = scope.Peaks()
	if result.Settings == nil {
		// Capture can fail before the project configuration is available.
		built.Selection.Locale = flags.locale
		built.Selection.Format = flags.format
	}
	built.Project.Name = report.BaseName(name)
	built.Project.Kind = kind
	if flags.minimum != "" {
		built.SetThreshold(flags.minimum)
	}
	if err := renderReport(stdout, built, translator, locale, format); err != nil {
		return err
	}
	return exitError{scanExitCode(result, built)}
}

func (f scanFlags) selection() (*config.Selection, error) {
	if f.profile == "" && len(f.includeIDs)+len(f.excludeIDs)+len(f.includeCategories)+len(f.excludeCategories) == 0 {
		return nil, nil
	}
	if f.profile == "" {
		f.profile = "standard"
	}
	s := config.Selection{Profile: f.profile, Include: config.Filter{IDs: f.includeIDs}, Exclude: config.Filter{IDs: f.excludeIDs}}
	for filter, names := range map[*config.Filter][]string{&s.Include: f.includeCategories, &s.Exclude: f.excludeCategories} {
		for _, name := range names {
			category, err := domain.ParseCategory(name)
			if err != nil {
				return nil, err
			}
			filter.Categories = append(filter.Categories, category)
		}
	}
	return &s, nil
}

func printScanPreview(w io.Writer, t *i18n.Translator, p app.ScanPreview) error {
	msg := func(key string) string { return t.Message(p.Locale, key) }
	clean := i18n.SingleLine
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s (%s) → %s\n%s %s\n", msg("report.target"), clean(p.ID), clean(p.Language), clean(p.Directory), msg("scan.owner"), clean(p.ProjectRoot))
	if p.Manifest != "" {
		fmt.Fprintf(&b, "%s %s\n", msg("scan.manifest"), clean(p.Manifest))
	}
	for _, gate := range p.Gates {
		fmt.Fprintf(&b, "%s %s → %s\n", msg("scan.check"), clean(gate.Name), clean(gate.Directory))
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func scanDiagnostic(w io.Writer, t *i18n.Translator, locale string, err error) {
	var d *config.Diagnostic
	var g *app.GateError
	var target *engine.TargetError
	var pathErr *engine.PathError
	switch {
	case errors.Is(err, storage.ErrLimit):
		_, _ = fmt.Fprintln(w, t.Message(locale, "scan.capacity"))
	case errors.Is(err, workspace.ErrStorage):
		_, _ = fmt.Fprintln(w, t.Message(locale, "scan.storage"))
	case errors.As(err, &d):
		_, _ = fmt.Fprintln(w, d.Message(t, locale))
	case errors.As(err, &g):
		_, _ = fmt.Fprintln(w, t.Message(locale, "scan.gate"), i18n.SingleLine(g.Name), i18n.SingleLine(g.Program))
	case errors.As(err, &pathErr):
		key := "scan.target_path"
		switch pathErr.Reason {
		case "FORBIDDEN":
			key = "scan.target_restricted"
		case "DUPLICATE":
			key = "scan.target_ambiguous"
		}
		_, _ = fmt.Fprintln(w, t.Message(locale, key))
	case errors.As(err, &target):
		if len(target.IDs) == 0 {
			_, _ = fmt.Fprintln(w, t.Message(locale, "scan.no_targets"))
			return
		}
		_, _ = fmt.Fprintln(w, t.Message(locale, "scan.target"), i18n.SingleLine(strings.Join(target.IDs, ", ")))
	default:
		_, _ = fmt.Fprintln(w, t.Message(locale, "scan.failed"))
	}
}

// invocationError prints one localized invocation failure and exits 2.
func invocationError(w io.Writer, translator *i18n.Translator, locale, key string) error {
	message := translator.Message(locale, key)
	_, _ = fmt.Fprintln(w, message)
	return exitError{2}
}

// errInterrupted is the cancellation cause recorded for an interrupt
// signal; the engine maps it to CANCELLED and scan exits 130.
var errInterrupted = errors.New("scan interrupted")

// forwardSignals cancels the scan context on SIGINT and SIGTERM so the
// engine stops scheduling and cleans up. The loop keeps draining the
// channel so interrupts arriving during cleanup stay observable instead of
// being swallowed by a full buffer.
func forwardSignals(cancel context.CancelCauseFunc) (stop func()) {
	signals := make(chan os.Signal, 1)
	done := make(chan struct{})
	var once sync.Once
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		for {
			select {
			case <-signals:
				cancel(errInterrupted)
			case <-done:
				return
			}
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
