package evaluator

import (
	"slices"
	"strings"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/gates"
)

// Evidence extracts the findings from one gate result that prove the
// scenario's injected defect: findings matching the evidence
// specification, ignoring findings identical to the gate's baseline
// result. Results that did not complete — timeouts and infrastructure
// errors — yield no evidence, because their output is not reliable. Exit
// codes alone are never evidence.
func Evidence(spec catalog.EvidenceSpec, baseline gates.Result, result gates.Result) []gates.Finding {
	return matchingFindings(spec, baseline, result, false)
}

// matchingFindings projects public identities only after comparing original baseline keys.
func matchingFindings(spec catalog.EvidenceSpec, baseline, result gates.Result, public bool) []gates.Finding {
	if !result.Completed() {
		return nil
	}

	effective := spec
	if override, ok := spec.PerGate[result.Gate]; ok {
		effective = override
	}

	baselineKeys := make(map[findingKey]struct{}, len(baseline.Findings))
	for _, finding := range baseline.Findings {
		baselineKeys[key(finding)] = struct{}{}
	}

	evidence := []gates.Finding{}
	for _, finding := range result.Findings {
		if _, isBaseline := baselineKeys[key(finding)]; isBaseline {
			continue
		}
		if label, ok := matchIdentity(finding, effective); ok {
			if public {
				finding.Rule = label
				finding.Message = ""
			}
			evidence = append(evidence, finding)
		}
	}
	return evidence
}

// matchIdentity requires the declared location and any one declared identity.
func matchIdentity(f gates.Finding, spec catalog.EvidenceSpec) (string, bool) {
	if len(spec.Files) > 0 && !slices.Contains(spec.Files, f.File) {
		return "", false
	}
	if slices.Contains(spec.Rules, f.Rule) {
		return f.Rule, true
	}
	for _, message := range spec.Messages {
		if strings.Contains(f.Message, message) {
			return message, true
		}
	}
	for _, d := range spec.Diagnostics {
		if matchesDiagnostic(f, d) {
			if d.Label != "" {
				return d.Label, true
			}
			return d.Code + ":", true
		}
	}
	locationOnly := len(spec.Files) > 0 && len(spec.Rules)+len(spec.Messages)+len(spec.Diagnostics) == 0
	return "", locationOnly
}

func matchesDiagnostic(f gates.Finding, d catalog.Diagnostic) bool {
	message := strings.TrimPrefix(strings.TrimSpace(f.Message), d.Tool+": ")
	if f.Rule != "" && f.Rule != d.Code && f.Rule != d.Tool {
		// With the linter name hidden, a trailing explanation can occupy
		// the rule field. Require the exact pair, including the full message.
		return f.Rule == d.ParentheticalDetail && message == d.Prefix()
	}
	rest, ok := strings.CutPrefix(message, d.Prefix())
	if !ok || rest == "" {
		return ok
	}
	// Allow scanner details, but never accept the start of a different identifier.
	return strings.ContainsAny(rest[:1], " \t:.,;(")
}

// findingKey identifies a finding by its content fields for baseline
// subtraction.
type findingKey struct {
	file    string
	line    int
	rule    string
	message string
}

func key(finding gates.Finding) findingKey {
	return findingKey{
		file:    finding.File,
		line:    finding.Line,
		rule:    finding.Rule,
		message: finding.Message,
	}
}
