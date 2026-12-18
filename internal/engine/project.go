package engine

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	selector "github.com/unstablehumans/gateproof/internal/source/selection"
)

// Project requests shared, configuration-driven preparation. ConfigFile
// is an explicit caller choice and cannot be supplied by repository YAML.
type Project struct {
	ConfigFile string
	Selection  *config.Selection
	Format     string
	Locale     string
	Limits     config.Limits
}

// capture validates explicit configuration before source access. The default
// is always decoded from the same bytes that will populate the workspace.
func (a *Assessment) capture(ctx context.Context, p Ports, started time.Time) (domain.Snapshot, *config.Config, error) {
	var settings *config.Config
	load := func(files map[string][]byte) error {
		if p.Languages == nil || p.Catalog == nil {
			return errors.New("engine: project registries unavailable")
		}
		c, err := config.Load(a.Project.ConfigFile, files)
		if err != nil {
			return err
		}
		a.Scenarios, err = c.Validate(p.Languages, p.Catalog, p.Adapters)
		if err != nil {
			return err
		}
		if a.Project.Format != "" {
			c.Format = a.Project.Format
		}
		ceilings := a.Project.Limits
		if a.Project.ConfigFile == "" {
			ceilings = ceilings.RepositoryCeilings()
		}
		effective := c.Effective(ceilings, a.Project.Locale)
		settings = &effective
		if a.Project.Selection != nil {
			// Keep the validated locale for diagnostics if the override fails.
			c.Selection = *a.Project.Selection
			a.Scenarios, err = c.Validate(p.Languages, p.Catalog, p.Adapters)
			if err != nil {
				return err
			}
			effective.Selection = c.Selection
		}
		return nil
	}
	if a.Project != nil && a.Project.ConfigFile != "" {
		if err := load(nil); err != nil {
			return domain.Snapshot{}, settings, err
		}
	}
	if err := ctx.Err(); err != nil {
		return domain.Snapshot{}, settings, err
	}
	// Before a default document is available, only the trusted caller
	// ceiling and the source provider's own budgets can apply.
	if a.Project != nil {
		limit := a.Project.Limits.Timeout
		if a.Project.ConfigFile != "" {
			limit = settings.Limits.Timeout
		}
		if limit > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithDeadline(ctx, started.Add(limit))
			defer cancel()
		}
	}
	session, err := p.Source.Open(ctx)
	if err != nil {
		return domain.Snapshot{}, settings, fmt.Errorf("engine: provide source: %w", err)
	}
	var snapshot domain.Snapshot
	if a.Project != nil && a.Project.ConfigFile == "" {
		var data []byte
		var present bool
		data, present, err = session.ReadConfig(ctx)
		if err == nil {
			files := map[string][]byte{}
			if present {
				files[config.DefaultFile] = data
			}
			err = load(files)
		}
		if err == nil && settings.Limits.Timeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithDeadline(ctx, started.Add(settings.Limits.Timeout))
			defer cancel()
		}
	}
	if err == nil && ctx.Err() == nil {
		var scope domain.Scope
		if settings != nil {
			scope = domain.Scope{Include: slices.Clone(settings.Source.Include), Exclude: slices.Clone(settings.Source.Exclude)}
		}
		snapshot, err = session.Capture(ctx, scope)
		var missing *domain.MissingInput
		if errors.As(err, &missing) {
			err = &config.Diagnostic{Field: fmt.Sprintf("source.include[%d]", missing.Index), Reason: "required"}
		}
	}
	cleanup, cancel := execution.CleanupContext(ctx)
	defer cancel()
	err = errors.Join(err, execution.StartCleanup(session.Close).Wait(cleanup), ctx.Err())
	if err == nil && a.Project != nil && snapshot.Revision == "" {
		err = errors.New("engine: missing source identity")
	}
	return snapshot, settings, err
}

// Eligible matches detected targets to the configured identities without running tools.
func Eligible(ctx context.Context, w *language.Workspace, registry *language.Registry, c *config.Config, detected []language.Target) ([]language.Target, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(c.Targets) == 0 {
		return detected, nil
	}
	candidates, err := projectIndex(detected)
	if err != nil {
		return nil, err
	}
	dirs := make(directoryIndex)
	covers := selector.CoversFile(c.Source)
	result := make([]language.Target, 0, len(c.Targets))
	for i, d := range c.Targets {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		invalid := &config.Diagnostic{Field: fmt.Sprintf("targets[%d]", i), Reason: "value"}
		if !dirs.contains(ctx, w, d.Path) {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, invalid
		}
		t, err := resolveDirectory(ctx, w, registry, d.Language, d.Path, candidates[d.Language], covers)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if errors.Is(err, language.ErrUncoveredBoundary) {
				return nil, &config.Diagnostic{Field: "source", Reason: "value"}
			}
			return nil, invalid
		}
		t.ID = d.ID
		result = append(result, t)
	}
	return result, nil
}

// Match snapshot spelling even on case-insensitive filesystems. Read each
// requested parent once across declarations and never descend through links.
type directoryIndex map[string]map[string]bool

func (dirs directoryIndex) contains(ctx context.Context, w *language.Workspace, dir string) bool {
	if !domain.ValidPath(dir) {
		return false
	}
	if dir == "." {
		return true
	}
	parent := "."
	for part := range strings.SplitSeq(dir, "/") {
		if ctx.Err() != nil {
			return false
		}
		if dirs[parent] == nil {
			entries, err := fs.ReadDir(w.FS(), parent)
			if err != nil {
				return false
			}
			children := make(map[string]bool)
			for _, entry := range entries {
				if entry.IsDir() {
					children[entry.Name()] = true
				}
			}
			dirs[parent] = children
		}
		if !dirs[parent][part] {
			return false
		}
		parent = path.Join(parent, part)
	}
	return true
}

// Verify every component so a scope cannot follow a link to a sibling
// target, even when that sibling is still inside the repository.
func directory(w *language.Workspace, dir string) error {
	if !domain.ValidPath(dir) {
		return language.ErrEscapesWorkspace
	}
	prefix := "."
	for part := range strings.SplitSeq(dir, "/") {
		prefix = path.Join(prefix, part)
		info, err := w.Lstat(prefix)
		if err != nil || !info.IsDir() {
			return errors.New("engine: expected an existing contained directory")
		}
	}
	return nil
}

// BindGates anchors shared checks and only the matched declaration's checks.
func (r Resolution) BindGates(c *config.Config, w *language.Workspace, adapters *gates.Registry) ([]gates.Gate, error) {
	t := r.Target
	if err := directory(w, path.Clean(t.Path)); err != nil {
		return nil, err
	}
	effective := slices.Clone(c.Gates)
	appendTarget := func(group []gates.Gate) {
		for _, g := range group {
			g.Scope = path.Join(t.Path, g.Scope)
			effective = append(effective, g)
		}
	}
	appendTarget(c.TargetGates)
	if r.declaration != nil {
		appendTarget(r.declaration.Gates)
	}
	if len(effective) == 0 {
		return nil, &config.Diagnostic{Field: "gates", Reason: "required"}
	}
	for i := range effective {
		g := &effective[i]
		if err := directory(w, g.Scope); err != nil {
			return nil, errors.Join(&config.Diagnostic{Field: fmt.Sprintf("gates[%d].scope", i), Reason: "path"}, err)
		}
		if adapters == nil {
			return nil, gates.ErrUnknownAdapter
		}
		if _, err := adapters.Get(g.Adapter); err != nil {
			return nil, fmt.Errorf("engine: gates[%d].adapter: %w", i, gates.ErrUnknownAdapter)
		}
		g.OutputBytes = c.Limits.OutputBytes
	}
	return effective, nil
}

func (a *Assessment) prepare(ctx context.Context, p Ports, w *language.Workspace, c *config.Config) (language.Target, error) {
	detected, err := p.Detector.Detect(ctx, w)
	if err != nil {
		return language.Target{}, fmt.Errorf("engine: detect targets: %w", err)
	}
	if err = ctx.Err(); err != nil {
		return language.Target{}, err
	}
	if c == nil {
		return selectTarget(a.TargetID, detected)
	}
	resolved, err := ResolveTarget(ctx, w, p.Languages, c, detected, a.TargetID, a.TargetPath)
	if err != nil {
		return language.Target{}, err
	}
	t := resolved.Target
	a.Gates, err = resolved.BindGates(c, w, p.Adapters)
	if err != nil {
		return t, err
	}
	if a.OnResolved != nil {
		if err := a.OnResolved(resolved, a.Gates, c, a.Scenarios); err != nil {
			return t, err
		}
	}
	if p.Authorize != nil {
		if err := p.Authorize(a.Gates); err != nil {
			return t, err
		}
	}
	if len(a.Scenarios) == 0 {
		return language.Target{}, errors.New("engine: no scenarios selected")
	}
	module, err := p.Languages.Get(t.Language)
	if err != nil {
		return language.Target{}, err
	}
	tools, err := module.PrepareToolchain(ctx, w, t)
	if err != nil {
		return t, fmt.Errorf("engine: prepare toolchain: %w", err)
	}
	// Dependencies are resolved once here, before any gate or scenario, so
	// baseline and scenario gates run against the same prepared caches.
	if err = module.PrepareDependencies(ctx, w, t); err != nil {
		return t, fmt.Errorf("engine: prepare dependencies: %w", err)
	}
	facts := map[string]string{}
	maps.Copy(facts, t.Metadata)
	maps.Copy(facts, tools.Metadata)
	t.Metadata = facts
	return t, nil
}

// TargetError exposes only the eligible identifiers to interfaces.
type TargetError struct {
	IDs []string
	Err error
}

func (e *TargetError) Error() string { return e.Err.Error() }
func (e *TargetError) Unwrap() error { return e.Err }
