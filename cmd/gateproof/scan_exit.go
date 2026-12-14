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
func scanExitCode(result engine.Result, r report.Report) int {
	var target *engine.TargetError
	var diagnostic *config.Diagnostic
	if errors.As(result.Err, &diagnostic) || errors.As(result.Err, &target) {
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
	if (r.Metrics.Applicable > 0 || r.Metrics.Unknown > 0) && r.Metrics.Evaluated == 0 {
		return 4
	}
	if r.Threshold != nil && !r.Threshold.Confirmed {
		return 1
	}
	return 0
}
