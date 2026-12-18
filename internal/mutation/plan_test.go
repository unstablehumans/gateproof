package mutation_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/mutation"
)

func TestFrozenPlan(t *testing.T) {
	b := mutation.Binding{Capture: mutation.NewCapture(domain.Snapshot{Revision: "rev"}), Target: language.Target{ID: "svc", Path: "nested", Language: "go", Metadata: map[string]string{"module": "original", "project_root": "."}}, ScenarioID: "S", Version: "1"}
	ops := []mutation.AddFile{{Path: "a", Content: "synthetic-marker"}, {Path: "b", Content: "test"}}
	calls := 0
	plan, err := mutation.NewPlan(b, ops, func(_ context.Context, w *language.Workspace, target language.Target, m language.Mutation) (language.ValidationResult, error) {
		calls++
		target.Metadata["module"] = "changed"
		m.Files[0] = "changed"
		return language.ValidationResult{DefectPresent: true}, m.DefectCheck(w.FS())
	})
	if err != nil {
		t.Fatal(err)
	}
	ops[0].Content = "changed"
	for i := range 3 {
		w := newWorkspace(t)
		if err := plan.Apply(t.Context(), w, b); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			if _, err := plan.Validate(t.Context(), w); err != nil {
				t.Fatal(err)
			}
		}
		data, err := w.ReadFile("nested/a")
		if err != nil || string(data) != "synthetic-marker" {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
	for _, change := range []func(*mutation.Binding){
		func(x *mutation.Binding) { x.Capture = mutation.NewCapture(domain.Snapshot{Revision: "rev"}) },
		func(x *mutation.Binding) { x.Version = "2" },
		func(x *mutation.Binding) { x.ScenarioID = "other" },
		func(x *mutation.Binding) { x.Target.Path = "other" },
		func(x *mutation.Binding) { x.Target.ID = "other" },
		func(x *mutation.Binding) { x.Target.Language = "other" },
		func(x *mutation.Binding) { x.Target.Metadata = nil },
		func(x *mutation.Binding) {
			x.Target.Metadata = map[string]string{"module": "original", "project_root": "nested"}
		},
	} {
		x := b
		change(&x)
		w := newWorkspace(t)
		if err := plan.Apply(t.Context(), w, x); err == nil {
			t.Fatal("accepted foreign binding")
		}
		entries, err := os.ReadDir(w.Root())
		if err != nil || len(entries) != 0 {
			t.Fatal("unexpected writes")
		}
	}
}

func TestApplyPreflight(t *testing.T) {
	for _, name := range []string{"a/b", "A", "../outside", "link/file", "deep/../alias", "existing/file"} {
		w := newWorkspace(t)
		if err := w.WriteFile("existing", nil, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(".", filepath.Join(w.Root(), "link")); err != nil {
			t.Fatal(err)
		}
		err := mutation.Apply(w, []mutation.AddFile{{Path: "a"}, {Path: name}})
		if ok, _ := w.Exists("a"); err == nil || ok {
			t.Errorf("%s: err=%v partial=%v", name, err, ok)
		}
	}
}

// betweenWrites injects a fault once the first file is visible.
type betweenWrites struct {
	context.Context
	w         *language.Workspace
	interrupt func()
}

func (c *betweenWrites) Err() error {
	if c.interrupt != nil {
		if exists, _ := c.w.Exists("first"); exists {
			c.interrupt()
			c.interrupt = nil
		}
	}
	return c.Context.Err()
}

func TestPartialApplication(t *testing.T) {
	for _, cancelRun := range []bool{false, true} {
		w := newWorkspace(t)
		ctx, cancel := context.WithCancel(t.Context())
		b := mutation.Binding{Capture: mutation.NewCapture(domain.Snapshot{}), ScenarioID: "S", Version: "1", Target: language.Target{Language: "go"}}
		validator := func(context.Context, *language.Workspace, language.Target, language.Mutation) (language.ValidationResult, error) {
			t.Fatal("validation during replay")
			return language.ValidationResult{}, nil
		}
		ops := []mutation.AddFile{{Path: "first"}, {Path: "second", Content: "planned"}}
		plan, err := mutation.NewPlan(b, ops, validator)
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		fault := &betweenWrites{Context: ctx, w: w, interrupt: func() {
			if cancelRun {
				cancel()
				return
			}
			if err := w.WriteFile("second", []byte("existing"), 0600); err != nil {
				t.Fatal(err)
			}
		}}
		err = plan.Apply(fault, w, b)
		cancel()
		if err == nil {
			t.Fatal("partial application accepted")
		}
		if cancelRun {
			if err != context.Canceled {
				t.Fatal(err)
			}
			if exists, _ := w.Exists("second"); exists {
				t.Fatal("wrote after interruption")
			}
		} else if data, err := w.ReadFile("second"); err != nil || string(data) != "existing" {
			t.Fatal("concurrent file overwritten")
		}
	}
}
