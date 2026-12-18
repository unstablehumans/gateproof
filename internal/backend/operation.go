package backend

import (
	"crypto/sha256"
	"encoding/json"
	"slices"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
)

// ExecutionDigest binds private execution inputs that the public Review omits.
// The source binding already includes the exact document and selected snapshot.
// JSON sorts target metadata keys. Keep ordered gates and commands as slices.
func (j Job) ExecutionDigest(r engine.Resolution, defs []gates.Gate, cfg *config.Config, ids []string, version string) ([32]byte, error) {
	if len(defs) == 0 || len(defs) != len(j.Commands) || len(ids) == 0 || (j.Target == "") == (j.TargetPath == "") {
		return [32]byte{}, execution.ErrDenied
	}
	for i, g := range defs {
		c := j.Commands[i]
		if c.Program != g.Executable || !slices.Equal(c.Arguments, g.Arguments) {
			return [32]byte{}, execution.ErrDenied
		}
	}
	data, err := json.Marshal(struct {
		Source                  [32]byte
		ID, Path                string
		CustomAllowed, Declared bool
		Target                  language.Target
		ProjectRoot, Manifest   string
		Gates                   []gates.Gate
		Commands                []Command
		Selection               config.Selection
		Scenarios               []string
		Catalog                 string
		Limits                  config.Limits
		Concurrency             int
	}{
		Source: j.Binding, ID: j.Target, Path: j.TargetPath,
		CustomAllowed: cfg.CustomTargetsAllowed(), Declared: r.Declared,
		Target: r.Target, ProjectRoot: r.Target.ProjectRoot(), Manifest: r.Manifest,
		Gates: defs, Commands: j.Commands,
		Selection: cfg.Selection, Scenarios: ids, Catalog: version,
		Limits: cfg.Limits, Concurrency: j.ScenarioConcurrency,
	})
	if err != nil {
		return [32]byte{}, err
	}
	return sha256.Sum256(data), nil
}

// VerifyOperation runs after independent target and gate binding in the child.
func (j Job) VerifyOperation(version string) func(engine.Resolution, []gates.Gate, *config.Config, []catalog.Scenario) error {
	return func(r engine.Resolution, defs []gates.Gate, cfg *config.Config, scenarios []catalog.Scenario) error {
		ids := make([]string, len(scenarios))
		for i, sc := range scenarios {
			ids[i] = sc.ID
		}
		actual, err := j.ExecutionDigest(r, defs, cfg, ids, version)
		if err != nil || actual != j.Operation {
			return execution.ErrDenied
		}
		return nil
	}
}
