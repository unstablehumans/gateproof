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
	Download(context.Context, *language.Workspace, language.Target) error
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

// PrepareDependencies resolves the selected module's dependencies into
// the caller-resolved host caches so gates can run against them offline.
func (m Module) PrepareDependencies(ctx context.Context, w *language.Workspace, t language.Target) error {
	if m.Tools == nil {
		return ErrUnavailable
	}
	return m.Tools.Download(ctx, w, t)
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
	if mut.DefectCheck == nil || mut.DefectCheck(w.FS()) != nil {
		return language.ValidationResult{}, nil
	}
	placement, err := packageConflict(w, t, mut.Files)
	if err != nil {
		return language.ValidationResult{}, err
	}
	if placement != nil {
		return language.ValidationResult{Invalid: true, DefectPresent: true, Issues: []language.ValidationIssue{*placement}}, nil
	}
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
	return language.ValidationResult{Invalid: len(issues) > 0, DefectPresent: true, Issues: issues}, nil
}

func contained(w *language.Workspace, name string) error {
	if !domain.ValidPath(name) || name == "." {
		return language.ErrEscapesWorkspace
	}
	_, err := w.Resolve(name)
	return err
}

// packageConflict detects packages skipped by ./... or mixed with existing Go
// sources. Reject these before a compiler can report ambiguous setup errors.
func packageConflict(w *language.Workspace, target language.Target, added []string) (*language.ValidationIssue, error) {
	root := target.ProjectRoot()
	scope := targetScope(target)
	manifest := path.Join(root, "go.mod")
	data, err := w.ReadFile(manifest)
	if err != nil {
		return nil, err
	}
	module, err := modfile.Parse(manifest, data, nil)
	if err != nil {
		return nil, fmt.Errorf("golang: invalid module manifest %q", manifest)
	}
	seen := map[string]bool{}
	for _, name := range added {
		if scope != "." && !strings.HasPrefix(name, scope+"/") {
			return nil, language.ErrEscapesWorkspace
		}
		dir := path.Dir(name)
		if path.Ext(name) != ".go" || seen[dir] {
			continue
		}
		seen[dir] = true
		if ignoredPackage(strings.TrimPrefix(dir, root+"/"), module.Ignore) {
			return &language.ValidationIssue{File: manifest, Message: "module ignores the injected package"}, nil
		}
		for parent := dir; parent != root; parent = path.Dir(parent) {
			if parent == "." {
				return nil, language.ErrEscapesWorkspace
			}
			mod := path.Join(parent, "go.mod")
			exists, err := w.Exists(mod)
			if err != nil {
				return nil, err
			}
			if exists {
				return &language.ValidationIssue{File: mod, Message: "nested module excludes the injected package"}, nil
			}
		}
		entries, err := fs.ReadDir(w.FS(), dir)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			file := path.Join(dir, entry.Name())
			if !entry.IsDir() && path.Ext(file) == ".go" && !slices.Contains(added, file) {
				return &language.ValidationIssue{File: file, Message: "injected package contains existing Go sources"}, nil
			}
		}
	}
	return nil, nil
}

// Go anchors ./ patterns at the module root. Other paths match complete
// directory components anywhere in the module, including ancestors.
func ignoredPackage(dir string, ignores []*modfile.Ignore) bool {
	dir = "/" + dir + "/"
	for _, ignore := range ignores {
		pattern, anchored := strings.CutPrefix(ignore.Path, "./")
		if !strings.HasPrefix(pattern, "/") {
			pattern = "/" + pattern
		}
		if !strings.HasSuffix(pattern, "/") {
			pattern += "/"
		}
		if strings.HasPrefix(dir, pattern) || (!anchored && strings.Contains(dir, pattern)) {
			return true
		}
	}
	return false
}
