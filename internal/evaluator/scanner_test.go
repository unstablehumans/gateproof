package evaluator_test

import (
	"testing"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/gates"
)

func TestScannerReferences(t *testing.T) {
	c, err := catalog.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	s, err := c.ByID("CRYPTO-002")
	if err != nil {
		t.Fatal(err)
	}
	gate := gates.Gate{Name: "text", Success: gates.Criteria{ExitCodes: []int{0}}, Blocking: gates.Criteria{ExitCodes: []int{1}}}
	for _, message := range []string{
		"cannot load rule G502: configuration error (config)",
		`"G502: Blocklisted import crypto/des" (gosec)`,
		"no G502: Blocklisted import crypto/des",
		"G502: Blocklisted import crypto/des (config)",
		"G502: configuration error", "G502:", "G502: Blocklisted import crypto/desx",
		"gosec: gosec: G502: Blocklisted import crypto/des",
	} {
		findings, err := (gates.TextAdapter{}).Parse(gate, "internal/gateproof/crypto002/defect.go:4:1: "+message, "")
		if err != nil || len(findings) != 1 {
			t.Fatal(findings, err)
		}
		for _, exit := range []int{0, 1} {
			run := evaluator.GateRun{Gate: gate, Result: gates.Result{Gate: gate.Name, ExitCode: exit, Findings: findings}}
			run.Evaluate(s.Evidence)
			if len(run.Matches) != 0 || run.Verdict != evaluator.VerdictMissed {
				t.Errorf("%q exit %d: %v %v", message, exit, run.Verdict, run.Matches)
			}
		}
	}
}

func TestScannerDiagnostics(t *testing.T) {
	c, err := catalog.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ id, tool, code, description string }{
		{"CRYPTO-001", "gosec", "G401", "Use of weak cryptographic primitive"},
		{"CRYPTO-001", "gosec", "G401", "weak cryptographic primitive"},
		{"CRYPTO-001", "gosec", "G501", "Blocklisted import crypto/md5"},
		{"CRYPTO-002", "gosec", "G502", "Blocklisted import crypto/des"},
		{"CRYPTO-003", "gosec", "G404", "Use of weak random number generator"},
		{"TLS-001", "gosec", "G402", "TLS InsecureSkipVerify set"},
		{"TLS-002", "gosec", "G402", "TLS MinVersion too low"},
		{"SECRET-002", "gosec", "G101", "Potential hardcoded credentials"},
		{"INJ-001", "gosec", "G201", "SQL string formatting"},
		{"INJ-002", "gosec", "G204", "Subprocess launched"},
		{"INJ-003", "gosec", "G304", "Potential file inclusion"},
		{"QLT-003", "staticcheck", "SA9003", "empty branch"},
	} {
		t.Run(tc.id+"/"+tc.code, func(t *testing.T) {
			s, err := c.ByID(tc.id)
			if err != nil {
				t.Fatal(err)
			}
			s.Evidence = catalog.EvidenceSpec{PerGate: map[string]catalog.EvidenceSpec{"lint": s.Evidence}}
			spec := s.AnchoredEvidence("nested")
			file := spec.PerGate["lint"].Files[0]
			diagnostic := tc.code + ": " + tc.description
			label := tc.code + ":"
			if tc.code == "G402" {
				label = diagnostic
			}
			for _, test := range []struct {
				file, rule, message string
				want                bool
			}{
				{file, "", diagnostic, true},
				{file, tc.tool, tc.tool + ": " + diagnostic + ": synthetic-marker", true},
				{file, tc.code, diagnostic + " more details", true},
				{file, tc.tool, "ignored " + diagnostic, false},
				{file, tc.tool, diagnostic + "x", false},
				{"other.go", tc.tool, diagnostic, false},
			} {
				f := gates.Finding{File: test.file, Rule: test.rule, Message: test.message}
				result := gates.Result{Gate: "lint", Findings: []gates.Finding{f}}
				raw := evaluator.Evidence(spec, gates.Result{}, result)
				if (len(raw) == 1) != test.want || test.want && raw[0] != f {
					t.Errorf("%v: raw %v", f, raw)
				}
				if len(evaluator.Evidence(spec, result, result)) != 0 {
					t.Fatal("baseline counted")
				}
				run := evaluator.GateRun{Result: result}
				run.Evaluate(spec)
				if test.want && (len(run.Matches) != 1 || run.Matches[0].Rule != label || run.Matches[0].Message != "" || result.Findings[0] != f) {
					t.Errorf("public identity %v", run.Matches)
				}
			}
		})
	}
}
