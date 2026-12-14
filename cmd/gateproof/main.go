package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/unstablehumans/gateproof/internal/i18n"
)

func main() {
	// Keep broken stdout/stderr pipes on the ordinary write-error path.
	// A caught signal resets on exec, so native gates keep their own policy.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	os.Exit(execute(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// Cobra help and progress callbacks cannot return write failures.
type checkedWriter struct {
	writer io.Writer
	err    error
	locale string
}

// Commands learn the configured or saved locale only after parsing input.
func setOutputLocale(w io.Writer, locale string) {
	if out, ok := w.(*checkedWriter); ok {
		out.locale = locale
	}
}

func (w *checkedWriter) Write(data []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	n, err := w.writer.Write(data)
	if n < len(data) && err == nil {
		err = io.ErrShortWrite
	}
	w.err = err
	return n, err
}

func execute(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	display := choosePresentation(probeTerminal(stdout), probeTerminal(stderr))
	return display.execute(args, stdin, stdout, stderr)
}

func (display presentation) execute(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	translator, err := i18n.NewEmbedded()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "GateProof: unavailable locale bundles")
		return 4
	}
	out, diag := &checkedWriter{writer: stdout}, &checkedWriter{writer: stderr}
	cli := buildCLI(translator, display)
	cli.SetArgs(append([]string{}, args...)) // nil would make Cobra read os.Args
	cli.SetIn(stdin)
	cli.SetOut(out)
	cli.SetErr(diag)
	err = cli.Execute()
	locale := i18n.ResolveLocale(cli.locale, out.locale)
	var exit exitError
	switch {
	case diag.err != nil:
		return 4
	case out.err != nil:
		_, _ = fmt.Fprintln(diag, translator.Message(locale, "cli.error.output"))
		return 4
	case cli.invalidHelpLocale:
		return usageError(diag, translator, "")
	case err == nil:
		return 0
	case errors.As(err, &exit):
		return exit.code
	case !cli.started:
		return usageError(diag, translator, usageLocale(args))
	default:
		_, _ = fmt.Fprintln(diag, translator.Message(locale, "cli.error.host"))
		return 4
	}
}

// Cobra can reject a command or flag before parsing --locale. Inspect only
// the locale for diagnostics and leave all command decisions to Cobra.
func usageLocale(args []string) string {
	var locale string
	for i, arg := range args {
		if arg == "--" {
			break
		}
		if arg == "--locale" && i+1 < len(args) {
			locale = args[i+1]
		} else if value, ok := strings.CutPrefix(arg, "--locale="); ok {
			locale = value
		}
	}
	return locale
}

func usageError(w io.Writer, translator *i18n.Translator, locale string) int {
	if _, err := fmt.Fprintln(w, translator.Message(locale, "cli.error.usage")); err != nil {
		return 4
	}
	return 2
}
