package report_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/report"
)

func TestMatrixMissingRunAndControls(t *testing.T) {
	r := report.Build(testResult(), "id", time.Second)
	r.Scenarios[0].Description["en"] = "description\nforged\x1b[2J"
	r.Selection.Gates = append(r.Selection.Gates, report.Definition{Name: "absent\r\nforged"})
	r.Incomplete = true
	r.SetThreshold("100")
	out := r.Terminal(terminalTranslator(t), "en")
	for _, text := range []string{"Scenario × Gate", "not run", "High & Critical Escape Rate", "description", "Incomplete gate", "100%", "lint", "use argon2id", "CRYPTO", "native", "merge"} {
		if !strings.Contains(out, text) {
			t.Errorf("missing %q", text)
		}
	}
	if strings.ContainsAny(out, "\x1b\r") || strings.Contains(out, "\nforged") {
		t.Error("terminal control injection")
	}
	r.SchemaVersion = 1
	r.Scenarios[0].Gates[0].Verdict = evaluator.VerdictUnknown
	if out = r.Terminal(terminalTranslator(t), "en"); !strings.Contains(out, "unavailable") || !strings.Contains(out, "legacy") {
		t.Error("legacy outcomes need explicit unavailable details")
	}
}

func TestThresholdDecisionFromExactCounts(t *testing.T) {
	for _, tt := range []struct {
		minimum   string
		blocked   int
		evaluated int
		partial   bool
		want      string
	}{
		{"66.666666666666666667", 2, 3, false, "below"}, {"66.666666666666666666", 2, 3, false, "confirmed"}, {"12.5", 1, 8, false, "confirmed"}, {"0", 0, 0, false, "no_results"}, {"100", 1, 1, true, "incomplete"},
	} {
		r := report.Report{State: domain.StateCompleted, Incomplete: tt.partial}
		r.Metrics.Blocked = tt.blocked
		r.Metrics.Evaluated = tt.evaluated
		r.SetThreshold(tt.minimum)
		if r.Threshold.Reason != tt.want || r.Threshold.Confirmed != (tt.want == "confirmed") {
			t.Errorf("%v got %v", tt, r.Threshold)
		}
	}
}

func TestPartialSuccessCount(t *testing.T) {
	result := testResult()
	other := result.Scenarios[0].GateRuns[0]
	other.Gate.Name = "slow"
	other.Result.MarkTimedOut()
	result.EffectiveGates = append(result.EffectiveGates, other.Gate)
	result.Scenarios[0].GateRuns = append(result.Scenarios[0].GateRuns, other)
	r := report.Build(result, "id", time.Second)
	r.SetThreshold("100")
	out := r.Terminal(terminalTranslator(t), "en")
	if !r.Incomplete || r.Threshold.Confirmed || !strings.Contains(out, "Incomplete: 1") || strings.Contains(out, "Incomplete: 0") {
		t.Error("count excluded a partially blocked scenario")
	}
}

func TestRootAndUnknownFacts(t *testing.T) {
	result := testResult()
	result.Target.Path = ""
	result.Target.ID = "go:."
	r := report.Build(result, "id", time.Second)
	out := r.Terminal(terminalTranslator(t), "en")
	if !strings.Contains(out, "go:. (go, .)") {
		t.Error("empty internal root path should display as .")
	}
}

func TestWideMatrixAndLocalizedFailures(t *testing.T) {
	r := report.Build(testResult(), "id", time.Second)
	r.Err = "cancelled"
	g := &r.Scenarios[0].Gates[0]
	g.TimedOut = true
	g.Verdict = evaluator.VerdictTimeout
	name := strings.Repeat("x", 8192)
	r.Selection.Gates = append(r.Selection.Gates, report.Definition{Name: name}, report.Definition{Name: "final"})
	for i := range 50 {
		r.Scenarios = append(r.Scenarios, report.Scenario{ID: fmt.Sprint(i)})
	}
	for locale, word := range map[string]string{"en": "time limit", "ru": "лимит времени"} {
		out := r.Terminal(terminalTranslator(t), locale)
		if !strings.Contains(out, name) || !strings.Contains(out, word) || !strings.Contains(out, "TIMEOUT") || strings.Contains(out, "cancelled\n") || len(out) > 100_000 {
			t.Errorf("%s: lost matrix values, excessive padding or untranslated errors (%d bytes)", locale, len(out))
		}
	}
}
