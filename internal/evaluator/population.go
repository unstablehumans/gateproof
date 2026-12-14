package evaluator

import (
	"maps"
	"slices"
	"strings"

	"github.com/unstablehumans/gateproof/internal/domain"
)

// Entry represents one selected scenario. VerdictUnknown means it never started.
type Entry struct {
	Partial       bool
	ID            string
	Category      domain.Category
	Severity      domain.Severity
	Applicability string
	Verdict       Verdict
}

type CategorySummary struct {
	Category domain.Category `json:"category"`
	Metrics  Summary         `json:"metrics"`
}

type Escapes struct {
	IDs       []string `json:"scenario_ids"`
	Evaluated int      `json:"evaluated"`
	Rate      Rate     `json:"escape_rate"`
}

type Summary struct {
	Metrics
	Detection  Rate `json:"detection_rate"`
	Prevention Rate `json:"prevention_rate"`
	Miss       Rate `json:"miss_rate"`
	Escape     Rate `json:"escape_rate"`
	Coverage   Rate `json:"coverage_rate"`
}

func Summarize(entries []Entry) (Summary, []CategorySummary, Escapes) {
	groups := map[domain.Category][]Entry{}
	severe := Escapes{IDs: []string{}}
	for _, entry := range entries {
		groups[entry.Category] = append(groups[entry.Category], entry)
		if entry.Severity != domain.SeverityHigh && entry.Severity != domain.SeverityCritical {
			continue
		}
		switch entry.Verdict {
		case VerdictDetected, VerdictMissed:
			severe.IDs = append(severe.IDs, entry.ID)
			severe.Evaluated++
		case VerdictBlocked:
			severe.Evaluated++
		}
	}
	severe.Rate = newRate(len(severe.IDs), severe.Evaluated)
	categories := make([]CategorySummary, 0, len(groups))
	for _, key := range slices.SortedFunc(maps.Keys(groups), func(a, b domain.Category) int { return strings.Compare(a.String(), b.String()) }) {
		categories = append(categories, CategorySummary{key, summarize(groups[key])})
	}
	return summarize(entries), categories, severe
}

func summarize(entries []Entry) Summary {
	var applicable, unknown, partial int
	var verdicts []Verdict
	for _, entry := range entries {
		if entry.Partial {
			partial++
		}
		switch entry.Applicability {
		case "yes":
			applicable++
		case "unknown":
			unknown++
		}
		if entry.Verdict != VerdictUnknown {
			verdicts = append(verdicts, entry.Verdict)
		}
	}
	m := ComputeMetrics(verdicts, applicable)
	m.Selected = len(entries)
	m.Partial = partial
	m.Unknown = unknown
	m.Unstarted = len(entries) - len(verdicts)
	return Summary{m, m.DetectionRate(), m.PreventionRate(), m.MissRate(), m.EscapeRate(), m.ScenarioCoverage()}
}

func Incomplete(verdict Verdict, runs []GateRun, expected int) bool {
	switch verdict {
	case VerdictNotApplicable:
		return false
	case VerdictBlocked, VerdictDetected, VerdictMissed:
		return len(runs) != expected || slices.ContainsFunc(runs, func(r GateRun) bool { return !r.Result.Completed() })
	default:
		return true
	}
}
