package backend

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/report"
)

func TestActivityRecovery(t *testing.T) {
	j := &run{id: "run", gates: []string{"test"}, changed: make(chan struct{}), selection: []string{"A", "B", "C"}}
	j.transition(domain.StateBaseline)
	j.progress(Update{GateStarted: "test"})
	if j.snapshot()["current_gate"] != "test" {
		t.Fatal(j.snapshot())
	}
	j.progress(Update{GateEnded: "test"})
	if j.snapshot()["current_gate"] != nil {
		t.Fatal("stale baseline")
	}
	j.transition(domain.StateRunning)
	for _, id := range []string{"C", "B", "A"} {
		j.progress(Update{Scenario: id})
		if id != "C" {
			j.progress(Update{Scenario: id, GateStarted: "test"})
		}
	}
	before := j.snapshot()
	j.progress(Update{Scenario: "B", GateEnded: "test"})
	for range 130 {
		j.progress(Update{Warning: "/secret\nsynthetic-private"})
	}
	after := j.snapshot()
	pairs := after["active_gates"].([]object)
	if len(before["active_gates"].([]object)) != 2 || len(pairs) != 1 || pairs[0]["scenario_id"] != "A" || len(j.logs) != 100 || !j.truncated {
		t.Fatal(pairs)
	}
	j.transition(domain.StateTimeout)
	if len(j.snapshot()["active_gates"].([]object)) != 0 {
		t.Fatal("stale work")
	}
	s := New(Options{})
	defer s.Close()
	j.expires = time.Now().Add(time.Hour)
	v := &session{ctx: t.Context(), expires: j.expires, runs: map[string]*run{j.id: j}}
	for _, q := range []string{"after=0", "after=40", "after=40&activity=1"} {
		w := httptest.NewRecorder()
		s.events(w, httptest.NewRequest("GET", "/?"+q, nil), v, j)
		body := w.Body.String()
		if q != "after=0" {
			for _, l := range j.logs {
				record := l
				if q == "after=40" {
					record = legacyLog(l)
				}
				data, err := json.Marshal(record)
				if err != nil || !strings.Contains(body, `"payload":`+string(data)) {
					t.Fatalf("missing replay %s: %v", data, err)
				}
			}
		}
		if strings.Contains(body, "secret") || strings.Contains(body, "recorded_at") != strings.Contains(q, "activity") || strings.Contains(body, "reset") != (q == "after=0") {
			t.Fatal(q, body)
		}
	}
}
func TestActivityFacts(t *testing.T) {
	j := &run{changed: make(chan struct{}), selection: []string{"A"}}
	j.transition(domain.StateRunning)
	j.progress(Update{Scenario: "A"})
	j.progress(Update{Scenario: "A", MutationApplied: true})
	j.progress(Update{Scenario: "A", GateStarted: "test"})
	j.progress(Update{Scenario: "A", GateEnded: "test"})
	j.progress(Update{Scenario: "A", Gate: &report.GateRun{Name: "test", ExitCode: 1, Duration: 2 * time.Second, Executable: "/secret"}})
	l := j.logs[len(j.logs)-1]
	if l["duration_ms"] != int64(2000) || l["exit_code"] != 1 || l["verdict"] != nil {
		t.Fatal(l)
	}
	j.progress(Update{Scenario: "A", Gate: &report.GateRun{Name: "test", Err: "secret"}, LaunchFailed: true})
	l = j.logs[len(j.logs)-1]
	if l["failure"] != "launch" || l["exit_code"] != nil || l["duration_ms"] != nil {
		t.Fatal(l)
	}
	j.progress(Update{Scenario: "A", GateStarted: "/secret\n"})
	j.progress(Update{Scenario: "A", Verdict: "MISSED"})

	b, _ := json.Marshal(j.logs)
	if strings.Contains(string(b), "secret") {
		t.Fatal(string(b))
	}
}

func TestActivityRunnerExit(t *testing.T) {
	for _, lost := range []bool{false, true} {
		ctx, stop := context.WithCancel(t.Context())
		j := &run{id: "assessment", gates: []string{"test"}, ctx: ctx, stop: stop, changed: make(chan struct{})}
		s := New(Options{Run: func(_ context.Context, _ Job, send func(Update)) (*Result, error) {
			send(Update{State: domain.StateBaseline})
			send(Update{GateStarted: "test"})
			if lost {
				return nil, errors.New("synthetic-private")
			}
			send(Update{GateEnded: "test"})
			send(Update{Gate: &report.GateRun{Name: "test", ExitCode: 1}})
			return &Result{AssessmentID: j.id, State: domain.StateBaselineFailed}, nil
		}})
		s.active++
		s.execute(j, Job{})
		s.Close()
		outcome, availability := "failed", "report_available"
		if lost {
			outcome, availability = "interrupted", "report_unavailable"
		}
		last := j.logs[len(j.logs)-5:]
		if last[0]["outcome"] != outcome || last[1]["code"] != "cleanup_started" || last[2]["code"] != "cleanup_finished" || last[3]["code"] != availability || last[4]["code"] != "state" || j.snapshot()["current_gate"] != nil {
			t.Fatal(last)
		}
	}
}
