// Package golang discovers Go modules and evaluates their project facts.
package golang

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
)

var ErrUnavailable = errors.New("golang: toolchain unavailable")

// Tools is implemented by the execution environment. A manifest only
// declares requested versions, so a missing provider cannot verify them.
type Tools interface {
	Version(context.Context, *language.Workspace, language.Target) (string, error)
	Check(context.Context, *language.Workspace, language.Target) ([]language.ValidationIssue, error)
}

type Module struct{ Tools Tools }

func (Module) Language() domain.LanguageID { return "go" }

func (m Module) DetectProjects(ctx context.Context, w *language.Workspace) ([]language.Target, error) {
	var found []language.Target
	err := fs.WalkDir(w.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("golang: cannot access %q", name)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".hg", ".svn", "vendor":
				return fs.SkipDir
			}
			// Hidden directories are not project source, matching the go
			// tool's own package-pattern convention: example manifests in
			// tooling caches never become candidate targets.
			if strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		if d.Name() != "go.mod" || !d.Type().IsRegular() {
			return nil
		}
		b, err := w.ReadFile(name)
		if err != nil {
			return fmt.Errorf("golang: cannot read %q", name)
		}
		f, err := modfile.Parse(name, b, nil)
		if err != nil || f.Module == nil || f.Module.Mod.Path == "" {
			return fmt.Errorf("golang: invalid module manifest %q", name)
		}
		facts := map[string]string{"module": f.Module.Mod.Path}
		if f.Go != nil {
			facts["go"] = f.Go.Version
		}
		if f.Toolchain != nil {
			facts["toolchain"] = f.Toolchain.Name
		}
		for _, req := range f.Require {
			facts["dependency:"+req.Mod.Path] = req.Mod.Version
		}
		dir := path.Dir(name)
		id := "go:" + dir
		if dir == "." {
			dir = ""
		}
		found = append(found, language.Target{ID: id, Path: dir, Language: m.Language(), Metadata: facts})
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.SortFunc(found, func(a, b language.Target) int { return strings.Compare(a.Path, b.Path) })
	return found, nil
}

func (m Module) PrepareToolchain(ctx context.Context, w *language.Workspace, t language.Target,
) (language.Toolchain, error) {
	if err := ctx.Err(); err != nil {
		return language.Toolchain{}, err
	}
	if m.Tools == nil {
		return language.Toolchain{}, ErrUnavailable
	}
	v, err := m.Tools.Version(ctx, w, t)
	if err != nil {
		return language.Toolchain{}, err
	}
	if strings.TrimSpace(v) == "" {
		return language.Toolchain{}, ErrUnavailable
	}
	return language.Toolchain{Metadata: map[string]string{"version": v}}, nil
}

func (m Module) EvaluateApplicability(
	ctx context.Context,
	w *language.Workspace,
	t language.Target,
	condition language.ApplicabilityFunc,
) (language.Applicability, error) {
	if err := ctx.Err(); err != nil {
		return language.Applicability{}, err
	}
	if condition == nil {
		return language.Applicability{}, errors.New("golang: missing applicability condition")
	}
	metadata := map[string]string{}
	maps.Copy(metadata, t.Metadata)
	if metadata["version"] == "" {
		tc, err := m.PrepareToolchain(ctx, w, t)
		if err != nil {
			return language.Applicability{}, err
		}
		maps.Copy(metadata, tc.Metadata)
	}
	ok, reason := condition(language.Facts{Language: m.Language(), Metadata: metadata, Files: w.FS()})
	return language.Applicability{Applicable: ok, Reason: reason}, nil
}

func (m Module) ValidateMutation(
	ctx context.Context,
	w *language.Workspace,
	t language.Target,
	mut language.Mutation,
) (language.ValidationResult, error) {
	if err := ctx.Err(); err != nil {
		return language.ValidationResult{}, err
	}
	if m.Tools == nil {
		return language.ValidationResult{}, ErrUnavailable
	}
	for _, name := range mut.Files {
		if err := contained(w, name); err != nil {
			return language.ValidationResult{}, err
		}
	}
	present := mut.DefectCheck != nil && mut.DefectCheck(w.FS()) == nil
	issues, err := m.Tools.Check(ctx, w, t)
	if err != nil {
		return language.ValidationResult{}, err
	}
	issues = slices.Clone(issues)
	for i, issue := range issues {
		if issue.File != "" {
			if err := contained(w, issue.File); err != nil {
				return language.ValidationResult{}, err
			}
		}
		issues[i].InMutationFiles = issue.File != "" && slices.Contains(mut.Files, issue.File)
	}
	return language.ValidationResult{DefectPresent: present, Issues: issues}, nil
}

func contained(w *language.Workspace, name string) error {
	if !domain.ValidPath(name) || name == "." {
		return language.ErrEscapesWorkspace
	}
	_, err := w.Resolve(name)
	return err
}
