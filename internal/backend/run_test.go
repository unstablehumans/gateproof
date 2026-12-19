package backend

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/execution/lease"
	disk "github.com/unstablehumans/gateproof/internal/storage"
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
			code, _, err := s.admit(v, in, &Job{ID: in.ID, Started: start, Deadline: deadline}, rev)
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

func TestQueuedOwnershipClearsBeforeTerminal(t *testing.T) {
	s := New(Options{Workers: 0, Pending: 1, Root: t.TempDir(), Run: func(context.Context, Job, func(Update)) (*Result, error) {
		t.Error("ran a cancelled queued assessment")
		return nil, nil
	}})
	defer s.Close()
	v := &session{ctx: t.Context(), expires: time.Now().Add(time.Minute), reviews: map[string]binding{}, runs: map[string]*run{}}
	in := launch{ID: "queued", Catalog: "catalog"}
	rev := object{"scenario_ids": []string{"x"}, "catalog_version": "catalog"}
	v.reviews[in.ID] = binding{input: digest(in.Setup), effective: digest(rev), until: v.expires}
	storage, err := newLaunchStorage(s.o.Root)
	if err != nil {
		t.Fatal(err)
	}
	job := Job{ID: in.ID, Deadline: time.Now().Add(time.Minute), storage: storage}
	if code, _, failure := s.admit(v, in, &job, rev); code != 202 || failure != nil || job.storage != nil {
		t.Fatal(code, failure, job.storage)
	}
	s.mu.Lock()
	j := v.runs[in.ID]
	s.cancel(j)
	s.mu.Unlock()
	for {
		s.mu.Lock()
		state, changed := j.state, j.changed
		s.mu.Unlock()
		if state.IsTerminal() {
			if state != domain.StateCancelled {
				t.Fatal(state)
			}
			break
		}
		select {
		case <-changed:
		case <-time.After(time.Second):
			t.Fatal("cancellation did not finish")
		}
	}
	if _, err := os.Stat(storage.dir); !os.IsNotExist(err) {
		t.Fatalf("queued storage survived terminal publication: %v", err)
	}
}

type closingView struct {
	domain.View
	started chan struct{}
	release chan struct{}
}

func (v closingView) Close() error {
	close(v.started)
	<-v.release
	return errors.New("synthetic removal failure")
}

func TestCleanupFailureBeforeTerminalReport(t *testing.T) {
	for _, interrupted := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			view := closingView{started: make(chan struct{}), release: make(chan struct{})}
			s := New(Options{Workers: 1, Root: t.TempDir(), Run: func(_ context.Context, job Job, _ func(Update)) (*Result, error) {
				if interrupted {
					stop()
				}
				return &Result{AssessmentID: job.ID, State: domain.StateCompleted}, nil
			}})
			defer s.Close()
			v := &session{ctx: ctx, expires: time.Now().Add(time.Minute), reviews: map[string]binding{}, runs: map[string]*run{}}
			in := launch{ID: "finishing", Catalog: "catalog"}
			rev := object{"scenario_ids": []string{"x"}, "catalog_version": "catalog"}
			v.reviews[in.ID] = binding{input: digest(in.Setup), effective: digest(rev), until: v.expires}
			storage, err := newLaunchStorage(s.o.Root)
			if err != nil {
				t.Fatal(err)
			}
			storage.snapshot = domain.Snapshot{View: view}
			job := Job{ID: in.ID, Deadline: time.Now().Add(time.Minute), storage: storage}
			if code, _, failure := s.admit(v, in, &job, rev); code != 202 || failure != nil {
				t.Fatal(code, failure)
			}
			<-view.started
			s.mu.Lock()
			j := v.runs[in.ID]
			pending := j.logs[len(j.logs)-1]["code"] == "cleanup_started" && !j.state.IsTerminal() && j.doc == nil && j.expires.IsZero()
			s.mu.Unlock()
			close(view.release)
			synctest.Wait()
			if !pending {
				t.Error("terminal report was visible during cleanup")
			}
			want, wantCause := domain.StateFailed, "cleanup"
			if interrupted {
				want, wantCause = domain.StateCancelled, "cancelled"
			}
			last := j.logs[len(j.logs)-3:]
			if last[0]["code"] != "cleanup_finished" || last[0]["successful"] != false || last[1]["code"] != "report_available" || last[2]["code"] != "state" {
				t.Fatal(last)
			}
			var r Result
			if err := json.Unmarshal(j.doc, &r); err != nil || j.state != want || r.State != want || r.Err != wantCause || !r.CleanupFailed || !r.Incomplete {
				t.Fatalf("cleanup report: public %s, report %s, cause %q, cleanup %v, incomplete %v, decode %v", j.state, r.State, r.Err, r.CleanupFailed, r.Incomplete, err)
			}
			if _, err := os.Stat(storage.dir); !os.IsNotExist(err) {
				t.Fatalf("owned parent survived cleanup: %v", err)
			}
		})
	}
}

func TestCleanupWaitsForInheritedLease(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		storage, err := newLaunchStorage(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		lease, err := lease.Own(storage.dir)
		if err != nil {
			t.Fatal(err)
		}
		b, err := disk.New(storage.dir, 1, disk.Margin+(64<<10))
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		resource := make(chan error, 1)
		go func() { used, cleanup := storage.finish(b); resource <- used; done <- cleanup }()
		synctest.Wait()
		select {
		case err := <-done:
			_ = lease.Close()
			t.Fatalf("cleanup returned with a live lease: %v", err)
		default:
		}
		// Simulate a guard writing after runner failure, before releasing its lease.
		if err = os.WriteFile(filepath.Join(storage.dir, "residual"), []byte(strings.Repeat("x", 128<<10)), 0600); err != nil {
			t.Fatal(err)
		}
		if err := lease.Close(); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if err := <-resource; !errors.Is(err, disk.ErrLimit) {
			t.Fatal("missed late writes", err)
		}
		if _, err := os.Stat(storage.dir); !os.IsNotExist(err) {
			t.Fatalf("parent survived lease drain: %v", err)
		}
	})
}
