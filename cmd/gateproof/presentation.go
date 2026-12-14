package main

import (
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/x/term"
)

// A nil probe denotes plain output. Read the current width at rendering
// time so resizing a terminal does not leave a stale line length.
type terminalWidth func() int

func (width terminalWidth) columns() int {
	if width == nil {
		return 0
	}
	return max(width(), 0)
}

func probeTerminal(w io.Writer) terminalWidth {
	f, ok := w.(*os.File)
	if !ok || !term.IsTerminal(f.Fd()) {
		return nil
	}
	return func() int {
		width, _, err := term.GetSize(f.Fd())
		if err != nil {
			return 0
		}
		return width
	}
}

type presentation struct {
	output, activity terminalWidth
}

func choosePresentation(out, diag terminalWidth) presentation {
	kind := os.Getenv("TERM")
	if kind == "" || strings.EqualFold(kind, "dumb") || os.Getenv("CI") != "" || os.Getenv("NO_COLOR") != "" || out.columns() == 0 {
		return presentation{}
	}
	d := presentation{output: out}
	if diag.columns() > 0 {
		d.activity = diag
	}
	return d
}
