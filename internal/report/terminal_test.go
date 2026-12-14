package report_test

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/report"
)

var update = flag.Bool("update", false, "rewrite golden files")

func terminalTranslator(t *testing.T) *i18n.Translator {
	t.Helper()
	translator, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatalf("load locales: %v", err)
	}
	return translator
}

func TestTerminalRendersInBothLocales(t *testing.T) {
	translator := terminalTranslator(t)
	r := report.Build(testResult(), "assessment-1", time.Minute)
	r.Environment.OS, r.Environment.Arch = "linux", "amd64"

	for _, tc := range []struct {
		locale string
		golden string
	}{
		{locale: "en", golden: "testdata/terminal/en.golden"},
		{locale: "ru", golden: "testdata/terminal/ru.golden"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			out := r.Terminal(translator, tc.locale)
			if *update {
				if err := os.MkdirAll(filepath.Dir(tc.golden), 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(tc.golden, []byte(out), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(tc.golden)
			if err != nil {
				t.Fatalf("read golden: %v", err)
			}
			if string(want) != out {
				t.Errorf("rendering drifted from the golden file\nwant:\n%s\ngot:\n%s", want, out)
			}
		})
	}
}

func TestTerminalKeepsVerdictsAndIdentifiersStable(t *testing.T) {
	translator := terminalTranslator(t)
	out := report.Build(testResult(), "assessment-1", time.Minute).Terminal(translator, "ru")

	for _, fragment := range []string{"BLOCKED", "CRYPTO-001"} {
		if !strings.Contains(out, fragment) {
			t.Errorf("rendering does not keep %q locale-independent", fragment)
		}
	}
	for _, label := range []string{"Сценарии", "Метрики"} {
		if !strings.Contains(out, label) {
			t.Errorf("Russian rendering misses the label %q", label)
		}
	}
}

func TestTerminalSurfacesUnblockedHighAndCritical(t *testing.T) {
	translator := terminalTranslator(t)
	result := testResult()
	escaped := testResult().Scenarios[0]
	escaped.Scenario.ID = "TLS-001"
	escaped.Scenario.Severity = domain.SeverityCritical
	escaped.Verdict = evaluator.VerdictMissed
	result.Scenarios = append(result.Scenarios, escaped)
	detected := testResult().Scenarios[0]
	detected.Scenario.ID = "CRYPTO-001"
	detected.Scenario.Severity = domain.SeverityHigh
	detected.Verdict = evaluator.VerdictDetected
	result.Scenarios = append(result.Scenarios, detected)

	out := report.Build(result, "id", time.Second).Terminal(translator, "en")
	if !strings.Contains(out, "Unblocked high and critical scenarios") {
		t.Error("rendering does not surface the unblocked high and critical block")
	}
	if !strings.Contains(out, "TLS-001 (MISSED)") || !strings.Contains(out, "CRYPTO-001 (DETECTED)") {
		t.Error("rendering does not name the escaped scenarios with their verdicts")
	}
	// The remediation guidance travels with the escape: it is the designed
	// answer to an honest miss.
	if !strings.Contains(out, "use argon2id") {
		t.Error("rendering does not carry the recommendation for the escaped scenario")
	}
}

func TestTerminalExcludesGateArguments(t *testing.T) {
	translator := terminalTranslator(t)
	out := report.Build(testResult(), "id", time.Second).Terminal(translator, "en")
	if strings.Contains(out, "gp-synthetic-secret-value") {
		t.Fatal("terminal rendering contains a gate argument value")
	}
}

func TestTerminalShowsRatesWithCountsAndNA(t *testing.T) {
	translator := terminalTranslator(t)
	out := report.Build(testResult(), "id", time.Second).Terminal(translator, "en")

	if !strings.Contains(out, "Detection Rate: 100% (1/1)") {
		t.Errorf("detection rate line misses its absolute counts:\n%s", out)
	}
	if !strings.Contains(out, "Incomplete: 0") {
		t.Error("rendering does not show the incompleteness count")
	}

	empty := testResult()
	for i := range empty.Scenarios {
		empty.Scenarios[i].Verdict = evaluator.VerdictNotApplicable
	}
	out = report.Build(empty, "id", time.Second).Terminal(translator, "en")
	if !strings.Contains(out, "Detection Rate: N/A") {
		t.Errorf("zero-denominator rate must render as N/A:\n%s", out)
	}
}
