package mutation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/workspace"
)

// Capture identifies a single assessment snapshot, even at a repeated revision.
type Capture struct{ snapshot domain.Snapshot }

// NewCapture borrows a sealed view. The pointer distinguishes
// separate assessments of the same revision without exposing writable data.
func NewCapture(snapshot domain.Snapshot) *Capture { return &Capture{snapshot: snapshot} }

func (c *Capture) Snapshot() domain.Snapshot { return c.snapshot }

// Binding supplies the independently selected inputs for an application.
type Binding struct {
	Capture             *Capture
	Target              language.Target
	ScenarioID, Version string
}

type Validator func(context.Context, *language.Workspace, language.Target, language.Mutation) (language.ValidationResult, error)

// Plan owns the rendered bytes for one scenario. It never retains a workspace.
type Plan struct {
	binding    Binding
	operations []AddFile
	additions  map[string][]byte
	validate   Validator
}

// NewPlan anchors only valid target-relative additions and freezes caller data.
func NewPlan(b Binding, ops []AddFile, validate Validator) (*Plan, error) {
	if b.Capture == nil || validate == nil || len(ops) == 0 {
		return nil, errors.New("mutation: incomplete plan")
	}
	if b.Target.Path != "" && !domain.ValidPath(b.Target.Path) {
		return nil, language.ErrEscapesWorkspace
	}
	b.Target.Metadata = maps.Clone(b.Target.Metadata)
	p := &Plan{
		binding:    b,
		operations: slices.Clone(ops),
		additions:  make(map[string][]byte, len(ops)),
		validate:   validate,
	}
	for i, op := range ops {
		if !domain.ValidPath(op.Path) || op.Path == "." {
			return nil, language.ErrEscapesWorkspace
		}
		name := path.Join(b.Target.Path, op.Path)
		p.operations[i].Path = name
		p.additions[name] = []byte(op.Content)
	}
	return p, nil
}

// AllocationContext supplies the frozen additions before admission.
func (p *Plan) AllocationContext(ctx context.Context) context.Context {
	return workspace.WithAdditions(ctx, p.additions)
}

// Apply verifies the binding and reconstructs the exact files without validation.
func (p *Plan) Apply(ctx context.Context, w *language.Workspace, b Binding) error {
	expected := p.binding
	if b.Capture != expected.Capture || b.ScenarioID != expected.ScenarioID || b.Version != expected.Version ||
		b.Target.ID != expected.Target.ID || b.Target.Language != expected.Target.Language || b.Target.Path != expected.Target.Path || !maps.Equal(b.Target.Metadata, expected.Target.Metadata) {
		return errors.New("mutation: plan binding mismatch")
	}
	if err := apply(ctx, w, p.operations); err != nil {
		return err
	}
	return workspace.Verify(ctx, w, p.binding.Capture.snapshot, p.additions)
}

// Validate performs the full language check once before gate replay.
func (p *Plan) Validate(ctx context.Context, w *language.Workspace) (language.ValidationResult, error) {
	target := p.binding.Target
	target.Metadata = maps.Clone(target.Metadata)
	m := language.Mutation{DefectCheck: p.checkDefect}
	for _, op := range p.operations {
		m.Files = append(m.Files, op.Path)
	}
	result, err := p.validate(ctx, w, target, m)
	if err != nil {
		return result, err
	}
	return result, workspace.Verify(ctx, w, p.binding.Capture.snapshot, p.additions)
}

func (p *Plan) checkDefect(files fs.FS) error {
	for _, op := range p.operations {
		data, err := fs.ReadFile(files, op.Path)
		if err != nil {
			return err
		}
		if string(data) != op.Content {
			return fmt.Errorf("mutation: defect file %q content mismatch", op.Path)
		}
	}
	return nil
}
