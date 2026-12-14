package report

import (
	"fmt"
	"strings"

	"github.com/rivo/uniseg"
	"github.com/unstablehumans/gateproof/internal/evaluator"
)

const reset = "\x1b[0m"

// StyledVerdict colors canonical outcomes for interactive reports and scan events.
func StyledVerdict(v evaluator.Verdict) string {
	var color string
	switch v {
	case evaluator.VerdictBlocked:
		color = "\x1b[32m"
	case evaluator.VerdictDetected:
		color = "\x1b[33m"
	case evaluator.VerdictMissed:
		color = "\x1b[31m"
	case evaluator.VerdictError:
		color = "\x1b[35m"
	default:
		return v.String()
	}
	return color + v.String() + reset
}

func (t *terminal) verdict(v evaluator.Verdict) string {
	if t.width > 0 {
		return StyledVerdict(v)
	}
	return v.String()
}

func (t *terminal) bold(text string) string {
	if t.width > 0 {
		return "\x1b[1m" + text + reset
	}
	return text
}

func (t *terminal) headline(m Metrics) {
	rates := []displayRate{prevention(m), detection(m), coverage(m)}
	var longestLabel, longestValue int
	for _, r := range rates {
		longestLabel = max(longestLabel, uniseg.StringWidth(t.label(r.key)))
		longestValue = max(longestValue, uniseg.StringWidth(r.text()))
	}
	const segments = 10
	// Two leading spaces, a colon and space, brackets and a trailing space.
	lineWidth := 2 + longestLabel + 2 + longestValue
	bars := lineWidth+segments+3 <= t.width
	t.b.WriteByte('\n')
	for _, r := range rates {
		label := t.label(r.key)
		if lineWidth > t.width {
			fmt.Fprintf(&t.b, "%s:\n  %s\n", label, t.bold(r.text()))
			continue
		}
		pad := strings.Repeat(" ", longestLabel-uniseg.StringWidth(label))
		bar := ""
		if bars {
			bar = strings.Repeat(" ", segments+3)
			if r.rate.IsAvailable {
				filled := min(segments, max(0, int(r.rate.Value*segments+0.5)))
				bar = "[" + strings.Repeat("#", filled) + strings.Repeat(".", segments-filled) + "] "
			}
		}
		fmt.Fprintf(&t.b, "  %s: %s%s%s\n", label, pad, bar, t.bold(r.text()))
	}
}

// drawTable checks the complete matrix before emitting any part of it.
// Measure sanitized text, then add SGR only to typed verdict cells.
func (t *terminal) drawTable(table [][]matrixCell) bool {
	widths := make([]int, len(table[0]))
	total := 2 * (len(widths) - 1)
	for _, row := range table {
		for i, c := range row {
			w := uniseg.StringWidth(c.text)
			if w > widths[i] {
				total += w - widths[i]
				widths[i] = w
			}
		}
	}
	if total > t.width {
		return false
	}
	for _, row := range table {
		for i, c := range row {
			t.b.WriteString(t.cellText(c))
			if i < len(row)-1 {
				t.b.WriteString(strings.Repeat(" ", widths[i]-uniseg.StringWidth(c.text)+2))
			}
		}
		t.b.WriteByte('\n')
	}
	return true
}

func (t *terminal) legend() {
	if t.width <= 0 {
		fmt.Fprintln(&t.b, t.label("sparse"))
		return
	}
	var used int
	for _, word := range strings.Fields(t.label("sparse")) {
		w := uniseg.StringWidth(word)
		if used > 0 {
			if used+1+w > t.width {
				t.b.WriteByte('\n')
				used = 0
			} else {
				t.b.WriteByte(' ')
				used++
			}
		}
		t.b.WriteString(word)
		used += w
	}
	t.b.WriteByte('\n')
}
