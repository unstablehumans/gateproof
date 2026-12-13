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
		if matches(finding, effective) {
			evidence = append(evidence, finding)
		}
	}
	return evidence
}

// matches reports whether the finding satisfies the evidence
// specification. When both location and identity predicates are
// declared, the finding must match the location AND the defect
// identity: the dimensions combine conjunctively, while entries within
// the identity dimension (rules, messages) are alternatives. A finding
// matching only one dimension of a two-dimension specification is not
// evidence: a formatting warning in the mutated file never proves the
// defect, and the expected rule in an unrelated file never proves it
// either.
func matches(finding gates.Finding, spec catalog.EvidenceSpec) bool {
	hasLocation := len(spec.Files) > 0
	hasIdentity := len(spec.Rules) > 0 || len(spec.Messages) > 0

	if hasLocation && !slices.Contains(spec.Files, finding.File) {
		return false
	}
	if hasIdentity && !identityMatches(finding, spec) {
		return false
	}
	return hasLocation || hasIdentity
}

// identityMatches reports whether the finding carries the defect
// identity: any declared rule or any declared message.
func identityMatches(finding gates.Finding, spec catalog.EvidenceSpec) bool {
	if slices.Contains(spec.Rules, finding.Rule) {
		return true
	}
	for _, message := range spec.Messages {
		if strings.Contains(finding.Message, message) {
			return true
		}
	}
	return false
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
