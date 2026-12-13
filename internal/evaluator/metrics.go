package evaluator

// Rate is a ratio that may be N/A when its denominator is zero.
type Rate struct {
	// Value is the ratio; meaningful only when IsAvailable is true.
	Value float64
	// IsAvailable reports whether the rate is defined. A zero
	// denominator yields N/A.
	IsAvailable bool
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
	// Evaluated is the number of evaluated scenarios: BLOCKED + DETECTED
	// + MISSED.
	Evaluated int
	// Blocked counts scenarios blocked with confirmed evidence.
	Blocked int
	// Detected counts scenarios detected without confirmed blocking.
	Detected int
	// Missed counts scenarios missed by all relevant gates.
	Missed int
	// NotApplicable counts scenarios not applicable for the target.
	NotApplicable int
	// Invalid counts scenarios whose mutation failed validation.
	Invalid int
	// Inconclusive counts scenarios without a credible verdict.
	Inconclusive int
	// Error counts scenarios that ended with execution errors.
	Error int
	// Timeout counts scenarios that exceeded their time limit.
	Timeout int
	// Cancelled counts scenarios cancelled mid-run.
	Cancelled int
	// Applicable counts the selected applicable scenarios, including
	// those not evaluated.
	Applicable int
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

// ScenarioCoverage is Evaluated / Applicable. It is N/A when nothing
// was evaluated or no scenario is applicable, per the requirement that
// an assessment with no evaluated scenarios reports all rates as N/A.
func (m Metrics) ScenarioCoverage() Rate {
	if m.Evaluated == 0 || m.Applicable == 0 {
		return Rate{IsAvailable: false}
	}
	return Rate{Value: float64(m.Evaluated) / float64(m.Applicable), IsAvailable: true}
}

// Incomplete counts the scenarios without a conclusive effectiveness
// verdict: INVALID, INCONCLUSIVE, ERROR, TIMEOUT and CANCELLED.
func (m Metrics) Incomplete() int {
	return m.Invalid + m.Inconclusive + m.Error + m.Timeout + m.Cancelled
}
