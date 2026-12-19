package engine_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/report"
	"github.com/unstablehumans/gateproof/internal/storage"
	"github.com/unstablehumans/gateproof/internal/workspace"
)

type writingApplicability struct{}

func (writingApplicability) Applicable(_ context.Context, _ catalog.Scenario, _ language.Target, w *language.Workspace) (language.Applicability, error) {
	return language.Applicability{Applicable: true}, w.WriteFile("go.sum", []byte("repair"), 0600)
}

func TestRejectPreparationWrites(t *testing.T) {
	p, rec, _, _, m := testPorts(t)
	p.Applicability = writingApplicability{}
	r := engine.Run(t.Context(), engine.Assessment{Gates: []gates.Gate{testGate("lint")}, Scenarios: []catalog.Scenario{testScenario("S-1")}}, p)
	if r.State != domain.StateFailed || rec.firstIndex("gate:") >= 0 || len(m.released) != 1 {
		t.Fatalf("state=%s events=%v", r.State, rec.events)
	}
}

type writingDependencies struct{ recordingModule }

func (writingDependencies) PrepareDependencies(_ context.Context, w *language.Workspace, _ language.Target) error {
	return w.WriteFile("go.mod", []byte("rewrite"), 0600)
}

func TestRejectDependencyWrites(t *testing.T) {
	p, rec, m := projectPorts(t, document)
	var err error
	p.Languages, err = language.NewRegistry(writingDependencies{recordingModule{r: rec}})
	if err != nil {
		t.Fatal(err)
	}
	r := engine.Run(t.Context(), engine.Assessment{Project: &engine.Project{}}, p)
	if r.State != domain.StateFailed || rec.firstIndex("gate:") >= 0 || len(m.released) != 1 {
		t.Fatalf("state=%s events=%v", r.State, rec.events)
	}
}

type orderedCopies struct{ *fakeWorkspaceManager }

func (m orderedCopies) Allocate(ctx context.Context, snap domain.Snapshot) (*language.Workspace, error) {
	if len(m.created) != len(m.released) {
		m.t.Error("previous operation still holds workspace")
	}
	if len(snap.Files) != 1 || string(snap.Files["project/testlang.project"]) != "demo\n" {
		m.t.Error("expected original capture")
	}
	return m.fakeWorkspaceManager.Allocate(ctx, snap)
}

func TestOneCopyPerOperation(t *testing.T) {
	p, _, _, planner, m := testPorts(t)
	p.Workspaces = orderedCopies{m}
	r := engine.Run(t.Context(), engine.Assessment{Gates: []gates.Gate{testGate("lint"), testGate("vet")}, Scenarios: []catalog.Scenario{testScenario("S-1")}}, p)
	if r.State != domain.StateCompleted || len(planner.calls) != 1 || len(m.released) != 6 {
		t.Fatalf("state=%s plans=%v releases=%d", r.State, planner.calls, len(m.released))
	}
}

type faultyReplay struct {
	at int
	*fakeWorkspaceManager
	cancel context.CancelCauseFunc
	cause  error
}

func (m faultyReplay) Allocate(ctx context.Context, snap domain.Snapshot) (*language.Workspace, error) {
	w, err := m.fakeWorkspaceManager.Allocate(ctx, snap)
	// With two gates, validation uses allocation four and replay starts at five.
	if err == nil && len(m.created) == m.at {
		if m.cancel != nil {
			m.cancel(m.cause)
		} else {
			err = w.WriteFile("project/testlang.project", []byte("altered"), 0600)
		}
	}
	return w, err
}

func twoGates() engine.Assessment {
	return engine.Assessment{Gates: []gates.Gate{testGate("lint"), testGate("vet")}, Scenarios: []catalog.Scenario{testScenario("S-1")}}
}

func TestReplayFailureIsLocal(t *testing.T) {
	for _, detect := range []bool{false, true} {
		p, rec, runner, planner, m := testPorts(t)
		p.Workspaces = faultyReplay{fakeWorkspaceManager: m, at: 5}
		log := &recordingSubscriber{}
		p.Progress = engine.NewPublisher(log)
		want := evaluator.VerdictInconclusive
		if detect {
			runner.results["vet"] = gates.NewResult("vet", 1, "", "", 0, []gates.Finding{{File: "project/crypto/weak_hash.go", Line: 2}})
			want = evaluator.VerdictBlocked
		}
		r := engine.Run(t.Context(), twoGates(), p)
		if r.State != domain.StateCompleted || len(r.Scenarios) != 1 || len(planner.calls) != 1 || len(m.released) != 6 {
			t.Fatalf("result=%+v", r)
		}
		row := r.Scenarios[0]
		if len(row.GateRuns) != 2 || row.GateRuns[0].Verdict != evaluator.VerdictError || row.Verdict != want || !report.Build(r, "test", 0).Incomplete {
			t.Fatalf("row=%+v", row)
		}
		for _, e := range log.find(engine.ProgressGateStarted) {
			if e.ScenarioID == "S-1" && e.Gate == "lint" {
				t.Fatal("failed replay reported a start")
			}
		}
		events := strings.Join(rec.events, " ")
		if strings.Count(events, "gate:lint@") != 1 || strings.Count(events, "gate:vet@") != 2 || strings.Count(events, "validate:") != 1 {
			t.Fatal(events)
		}
	}
}

func TestValidationDrift(t *testing.T) {
	p, _, _, planner, m := testPorts(t)
	planner.validate = func(_ context.Context, w *language.Workspace, _ language.Target, _ language.Mutation) (language.ValidationResult, error) {
		return language.ValidationResult{DefectPresent: true}, w.WriteFile("go.mod", nil, 0600)
	}
	r := engine.Run(t.Context(), twoGates(), p)
	row := r.Scenarios[0]
	if row.Verdict != evaluator.VerdictError || len(row.GateRuns) != 0 || len(m.released) != 4 {
		t.Fatal(row)
	}
}

func TestReplayInterruption(t *testing.T) {
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded} {
		p, _, _, _, m := testPorts(t)
		ctx, cancel := context.WithCancelCause(t.Context())
		p.Workspaces = faultyReplay{fakeWorkspaceManager: m, at: 5, cancel: cancel, cause: cause}
		r := engine.Run(ctx, twoGates(), p)
		if !errors.Is(r.Err, cause) || len(m.released) != 5 || len(r.Scenarios[0].GateRuns) != 0 {
			t.Fatal(r)
		}
	}
}

func TestValidationCleanupAfterCancellation(t *testing.T) {
	p, _, _, planner, m := testPorts(t)
	ctx, cancel := context.WithCancel(t.Context())
	p.Workspaces = &failingRelease{fakeWorkspaceManager: m, failAt: 4}
	planner.validate = func(context.Context, *language.Workspace, language.Target, language.Mutation) (language.ValidationResult, error) {
		cancel()
		return language.ValidationResult{}, context.Canceled
	}
	r := engine.Run(ctx, twoGates(), p)
	if r.State != domain.StateCancelled || !errors.Is(r.Err, execution.ErrCleanup) || len(m.released) != 4 {
		t.Fatal(r)
	}
}

type fixingGate struct {
	t     *testing.T
	calls int
}

func (g *fixingGate) RunGate(_ context.Context, gate gates.Gate, w *language.Workspace) (gates.Result, error) {
	g.calls++
	if g.calls > 2 {
		const name = "project/mutations/s-1.tl"
		data, err := w.ReadFile(name)
		if err != nil || string(data) != "// S-1: injected defect\n" {
			g.t.Errorf("unexpected replay %q: %v", data, err)
		}
		if gate.Name == "lint" {
			if err := w.WriteFile(name, []byte("fixed"), 0600); err != nil {
				return gates.Result{}, err
			}
			if err := os.Remove(filepath.Join(w.Root(), name)); err != nil {
				return gates.Result{}, err
			}
		}
	}
	return gates.NewResult(gate.Name, 0, "", "", 0, nil), nil
}

func TestSilentFixDoesNotScore(t *testing.T) {
	p, _, _, _, _ := testPorts(t)
	runner := &fixingGate{t: t}
	p.Gates = runner
	r := engine.Run(t.Context(), twoGates(), p)
	if runner.calls != 4 || r.Scenarios[0].Verdict != evaluator.VerdictMissed {
		t.Fatal(r)
	}
}

type exhaustedReplay struct{ *fakeWorkspaceManager }

func (m exhaustedReplay) Allocate(ctx context.Context, snap domain.Snapshot) (*language.Workspace, error) {
	if len(m.created) == 4 {
		return nil, storage.ErrLimit
	}
	return m.fakeWorkspaceManager.Allocate(ctx, snap)
}

func TestExhaustionDuringReplayIsFatal(t *testing.T) {
	p, rec, _, _, m := testPorts(t)
	p.Workspaces = exhaustedReplay{m}
	r := engine.Run(t.Context(), twoGates(), p)
	if !errors.Is(r.Err, storage.ErrLimit) || r.State != domain.StateFailed || len(r.Scenarios) != 1 || r.Scenarios[0].Verdict != evaluator.VerdictError || len(m.released) != 4 {
		t.Fatalf("incorrect partial results: %+v", r)
	}
	events := strings.Join(rec.events, " ")
	if strings.Count(events, "gate:") != 2 || strings.Count(events, "validate:") != 1 {
		t.Fatal(events)
	}
}

func TestProtectedValidationHandoff(t *testing.T) {
	for _, drift := range []string{"before", "after", "none"} {
		t.Run(drift, func(t *testing.T) {
			p, _, _, planner, _ := testPorts(t)
			parent := t.TempDir()
			b, err := storage.New(parent, 1, 0)
			if err != nil {
				t.Fatal(err)
			}
			pool, _, err := workspace.NewBoundAssessment(parent, "", b)
			if err != nil {
				t.Fatal(err)
			}
			p.Workspaces = pool
			calls := 0
			planner.validate = func(ctx context.Context, w *language.Workspace, _ language.Target, mutation language.Mutation) (language.ValidationResult, error) {
				calls++
				name := mutation.Files[0]
				if drift == "before" {
					if e := w.WriteFile(name, []byte("altered"), 0600); e != nil {
						return language.ValidationResult{}, e
					}
				}
				command, restore, e := pool.Transfer(ctx, w)
				if e != nil {
					return language.ValidationResult{}, e
				}
				if drift == "before" {
					t.Error("transferred changed validation input")
				}
				if e = os.Remove(filepath.Join(command.Root(), name)); e != nil {
					t.Error(e)
				}
				if e = restore(ctx); e != nil {
					return language.ValidationResult{}, e
				}
				if e = mutation.DefectCheck(w.FS()); e != nil {
					t.Error(e)
				}
				if drift == "after" {
					e = w.WriteFile(name, []byte("drift"), 0600)
				}
				return language.ValidationResult{DefectPresent: true}, e
			}
			r := engine.Run(t.Context(), twoGates(), p)
			if calls != 1 || len(planner.calls) != 1 || len(r.Scenarios) != 1 {
				t.Fatalf("calls=%d result=%+v", calls, r)
			}
			row := r.Scenarios[0]
			if drift == "none" {
				if len(row.GateRuns) != 2 || row.Err != nil {
					t.Fatal(row)
				}
			} else if row.Verdict != evaluator.VerdictError || len(row.GateRuns) != 0 {
				t.Fatal(row)
			}
		})
	}
}

func TestConfirmedMutation(t *testing.T) {
	for _, fail := range []bool{false, true} {
		p, _, _, _, m := testPorts(t)
		if fail {
			p.Workspaces = faultyReplay{fakeWorkspaceManager: m, at: 4}
		}
		log := &recordingSubscriber{}
		p.Progress = engine.NewPublisher(log)
		result := engine.Run(t.Context(), twoGates(), p)
		applied := log.find(engine.ProgressMutationApplied)
		if fail {
			if len(applied) != 0 || result.Scenarios[0].Verdict != evaluator.VerdictError {
				t.Fatal(applied, result.Scenarios)
			}
		} else if len(applied) != 1 || applied[0].ScenarioID != "S-1" || len(result.Scenarios[0].GateRuns) != 2 {
			t.Fatal(log.events)
		}
	}
}
