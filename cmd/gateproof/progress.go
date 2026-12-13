package main

import (
	"fmt"
	"io"

	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/i18n"
)

// progressPrinter writes one localized progress line per engine event.
// Verdicts and identifiers stay locale-independent.
type progressPrinter struct {
	w          io.Writer
	translator *i18n.Translator
	locale     string
}

func newProgressPrinter(w io.Writer, translator *i18n.Translator, locale string) progressPrinter {
	return progressPrinter{w: w, translator: translator, locale: locale}
}

// OnProgress renders one event. Unknown kinds stay silent.
func (p progressPrinter) OnProgress(event engine.ProgressEvent) {
	var line string
	switch event.Kind {
	case engine.ProgressStateChanged:
		line = p.message("progress.state.changed", event.State)
	case engine.ProgressScenarioStarted:
		line = p.message("progress.scenario.started", event.ScenarioID)
	case engine.ProgressScenarioCompleted:
		line = p.message("progress.scenario.completed", event.ScenarioID, event.Verdict)
	case engine.ProgressGateCompleted:
		line = p.message("progress.gate.completed", event.Gate)
	}
	if line == "" {
		return
	}
	_, _ = fmt.Fprintln(p.w, line)
}

// message resolves the key in the active locale and formats it.
func (p progressPrinter) message(key string, args ...any) string {
	message := p.translator.Message(p.locale, key)
	if len(args) > 0 {
		message = fmt.Sprintf(message, args...)
	}
	return message
}
