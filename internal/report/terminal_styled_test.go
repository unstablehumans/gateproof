package report_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rivo/uniseg"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/report"
)

var sgr = regexp.MustCompile("\x1b\\[[0-9;]+m")

func TestTerminalWithWidthSnapshots(t *testing.T) {
	tr := terminalTranslator(t)
	for _, locale := range []string{"en", "ru"} {
		t.Run(locale, func(t *testing.T) {
			stored, err := report.ReadFile("testdata/saved/v2-completed.json")
			if err != nil {
				t.Fatal(err)
			}
			got := sgr.ReplaceAllString(stored.TerminalWithWidth(tr, locale, 80), "")
			if !strings.HasPrefix(got, tr.Message(locale, "report.state")+": COMPLETED") ||
				strings.Count(got, "[##########] 100% (1/1)") != 3 {
				t.Fatalf("expected the outcome and three labeled rates first:\n%s", got)
			}
			file := filepath.Join("testdata", "terminal", "styled-"+locale+".golden")
			if *update {
				if err := os.WriteFile(file, []byte(got), 0600); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(filepath.Clean(file))
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("expected %s, got:\n%s", file, got)
			}
		})
	}
}

func TestTerminalWithWidthPreservesSavedFacts(t *testing.T) {
	tr := terminalTranslator(t)
	bars := regexp.MustCompile(`\[[#.]{10}\]`)
	for _, file := range []string{"v1", "v2-preparation", "v2-baseline", "v2-completed", "v2-interrupted"} {
		t.Run(file, func(t *testing.T) {
			stored, err := report.ReadFile(filepath.Join("testdata", "saved", file+".json"))
			if err != nil {
				t.Fatal(err)
			}
			r := stored.Report
			for _, locale := range []string{"en", "ru"} {
				plain := r.Terminal(tr, locale)
				if r.TerminalWithWidth(tr, locale, 0) != plain || r.TerminalWithWidth(tr, locale, -1) != plain {
					t.Fatal("width probe failure must use plain output")
				}
				got := sgr.ReplaceAllString(r.TerminalWithWidth(tr, locale, 120), "")
				summary, _, ok := strings.Cut(got, tr.Message(locale, "report.title"))
				if !ok || !strings.Contains(summary, r.State.String()) {
					t.Fatalf("missing leading outcome in %s", locale)
				}
				if file == "v1" && (!strings.Contains(summary, tr.Message(locale, "report.legacy")) ||
					!strings.Contains(summary, "[..........] 0% (0/1)") ||
					!strings.Contains(got, "TLS-099  "+tr.Message(locale, "report.unavailable"))) {
					t.Errorf("missing recorded zero or legacy facts in %s:\n%s", locale, got)
				}
				if file == "v2-baseline" && (!strings.Contains(summary, "N/A (0/0)") ||
					!strings.Contains(summary, "[..........] 0% (0/1)") || strings.Contains(summary, "[..........] N/A")) {
					t.Errorf("failed baseline must distinguish N/A from zero:\n%s", summary)
				}
				// Keep labels and their values together while ignoring section order and padding.
				got = strings.Replace(got, tr.Message(locale, "report.complete"), "", 1)
				if !slices.Equal(reportLines(bars.ReplaceAllString(got, "")), reportLines(plain)) {
					t.Errorf("%s: lost or added report facts\n%s\nplain:\n%s", locale, got, plain)
				}
			}
		})
	}
}

func reportLines(text string) []string {
	lines := []string{}
	for line := range strings.SplitSeq(text, "\n") {
		if fields := strings.Fields(line); len(fields) > 0 {
			lines = append(lines, strings.Join(fields, " "))
		}
	}
	slices.Sort(lines)
	return lines
}

func TestTerminalWithWidthOutcome(t *testing.T) {
	tr := terminalTranslator(t)
	result := testResult()
	miss := testResult().Scenarios[0]
	miss.Scenario.ID = "TLS-001"
	miss.Scenario.Severity = domain.SeverityCritical
	miss.Verdict = evaluator.VerdictMissed
	miss.GateRuns[0].Result = miss.GateRuns[0].Baseline
	result.Scenarios = append(result.Scenarios, miss)
	r := report.Build(result, "id", time.Second)
	r.SetThreshold("50.01")
	out := sgr.ReplaceAllString(r.TerminalWithWidth(tr, "en", 80), "")
	first, _, _ := strings.Cut(out, "Settings")
	for _, fragment := range []string{
		"Complete assessment", "50.01% — Below minimum", "[#####.....] 50% (1/2)",
		"[##########] 100% (2/2)", "Unblocked high and critical scenarios: TLS-001 (MISSED)",
		"TLS-001     MISSED",
	} {
		if !strings.Contains(first, fragment) {
			t.Errorf("missing %q before settings:\n%s", fragment, first)
		}
	}

	result = testResult()
	other := result.Scenarios[0].GateRuns[0]
	other.Gate.Name = "slow"
	other.Result.MarkTimedOut()
	result.EffectiveGates = append(result.EffectiveGates, other.Gate)
	result.Scenarios[0].GateRuns = append(result.Scenarios[0].GateRuns, other)
	r = report.Build(result, "id", time.Second)
	r.SetThreshold("100")
	out = sgr.ReplaceAllString(r.TerminalWithWidth(tr, "en", 80), "")
	first, _, _ = strings.Cut(out, "Settings")
	for _, fragment := range []string{"Incomplete assessment", "100% — Incomplete gate or scenario coverage", "100% (1/1)", "TIMEOUT"} {
		if !strings.Contains(first, fragment) {
			t.Errorf("missing %q in partial summary:\n%s", fragment, first)
		}
	}
}

func TestTerminalWithWidthVerdictColors(t *testing.T) {
	tr := terminalTranslator(t)
	r := report.Build(testResult(), "id", time.Second)
	r.Selection.Gates = nil
	r.Scenarios[0].Gates = nil
	for i, v := range []evaluator.Verdict{
		evaluator.VerdictBlocked, evaluator.VerdictDetected, evaluator.VerdictMissed, evaluator.VerdictError,
	} {
		name := []string{"BLOCKED", "scan", "vet", "lint"}[i]
		r.Selection.Gates = append(r.Selection.Gates, report.Definition{Name: name})
		r.Scenarios[0].Gates = append(r.Scenarios[0].Gates, report.GateRun{Name: name, Verdict: v})
	}
	for _, width := range []int{40, 120} {
		out := r.TerminalWithWidth(tr, "en", width)
		_, matrix, _ := strings.Cut(out, "\x1b[1mScenario × Gate\x1b[0m\n")
		matrix, _, _ = strings.Cut(matrix, "\n\n")
		for _, expected := range []string{
			"\x1b[32mBLOCKED\x1b[0m",
			"\x1b[33mDETECTED\x1b[0m",
			"\x1b[31mMISSED\x1b[0m",
			"\x1b[35mERROR\x1b[0m",
		} {
			if strings.Count(matrix, expected) != 1 || strings.Count(out, expected) < 3 {
				t.Errorf("width %d: missing colored verdict or reset in matrix or counts: %q", width, expected)
			}
		}
		visible := strings.Join(strings.Fields(sgr.ReplaceAllString(matrix, "")), " ")
		want := "ID BLOCKED scan vet lint CRYPTO-001 BLOCKED DETECTED MISSED ERROR"
		if width == 40 {
			want = "[1] BLOCKED [2] scan [3] vet [4] lint CRYPTO-001 [1] BLOCKED [2] DETECTED [3] MISSED [4] ERROR"
		}
		if !strings.HasSuffix(visible, want) {
			t.Errorf("wrong gate attribution: %s", visible)
		}
		if !strings.Contains(out, "\x1b[1mScenario × Gate\x1b[0m") || !strings.Contains(out, "\x1b[1mSettings\x1b[0m") {
			t.Errorf("missing emphasized headings at width %d", width)
		}

	}
}

func TestTerminalWithWidthMatrix(t *testing.T) {
	tr := terminalTranslator(t)
	r := report.Build(testResult(), "id", time.Second)
	r.Selection.Gates = []report.Definition{{Name: "检查e\u0301-ветка"}, {Name: "gosec"}, {Name: "lint"}}
	r.Scenarios[0].Gates = []report.GateRun{
		{Name: "lint", Verdict: evaluator.VerdictBlocked},
		{Name: "gosec", Verdict: evaluator.VerdictDetected},
		{Name: "检查e\u0301-ветка", Verdict: evaluator.VerdictDetected},
	}
	r.Scenarios = append(r.Scenarios, report.Scenario{ID: "项目-002", Gates: []report.GateRun{{Name: "gosec", Verdict: evaluator.VerdictUnknown}}})
	for _, locale := range []string{"en", "ru"} {
		for _, width := range []int{40, 80, 120} {
			out := sgr.ReplaceAllString(r.TerminalWithWidth(tr, locale, width), "")
			_, matrix, ok := strings.Cut(out, tr.Message(locale, "report.matrix")+"\n")
			if !ok {
				t.Fatal("missing matrix")
			}
			matrix, _, _ = strings.Cut(matrix, "\n\n")
			for _, line := range strings.Split(matrix, "\n") {
				if uniseg.StringWidth(line) > width {
					t.Fatalf("%s exceeds %d columns: %q", locale, width, line)
				}
			}
			unavailable := tr.Message(locale, "report.unavailable")
			if width == 40 {
				if strings.Contains(out, "[##########]") || !strings.Contains(matrix, "[1] 检查e\u0301-ветка\n[2] gosec\n[3] lint") ||
					!strings.Contains(matrix, "CRYPTO-001\n    [1] DETECTED  [2] DETECTED\n    [3] BLOCKED\n项目-002") ||
					!strings.Contains(matrix, "[2] "+unavailable) {
					t.Fatalf("broken numbered matrix:\n%s", matrix)
				}
				continue
			}
			lines := strings.Split(matrix, "\n")
			if len(lines) != 3 || !strings.Contains(lines[2], tr.Message(locale, "report.missing")) ||
				!strings.Contains(lines[2], unavailable) || !strings.Contains(lines[1], "DETECTED") {
				t.Fatalf("wrong full matrix:\n%s", matrix)
			}
			for i, cell := range []string{"lint", "BLOCKED", tr.Message(locale, "report.missing")} {
				pos := strings.LastIndex(lines[i], cell)
				if pos < 0 || uniseg.StringWidth(lines[i][:pos]) != uniseg.StringWidth(lines[0])-4 {
					t.Fatalf("misaligned final column:\n%s", matrix)
				}
			}
		}
	}
}

func TestTerminalWithWidthUntrustedLabels(t *testing.T) {
	tr := terminalTranslator(t)
	r := report.Build(testResult(), "id", time.Second)
	hostile := strings.Repeat("x", 8192) + "\nforged\r\x1b[2J\x1b[31m\u202e\u2028"
	r.Selection.Inventory[0].Applicability = "unknown\nforged\x1b[2J"
	r.SetThreshold("100")
	r.Threshold.Reason = "missing\nforged\x1b[2J"
	r.Selection.Gates[0].Name = hostile
	r.Scenarios[0].Gates[0].Name = hostile
	r.Scenarios[0].ID = strings.Repeat("長", 90)
	r.Scenarios[0].Description["en"] = hostile
	r.Scenarios[0].Description["ru"] = hostile
	for i := range 50 {
		r.Scenarios = append(r.Scenarios, report.Scenario{ID: fmt.Sprint(i)})
	}
	for _, locale := range []string{"en", "ru"} {
		for _, width := range []int{15, 40, 120} {
			out := sgr.ReplaceAllString(r.TerminalWithWidth(tr, locale, width), "")
			if strings.ContainsAny(out, "\x1b\r\u202e\u2028") || strings.Contains(out, "\nforged") ||
				!strings.Contains(out, "[1] "+i18n.SingleLine(hostile)) ||
				!strings.Contains(out, r.Scenarios[0].ID+"\n") || !strings.Contains(out, "[1] BLOCKED") || len(out) > 100_000 {
				t.Errorf("unsafe labels, truncation or padding in %s at %d columns (%d bytes)", locale, width, len(out))
			}
		}
	}
}

func TestTerminalWithWidthUnknownCoverage(t *testing.T) {
	tr := terminalTranslator(t)
	r := report.Build(testResult(), "id", time.Second)
	r.Metrics.Unknown = 1
	r.Metrics.Coverage = evaluator.Rate{}
	r.Incomplete = true
	for _, locale := range []string{"en", "ru"} {
		out := sgr.ReplaceAllString(r.TerminalWithWidth(tr, locale, 22), "")
		summary, _, _ := strings.Cut(out, tr.Message(locale, "report.matrix"))
		if !strings.Contains(summary, "N/A (1/?)") || strings.Contains(summary, "[##########]") {
			t.Errorf("unknown applicability needs an unavailable rate: %s", summary)
		}
		for _, line := range strings.Split(summary, "\n") {
			if uniseg.StringWidth(line) > 22 {
				t.Errorf("summary too wide: %s", line)
			}
		}
	}
}
