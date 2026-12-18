package engine

import (
	"context"
	"errors"
	"maps"
	"path"
	"strings"

	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/source/selection"
)

// Resolution keeps declaration provenance separate from a generated ID.
type Resolution struct {
	Target      language.Target
	Eligible    []language.Target
	Manifest    string
	Declared    bool
	declaration *config.Target
}

// PathError contains only a stable reason, never an untrusted path.
type PathError struct{ Reason string }

func (e *PathError) Error() string { return "engine: target path: " + e.Reason }

func projectIndex(detected []language.Target) (map[domain.LanguageID]map[string]language.Target, error) {
	candidates := make(map[domain.LanguageID]map[string]language.Target)
	for _, t := range detected {
		if candidates[t.Language] == nil {
			candidates[t.Language] = make(map[string]language.Target)
		}
		dir := path.Clean(t.Path)
		if _, ok := candidates[t.Language][dir]; ok {
			return nil, errors.New("engine: ambiguous detected target path")
		}
		candidates[t.Language][dir] = t
	}

	return candidates, nil
}

func resolveDirectory(ctx context.Context, w *language.Workspace, reg *language.Registry, id domain.LanguageID, dir string, projects map[string]language.Target, covers func(string) bool) (language.Target, error) {
	if t, ok := projects[dir]; ok {
		facts := make(map[string]string, len(t.Metadata))
		maps.Copy(facts, t.Metadata)
		t.Metadata = facts
		return t, nil
	}
	m, err := reg.Get(id)
	if err != nil {
		return language.Target{}, err
	}
	resolver, ok := m.(language.DirectoryResolver)
	if !ok {
		return language.Target{}, language.ErrNoOwner
	}
	owner, err := resolver.ResolveDirectory(ctx, w, dir, projects, covers)
	if err != nil {
		return language.Target{}, err
	}
	t, ok := projects[owner]
	if !ok || !domain.ValidPath(owner) || (owner != "." && !strings.HasPrefix(dir, owner+"/")) {
		return language.Target{}, errors.New("engine: invalid project owner")
	}
	facts := make(map[string]string, len(t.Metadata)+1)
	maps.Copy(facts, t.Metadata)
	facts["project_root"] = owner
	t.Path, t.Metadata = dir, facts
	return t, nil
}

// ResolveTarget binds all declarations before applying either selector.
// A missing selector keeps the CLI's single-candidate rule.
func ResolveTarget(ctx context.Context, w *language.Workspace, reg *language.Registry, c *config.Config, detected []language.Target, id, dir string) (Resolution, error) {
	eligible, err := Eligible(ctx, w, reg, c, detected)
	if err != nil {
		return Resolution{}, err
	}
	r := Resolution{Eligible: eligible}
	if dir == "" {
		r.Target, err = selectTarget(id, eligible)
		if err != nil {
			ids := make([]string, len(eligible))
			for i, t := range eligible {
				ids[i] = t.ID
			}
			return Resolution{}, &TargetError{IDs: ids, Err: err}
		}
	} else {
		if id != "" || !domain.ValidPath(dir) {
			return Resolution{}, &PathError{"INVALID"}
		}
		var found bool
		for _, t := range eligible {
			if path.Clean(t.Path) == dir {
				if found {
					return Resolution{}, &PathError{"DUPLICATE"}
				}
				found = true
				r.Target = t
			}
		}
		if !found {
			if !c.CustomTargetsAllowed() {
				return Resolution{}, &PathError{"FORBIDDEN"}
			}
			if !make(directoryIndex).contains(ctx, w, dir) {
				if ctx.Err() != nil {
					return Resolution{}, ctx.Err()
				}
				return Resolution{}, &PathError{"UNKNOWN"}
			}
			r.Target, err = customTarget(ctx, w, reg, c, detected, dir)
			if err != nil {
				return Resolution{}, err
			}
		}
	}
	if ctx.Err() != nil {
		return Resolution{}, ctx.Err()
	}
	for i := range c.Targets {
		d := &c.Targets[i]
		if d.ID == r.Target.ID && d.Language == r.Target.Language && d.Path == path.Clean(r.Target.Path) {
			r.declaration = d
			r.Declared = true
			break
		}
	}
	m, err := reg.Get(r.Target.Language)
	if err != nil {
		return Resolution{}, err
	}
	if p, ok := m.(language.ManifestProvider); ok {
		r.Manifest = p.Manifest(r.Target)
	}
	return r, nil
}

func customTarget(ctx context.Context, w *language.Workspace, reg *language.Registry, c *config.Config, detected []language.Target, dir string) (language.Target, error) {
	index, err := projectIndex(detected)
	if err != nil {
		return language.Target{}, err
	}
	covers := selection.CoversFile(c.Source)
	var result language.Target
	for _, id := range reg.Supported() {
		if len(index[id]) == 0 {
			continue
		}
		t, err := resolveDirectory(ctx, w, reg, id, dir, index[id], covers)
		if ctx.Err() != nil {
			return language.Target{}, ctx.Err()
		}
		if errors.Is(err, language.ErrNoOwner) {
			continue
		}
		if err != nil {
			return language.Target{}, &config.Diagnostic{Field: "source", Reason: "value"}
		}
		if result.Language != "" {
			return language.Target{}, &PathError{"DUPLICATE"}
		}
		result = t
	}
	if result.Language == "" {
		return language.Target{}, &PathError{"UNKNOWN"}
	}
	result.ID = "custom:" + string(result.Language) + ":" + dir
	for _, d := range c.Targets {
		if d.ID == result.ID {
			return language.Target{}, &PathError{"DUPLICATE"}
		}
	}
	for _, d := range detected {
		if d.ID == result.ID {
			return language.Target{}, &PathError{"DUPLICATE"}
		}
	}
	return result, nil
}
