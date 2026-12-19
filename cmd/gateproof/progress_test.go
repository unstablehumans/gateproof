package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/i18n"
)

func TestProgressPrinterWritesLocalizedLines(t *testing.T) {
	translator, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatalf("load locales: %v", err)
	}
	var buf bytes.Buffer
	printer := newProgressPrinter(&buf, translator, "ru")

	printer.OnProgress(engine.ProgressEvent{Kind: engine.ProgressStateChanged, State: domain.StateBaseline})
	printer.OnProgress(engine.ProgressEvent{Kind: engine.ProgressScenarioStarted, ScenarioID: "CRYPTO-001"})
	printer.OnProgress(engine.ProgressEvent{Kind: engine.ProgressScenarioCompleted, ScenarioID: "CRYPTO-001", Verdict: evaluator.VerdictBlocked})
	printer.OnProgress(engine.ProgressEvent{Kind: engine.ProgressGateCompleted, Gate: "lint"})
	printer.OnProgress(engine.ProgressEvent{Kind: engine.ProgressUnknown})
	for _, kind := range []engine.ProgressKind{engine.ProgressMutationApplied, engine.ProgressGateStarted, engine.ProgressGateEnded} {
		printer.OnProgress(engine.ProgressEvent{Kind: kind})
	}

	out := buf.String()
	for _, want := range []string{
		"Состояние: BASELINE",
		"Сценарий CRYPTO-001 начат",
		"Сценарий CRYPTO-001 завершён, вердикт: BLOCKED",
		"Проверка lint завершена",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("progress output misses %q:\n%s", want, out)
		}
	}
	if lines := strings.Count(out, "\n"); lines != 4 {
		t.Errorf("progress output has %d lines, want 4 (unknown kinds stay silent):\n%s", lines, out)
	}
}
