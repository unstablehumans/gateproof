package main

import (
	"strings"
	"testing"
)

func TestScanParallelHelp(t *testing.T) {
	const english = "Maximum concurrent scenarios (1–32, default 1)"
	for _, tc := range []struct {
		name   string
		locale []string
		want   string
	}{
		{"default", nil, english},
		{"English", []string{"--locale", "en"}, english},
		{"Russian", []string{"--locale", "ru"}, "Максимум сценариев одновременно (1–32, по умолчанию 1)"},
	} {
		for _, form := range [][]string{{"scan", "--help"}, {"help", "scan"}} {
			t.Run(tc.name+"/"+strings.Join(form, " "), func(t *testing.T) {
				output := runCLI(t, 0, append(form, tc.locale...)...)
				_, rest, found := strings.Cut(output, "--parallel")
				if !found {
					t.Fatal("missing --parallel in scan help")
				}
				line, _, _ := strings.Cut(rest, "\n")
				if got := strings.TrimSpace(line); got != tc.want {
					t.Errorf("--parallel help = %q, want %q", got, tc.want)
				}
			})
		}
	}
}
