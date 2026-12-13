package main

import (
	"errors"

	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/report"
)

// scanExitCode maps an assessment outcome to the §14 exit code. The first
// match wins: configuration, then terminal states, then the caller's
// threshold and credibility rules. Misses alone never produce a non-zero
// exit without a requested threshold.
func scanExitCode(result engine.Result, r report.Report, threshold *float64) int {
	var diagnostic *config.Diagnostic
	if errors.As(result.Err, &diagnostic) {
		return 2
	}
	switch r.State {
	case domain.StateBaselineFailed:
		return 3
	case domain.StateCancelled:
		return 130
	case domain.StateFailed, domain.StateTimeout:
		return 4
	}
	// D9 order: an assessment without credible results is an execution
	// failure even when a threshold was requested.
	if r.Metrics.Applicable > 0 && r.Metrics.Evaluated == 0 {
		return 4
	}
	if threshold != nil {
		if !thresholdConfirmed(r, *threshold) {
			return 1
		}
		return 0
	}
	return 0
}

// thresholdConfirmed reports whether the requested minimum prevention rate
// holds: the assessment completed, at least one scenario was evaluated, no
// scenario ended without a verdict, and the prevention rate meets the
// minimum. An incomplete assessment never confirms the threshold.
func thresholdConfirmed(r report.Report, minPrevention float64) bool {
	if r.Metrics.Evaluated < 1 || r.Metrics.Incomplete() > 0 {
		return false
	}
	return r.Metrics.Prevention.IsAvailable && r.Metrics.Prevention.Value >= minPrevention
}
