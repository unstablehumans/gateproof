package evaluator

// Rate is a ratio that may be N/A when its denominator is zero.
type Rate struct {
	// Value is the ratio; meaningful only when IsAvailable is true.
	Value float64 `json:"value"`
	// IsAvailable reports whether the rate is defined. A zero
	// denominator yields N/A.
	IsAvailable bool `json:"available"`
}

func newRate(numerator, denominator int) Rate {
	if denominator == 0 {
		return Rate{IsAvailable: false}
	}
	return Rate{Value: float64(numerator) / float64(denominator), IsAvailable: true}
}

// Metrics summarizes the outcomes of a scenario set. Incomplete
// outcomes — INCONCLUSIVE, ERROR, TIMEOUT, CANCELLED and INVALID — are
// counted distinctly and never silently dropped, and they never increase
// an effectiveness metric.
type Metrics struct {
	// Partial counts positive verdicts with missing or failed gates.
	Partial   int `json:"partial,omitempty"`
	Selected  int `json:"selected"`
	Unknown   int `json:"unknown_applicability"`
	Unstarted int `json:"unstarted"`
	// Evaluated is the number of evaluated scenarios: BLOCKED + DETECTED
	// + MISSED.
	Evaluated int `json:"evaluated"`
	// Blocked counts scenarios blocked with confirmed evidence.
	Blocked int `json:"blocked"`
	// Detected counts scenarios detected without confirmed blocking.
	Detected int `json:"detected"`
	// Missed counts scenarios missed by all relevant gates.
	Missed int `json:"missed"`
	// NotApplicable counts scenarios not applicable for the target.
	NotApplicable int `json:"not_applicable"`
	// Invalid counts scenarios whose mutation failed validation.
	Invalid int `json:"invalid"`
	// Inconclusive counts scenarios without a credible verdict.
	Inconclusive int `json:"inconclusive"`
	// Error counts scenarios that ended with execution errors.
	Error int `json:"error"`
	// Timeout counts scenarios that exceeded their time limit.
	Timeout int `json:"timeout"`
	// Cancelled counts scenarios cancelled mid-run.
	Cancelled int `json:"cancelled"`
	// Applicable counts the selected applicable scenarios, including
	// those not evaluated.
	Applicable int `json:"applicable"`
}

// ComputeMetrics counts the verdicts of the scenario set. applicable is
// the number of selected applicable scenarios, including unevaluated
// ones.
func ComputeMetrics(verdicts []Verdict, applicable int) Metrics {
	metrics := Metrics{Applicable: applicable}
	for _, verdict := range verdicts {
		switch verdict {
		case VerdictBlocked:
			metrics.Blocked++
		case VerdictDetected:
			metrics.Detected++
		case VerdictMissed:
			metrics.Missed++
		case VerdictNotApplicable:
			metrics.NotApplicable++
		case VerdictInvalid:
			metrics.Invalid++
		case VerdictInconclusive:
			metrics.Inconclusive++
		case VerdictError:
			metrics.Error++
		case VerdictTimeout:
			metrics.Timeout++
		case VerdictCancelled:
			metrics.Cancelled++
		case VerdictUnknown:
			// Not a terminal verdict; not counted.
		}
	}
	metrics.Evaluated = metrics.Blocked + metrics.Detected + metrics.Missed
	return metrics
}

// DetectionRate is (Blocked + Detected) / Evaluated.
func (m Metrics) DetectionRate() Rate {
	return newRate(m.Blocked+m.Detected, m.Evaluated)
}

// PreventionRate is Blocked / Evaluated.
func (m Metrics) PreventionRate() Rate {
	return newRate(m.Blocked, m.Evaluated)
}

// MissRate is Missed / Evaluated.
func (m Metrics) MissRate() Rate {
	return newRate(m.Missed, m.Evaluated)
}

// EscapeRate is (Detected + Missed) / Evaluated.
func (m Metrics) EscapeRate() Rate {
	return newRate(m.Detected+m.Missed, m.Evaluated)
}

// ScenarioCoverage is Evaluated / Applicable per MVP §12: with
// applicable scenarios and none evaluated it is 0%; it is N/A only when
// no scenario is applicable.
func (m Metrics) ScenarioCoverage() Rate {
	if m.Unknown > 0 {
		return Rate{}
	}
	return newRate(m.Evaluated, m.Applicable)
}

// Incomplete counts incomplete rows, including partial positive verdicts.
func (m Metrics) Incomplete() int {
	return m.Partial + m.Invalid + m.Inconclusive + m.Error + m.Timeout + m.Cancelled
}
