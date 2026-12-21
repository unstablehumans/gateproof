package backend

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/report"
	"github.com/unstablehumans/gateproof/internal/storage"
	"github.com/unstablehumans/gateproof/internal/usage"
)

type Result = report.Report
type Update struct {
	MutationApplied            bool                   `json:",omitempty"`
	GateStarted                string                 `json:",omitempty"`
	GateEnded                  string                 `json:",omitempty"`
	LaunchFailed               bool                   `json:",omitempty"`
	State                      domain.AssessmentState `json:"state,omitempty"`
	Scenario, Verdict, Warning string
	Gate                       *report.GateRun
}
type event struct {
	seq          uint64
	data, legacy []byte
}
type run struct {
	observer    *usage.Observer
	id          string
	request     [32]byte
	state       domain.AssessmentState
	ctx         context.Context
	stop        context.CancelFunc
	expires     time.Time
	job         *Job
	baseline    []report.GateRun
	total, done int
	// selection is the reviewed scenario ID order; active holds the
	// scenarios currently in flight by their start event.
	selection, gates []string
	running, started map[string]string
	baselineClosed   bool
	nativeWarning    string
	active           []string
	logs             []object
	truncated        bool
	doc              json.RawMessage
	events           []event
	sequence         uint64
	changed          chan struct{}
}

// All run state is protected by Server.mu. Snapshots must not alias mutable slices.
func (j *run) snapshot() object {
	status := "pending"
	if j.state.IsTerminal() {
		status = "unavailable"
		if j.doc != nil {
			status = "available"
		}
	}
	data := object{"assessment_id": j.id, "state": j.state, "sequence": j.sequence, "total": j.total, "completed": j.done, "report": status, "logs": append([]object{}, j.logs...), "truncated": j.truncated, "baseline": append([]report.GateRun{}, j.baseline...)}
	if j.state.IsTerminal() {
		data["expires_at"] = j.expires
	}
	pairs := []object{}
	if name := j.running[""]; name != "" && j.state == domain.StateBaseline {
		data["current_gate"] = name
	}
	if len(j.active) > 0 {
		active := j.orderedActive()
		data["active_scenarios"] = active
		for _, id := range active {
			if name := j.running[id]; name != "" {
				pairs = append(pairs, object{"scenario_id": id, "gate_name": name})
			}
		}
	}
	data["active_gates"] = pairs
	return data
}

// orderedActive returns the in-flight scenario IDs in selection order.
func (j *run) orderedActive() []string {
	active := append([]string{}, j.active...)
	if len(j.selection) > 0 {
		rank := make(map[string]int, len(j.selection))
		for i, id := range j.selection {
			rank[id] = i
		}
		slices.SortStableFunc(active, func(a, b string) int {
			ra, rb := len(j.selection), len(j.selection)
			if r, ok := rank[a]; ok {
				ra = r
			}
			if r, ok := rank[b]; ok {
				rb = r
			}
			return ra - rb
		})
	}
	return active
}
func (j *run) emit(kind string, payload object) {
	j.sequence++
	encode := func(payload object) []byte {
		b, _ := json.Marshal(object{"assessment_id": j.id, "sequence": j.sequence, "kind": kind, "payload": payload})
		return b
	}
	b := encode(payload)
	legacy := b
	if kind == "log" {
		legacy = encode(legacyLog(payload))
	}
	j.events = append(j.events, event{j.sequence, b, legacy})
	if len(j.events) > 128 {
		j.events = j.events[1:]
	}
	close(j.changed)
	j.changed = make(chan struct{})
}
func (j *run) transition(state domain.AssessmentState) {
	if state == j.state {
		return
	}
	j.closeBaseline(state)
	j.state = state
	if state.IsTerminal() || state == domain.StateFinalizing {
		clear(j.running)
		clear(j.started)
		j.active = nil
	}
	j.summary("state", "info", state.String(), object{"state": state})
	j.emit("state_changed", object{"state": state})
}
func (s *Server) admit(v *session, in launch, job *Job, review object) (int, object, *failure) {
	key := digest(in)
	input, effective := digest(in.Setup), digest(review)
	s.mu.Lock()
	defer s.mu.Unlock()
	if !v.prune(time.Now()) {
		return 0, nil, lost
	}
	if prev := v.runs[in.ID]; prev != nil {
		if prev.request == key {
			return 200, prev.snapshot(), nil
		}
		return 0, nil, stale
	}
	b, ok := v.reviews[in.ID]
	if !ok || b.input != input {
		return 0, nil, stale
	}
	if review == nil {
		// Only an expired reserved launch may record a timeout without a
		// completed second review. Never dispatch or expose an unverified job.
		if b.pending == nil || b.pending.request != key || time.Now().Before(job.Deadline) {
			return 0, nil, stale
		}
		if len(v.runs) >= 16 {
			return 0, nil, &failure{429, "QUEUE_FULL", nil}
		}
		delete(v.reviews, in.ID)
		j := &run{id: in.ID, request: key, total: b.total, changed: make(chan struct{}), stop: func() {}}
		v.runs[in.ID] = j
		s.finish(j, domain.StateTimeout)
		return 202, j.snapshot(), nil
	}
	if b.operation != job.Operation || b.source != job.Binding || b.effective != effective || in.Catalog != review["catalog_version"] {
		return 0, nil, stale
	}
	if len(v.runs) >= 16 || s.active+s.draining+len(s.queue) >= s.o.Workers+s.o.Pending {
		return 0, nil, &failure{429, "QUEUE_FULL", nil}
	}
	delete(v.reviews, in.ID)
	ctx, stop := context.WithDeadline(v.ctx, job.Deadline)
	ids, _ := review["scenario_ids"].([]string)
	names, _ := review["gate_names"].([]string)
	queued := *job
	job.storage, job.Snapshot = nil, domain.Snapshot{}
	j := &run{id: in.ID, request: key, job: &queued, ctx: ctx, stop: stop, total: len(ids), selection: ids, gates: names, changed: make(chan struct{})}
	if queued.storage != nil && queued.storage.scope != nil {
		j.observer = queued.storage.scope.Observer
		j.ctx = queued.storage.scope.Context(ctx)
	}
	if s.o.Translator != nil {
		j.nativeWarning = s.o.Translator.Message("en", "execution.warning")
	}
	v.runs[in.ID] = j
	j.transition(domain.StateQueued)
	snapshot := j.snapshot()
	s.queue = append(s.queue, j)
	context.AfterFunc(ctx, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if j.state == domain.StateQueued && j.job != nil {
			s.cancel(j)
		}
	})
	s.dispatch()
	return 202, snapshot, nil
}
func (s *Server) cancel(j *run) {
	j.stop()
	if j.job != nil {
		if i := slices.Index(s.queue, j); i >= 0 {
			s.queue = slices.Delete(s.queue, i, i+1)
		}
		job := j.job
		j.job = nil
		state := interrupted(j.ctx)
		j.startCleanup(state)
		s.draining++
		s.wg.Go(func() {
			err := job.storage.close()
			s.mu.Lock()
			defer s.mu.Unlock()
			if err != nil {
				slog.Error("assessment storage cleanup failed")
			}
			j.finishCleanup(err != nil)
			s.finish(j, state)
			s.draining--
		})
	}
}
func interrupted(ctx context.Context) domain.AssessmentState {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return domain.StateTimeout
	}
	if ctx.Err() != nil {
		return domain.StateCancelled
	}
	return domain.StateFailed
}
func (s *Server) dispatch() {
	for s.active < s.o.Workers && len(s.queue) > 0 {
		j := s.queue[0]
		if j.ctx.Err() != nil {
			s.cancel(j)
			continue
		}
		s.queue = slices.Delete(s.queue, 0, 1)
		job := *j.job
		j.job = nil
		s.active++
		j.transition(domain.StatePreparing)
		s.wg.Go(func() { s.execute(j, job) })
	}
}
func (s *Server) execute(j *run, job Job) {
	ends := map[string]func(){}
	result, err := s.o.Run(j.ctx, job, func(u Update) {
		s.mu.Lock()
		defer s.mu.Unlock()
		j.progress(u)
		if u.GateStarted != "" && j.running[u.Scenario] != "" {
			ends[u.Scenario] = usage.From(j.ctx).Boundary()
		}
		if end := ends[u.Scenario]; end != nil && (u.GateEnded != "" || u.Gate != nil) {
			end()
			delete(ends, u.Scenario)
		}
	})
	s.mu.Lock()
	for _, end := range ends {
		end()
	}
	next := interrupted(j.ctx)
	if result != nil && result.AssessmentID == j.id && err == nil {
		next = result.State
	}
	j.startCleanup(next)
	s.mu.Unlock()
	resourceErr, cleanupErr := job.storage.finish(job.Budget)
	err = errors.Join(err, resourceErr)
	cleanupFailed := cleanupErr != nil || errors.Is(err, execution.ErrCleanup) || result != nil && result.CleanupFailed
	var doc []byte
	state := interrupted(j.ctx)
	resourceFailed := errors.Is(err, storage.ErrLimit)
	if (err == nil || errors.Is(err, execution.ErrCleanup) || resourceFailed) && result != nil && result.AssessmentID == j.id && result.State.IsTerminal() {
		if cleanupFailed || resourceFailed {
			result.CleanupFailed = cleanupFailed
			switch {
			case result.State == domain.StateCancelled || result.State == domain.StateTimeout:
				// Preserve the runner's recorded interruption.
			case state == domain.StateCancelled:
				result.State, result.Err = state, "cancelled"
			case state == domain.StateTimeout:
				result.State, result.Err = state, "timeout"
			default:
				result.State = domain.StateFailed
				if result.Err == "" {
					if cleanupFailed {
						result.Err = "cleanup"
					} else {
						result.Err = "error"
					}
				}
			}
			result.Incomplete = true
		}
		if result.SchemaVersion == report.SchemaVersion {
			result.ResourceUsage = j.observer.Peaks()
		}
		if b, e := report.MarshalJSONDocument(*result); e == nil && len(b) <= 64<<20 {
			doc = b
			state = result.State
		}
	}

	slog.Info("assessment finished", "cleanup_failed", cleanupFailed, "state", state.String(), "report", doc != nil)
	s.mu.Lock()
	defer s.mu.Unlock()
	j.stop()
	j.active = nil
	if doc != nil {
		j.doc = doc
		j.baseline = result.Baseline
		j.done = len(result.Scenarios)
	}
	j.finishCleanup(cleanupFailed)
	s.finish(j, state)
	s.active--
	s.dispatch()
}

// finish publishes the retention cutoff and terminal state under the same lock.
func (s *Server) finish(j *run, state domain.AssessmentState) {
	if j.doc != nil {
		j.summary("report_available", "info", "Report available", nil)
	} else {
		j.summary("report_unavailable", "warning", "Report unavailable", nil)
	}
	j.expires = time.Now().UTC().Add(s.o.ReportRetention)
	j.transition(state)
}
