package main

import (
	"fmt"
	"io"

	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/report"
)

// progressPrinter writes one localized progress line per engine event.
// Verdicts and identifiers stay locale-independent.
type progressPrinter struct {
	w          io.Writer
	translator *i18n.Translator
	locale     string
	live       *activityLine
}

func newProgressPrinter(w io.Writer, translator *i18n.Translator, locale string) progressPrinter {
	return progressPrinter{w: w, translator: translator, locale: locale}
}

// OnProgress renders one event. Unknown kinds stay silent.
func (p progressPrinter) OnProgress(event engine.ProgressEvent) {
	var line string
	event.ScenarioID = i18n.SingleLine(event.ScenarioID)
	switch event.Kind {
	case engine.ProgressStateChanged:
		line = p.message("progress.state.changed", event.State)
	case engine.ProgressScenarioStarted:
		line = p.message("progress.scenario.started", event.ScenarioID)
	case engine.ProgressScenarioCompleted:
		verdict := event.Verdict.String()
		if p.live != nil && p.live.width.columns() > 0 {
			verdict = report.StyledVerdict(event.Verdict)
		}
		line = p.message("progress.scenario.completed", event.ScenarioID, verdict)
	case engine.ProgressGateCompleted:
		line = p.message("progress.gate.completed", i18n.SingleLine(event.Gate))
	}
	if line == "" {
		return
	}
	if p.live != nil {
		_ = p.live.log(line, event)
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

// Hold early state transitions until the captured document selects a locale.
type pendingProgress struct {
	printer progressPrinter
	width   terminalWidth
	ready   bool
	pending []engine.ProgressEvent
}

func newScanProgress(w io.Writer, t *i18n.Translator, width terminalWidth) *pendingProgress {
	return &pendingProgress{printer: newProgressPrinter(w, t, i18n.DefaultLocale), width: width}
}

func (p *pendingProgress) warning(message string) error {
	if p.printer.live != nil {
		return p.printer.live.log(message, engine.ProgressEvent{})
	}
	_, err := fmt.Fprintln(p.printer.w, message)
	return err
}

func (p *pendingProgress) OnProgress(e engine.ProgressEvent) {
	if !p.ready {
		p.pending = append(p.pending, e)
		return
	}
	p.printer.OnProgress(e)
}

func (p *pendingProgress) resolve(locale string) {
	if p.width.columns() > 0 {
		p.printer.live = startActivity(p.printer.w, p.width, p.printer.translator.Message(locale, "progress.completed_count"))
	}
	p.flush(locale)
}

// Early failures can return without a locale callback. Their buffered
// history must be printed exactly once, without starting an animation.
func (p *pendingProgress) finish(locale string) {
	if !p.ready {
		p.flush(locale)
	}
	if p.printer.live != nil {
		p.printer.live.finish()
	}
}

func (p *pendingProgress) flush(locale string) {
	p.ready = true
	p.printer.locale = locale
	for _, e := range p.pending {
		p.printer.OnProgress(e)
	}
	p.pending = nil
}
