package backend

import (
	"context"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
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
			v.reviews[in.ID] = binding{input: digest(in.Setup), effective: digest(rev), until: v.expires}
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

type slowStream struct {
	*httptest.ResponseRecorder
	first func()
}

func (w *slowStream) Write(data []byte) (int, error) {
	if w.first != nil {
		w.first()
		w.first = nil
	}
	return w.ResponseRecorder.Write(data)
}
func TestExpiredStreamBatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(Options{ReportRetention: time.Second})
		defer s.Close()
		j := &run{id: "a", changed: make(chan struct{})}
		j.transition(domain.StateRunning)
		v := &session{ctx: t.Context(), expires: time.Now().Add(time.Minute), runs: map[string]*run{"a": j}}
		w := &slowStream{httptest.NewRecorder(), func() {
			s.mu.Lock()
			s.finish(j, domain.StateFailed)
			s.mu.Unlock()
			time.Sleep(time.Second)
		}}
		s.events(w, httptest.NewRequest("GET", "/?after=0", nil), v, j)
		if strings.Contains(w.Body.String(), "id: 2") {
			t.Error("expired events delivered after a blocked write")
		}
	})
}
