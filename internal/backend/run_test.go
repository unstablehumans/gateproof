package backend

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
)

func TestSpentDeadline(t *testing.T) {
	for _, delay := range []string{"capture", "queue"} {
		t.Run(delay, func(t *testing.T) {
			s := New(Options{Workers: 1, Pending: 1, Run: func(context.Context, Job, func(Update)) (*Result, error) {
				t.Error("started expired work")
				return nil, nil
			}})
			defer s.Close()
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			v := &session{ctx: ctx, cancel: cancel, expires: time.Now().Add(time.Minute), reviews: map[string]binding{}, runs: map[string]*run{}}
			in := launch{ID: "first", Catalog: "catalog"}
			rev := object{"scenario_ids": []string{"x"}, "catalog_version": "catalog"}
			v.reviews[in.ID] = binding{digest(in.Setup), digest(rev)}
			start := time.Now().Add(-time.Second)
			deadline := start.Add(time.Millisecond)
			if delay == "queue" {
				s.active = 1
				deadline = time.Now().Add(20 * time.Millisecond)
			}
			code, _, err := s.admit(v, in, Job{ID: in.ID, Started: start, Deadline: deadline}, rev)
			if err != nil || code != 202 {
				t.Fatal(code, err)
			}
			for {
				s.mu.Lock()
				run := v.runs[in.ID]
				state, changed := run.state, run.changed
				s.mu.Unlock()
				if state == domain.StateTimeout {
					break
				}
				select {
				case <-changed:
				case <-time.After(time.Second):
					t.Fatal("did not time out")
				}
			}
		})
	}
}

// TestActiveScenariosInSelectionOrder asserts that the status reports the
// set of scenarios currently in flight in selection order, tracks
// completions, and clears the set on a terminal state.
func TestActiveScenariosInSelectionOrder(t *testing.T) {
	j := &run{id: "deca0001", total: 3, selection: []string{"S-1", "S-2", "S-3"}, changed: make(chan struct{})}

	// Scenario starts arrive out of selection order.
	j.progress(Update{Scenario: "S-2"})
	j.progress(Update{Scenario: "S-1"})
	j.progress(Update{Scenario: "S-3"})
	j.progress(Update{Scenario: "S-2", Verdict: "MISSED"})

	data := j.snapshot()
	active, ok := data["active_scenarios"].([]string)
	if !ok || !slices.Equal(active, []string{"S-1", "S-3"}) {
		t.Errorf("active scenarios = %v, want [S-1 S-3] in selection order", data["active_scenarios"])
	}
	if data["completed"] != 1 {
		t.Errorf("completed = %v, want 1", data["completed"])
	}

	j.transition(domain.StateCancelled)
	if _, present := j.snapshot()["active_scenarios"]; present {
		t.Error("a terminal snapshot must not report active scenarios")
	}
}
