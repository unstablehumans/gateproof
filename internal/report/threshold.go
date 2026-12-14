package report

import (
	"encoding/json"
	"math/big"
	"regexp"

	"github.com/unstablehumans/gateproof/internal/domain"
)

var percentage = regexp.MustCompile(`^(0|[1-9][0-9]{0,2})(\.[0-9]+)?$`)

func ValidMinimum(text string) bool {
	if len(text) > 128 || !percentage.MatchString(text) {
		return false
	}
	n, ok := new(big.Rat).SetString(text)
	return ok && n.Cmp(big.NewRat(100, 1)) <= 0
}

// SetThreshold compares a validated decimal percentage to the exact count ratio.
func (r *Report) SetThreshold(minimum string) {
	t := &Threshold{Minimum: json.Number(minimum)}
	r.Threshold = t
	switch {
	case r.State != domain.StateCompleted:
		t.Reason = "state"
	case r.Metrics.Evaluated == 0:
		t.Reason = "no_results"
	case r.Incomplete:
		t.Reason = "incomplete"
	default:
		rate := big.NewRat(int64(r.Metrics.Blocked)*100, int64(r.Metrics.Evaluated))
		requested, ok := new(big.Rat).SetString(minimum)
		if ok && rate.Cmp(requested) >= 0 {
			t.Confirmed = true
			t.Reason = "confirmed"
		} else {
			t.Reason = "below"
		}
	}
}
