// Package app is the composition root: the only package that imports
// concrete language modules and wires the engine together for the CLI,
// TUI and Web frontends.
package app

import (
	"context"
	"fmt"
	"regexp"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/golang"
	"github.com/unstablehumans/gateproof/internal/mutation"
)

// App is the assembled GateProof engine stack: the language registry, the
// embedded scenario catalog, the production gate adapter registry and the
// message translator.
type App struct {
	languages  *language.Registry
	scenarios  *catalog.Catalog
	translator *i18n.Translator
	adapters   *gates.Registry
}

// New assembles the stack with the production language set.
func New() (*App, error) {
	return NewWithModules(golang.Module{})
}

// NewWithModules assembles the stack with the given language modules. It
// is the extension seam: adding a language means registering its module
// here, with no core package change.
func NewWithModules(modules ...language.Module) (*App, error) {
	languages, err := language.NewRegistry(modules...)
	if err != nil {
		return nil, fmt.Errorf("app: register languages: %w", err)
	}
	scenarios, err := catalog.Embedded()
	if err != nil {
		return nil, fmt.Errorf("app: load catalog: %w", err)
	}
	translator, err := i18n.NewEmbedded()
	if err != nil {
		return nil, fmt.Errorf("app: load locales: %w", err)
	}
	adapters, err := gates.NewRegistry(
		gates.TextAdapter{},
		gates.GolangCILintAdapter{},
		gates.GoTestAdapter{},
		gates.GitleaksAdapter{},
		gates.SARIFAdapter{},
		gates.PatternAdapter{},
	)
	if err != nil {
		return nil, fmt.Errorf("app: register adapters: %w", err)
	}
	return &App{
		languages:  languages,
		scenarios:  scenarios,
		translator: translator,
		adapters:   adapters,
	}, nil
}

// Languages returns the language registry.
func (a *App) Languages() *language.Registry {
	return a.languages
}

// Catalog returns the embedded scenario catalog.
func (a *App) Catalog() *catalog.Catalog {
	return a.scenarios
}

// Translator returns the message translator.
func (a *App) Translator() *i18n.Translator {
	return a.translator
}

// Adapters returns the production gate adapter registry.
func (a *App) Adapters() *gates.Registry {
	return a.adapters
}

// EnginePorts builds the engine ports from the assembled stack: the
// detector, applicability evaluator and mutator run through the language
// registry, while the source, workspace manager and gate runner are
// provided by the caller (roadmap changes 02 and 03 implement them).
func (a *App) EnginePorts(
	source engine.SourceProvider,
	workspaces engine.WorkspaceManager,
	gateRunner engine.GateRunner,
	progress engine.Publisher,
) engine.Ports {
	return engine.Ports{
		Languages:     a.languages,
		Catalog:       a.scenarios,
		Adapters:      a.adapters,
		Source:        source,
		Workspaces:    workspaces,
		Gates:         gateRunner,
		Detector:      registryDetector{registry: a.languages},
		Applicability: registryApplicability{registry: a.languages},
		Planner:       registryPlanner{registry: a.languages},
		Progress:      progress,
	}
}

// registryDetector detects targets by running every registered module's
// project detection.
type registryDetector struct {
	registry *language.Registry
}

// Detect runs each module's DetectProjects and merges the targets.
func (d registryDetector) Detect(
	ctx context.Context,
	workspace *language.Workspace,
) ([]language.Target, error) {
	targets := []language.Target{}
	for _, id := range d.registry.Supported() {
		module, err := d.registry.Get(id)
		if err != nil {
			return nil, err
		}
		moduleTargets, err := module.DetectProjects(ctx, workspace)
		if err != nil {
			return nil, fmt.Errorf("app: detect %q projects: %w", string(id), err)
		}
		targets = append(targets, moduleTargets...)
	}
	return targets, nil
}

// registryApplicability evaluates a scenario's applicability through the
// module responsible for the target's language.
type registryApplicability struct {
	registry *language.Registry
}

// Applicable resolves the scenario's implementation and evaluates its
// condition through the responsible module.
func (a registryApplicability) Applicable(
	ctx context.Context,
	scenario catalog.Scenario,
	target language.Target,
	workspace *language.Workspace,
) (language.Applicability, error) {
	implementation, ok := scenario.ImplementationFor(target.Language)
	if !ok {
		return language.Applicability{
			Applicable: false,
			Reason:     "no implementation for language " + string(target.Language),
		}, nil
	}
	module, err := a.registry.Get(target.Language)
	if err != nil {
		return language.Applicability{}, err
	}
	return module.EvaluateApplicability(ctx, workspace, target, implementation.Applicability)
}

// registryPlanner resolves and renders the selected implementation once.
type registryPlanner struct{ registry *language.Registry }

func (m registryPlanner) Generate(ctx context.Context, scenario catalog.Scenario, b mutation.Binding) (*mutation.Plan, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	target := b.Target
	implementation, ok := scenario.ImplementationFor(target.Language)
	if !ok {
		return nil, fmt.Errorf(
			"app: scenario %q has no implementation for language %q",
			scenario.ID,
			string(target.Language),
		)
	}
	module, err := m.registry.Get(target.Language)
	if err != nil {
		return nil, err
	}

	data := mutation.Data{
		ScenarioID: scenario.ID,
		Language:   implementation.Language,
		TargetPath: target.Path,
		Secrets:    mutation.Secrets(scenario.ID, referencedSecrets(implementation.Files)...),
	}
	operations, err := mutation.Render(implementation.Files, data)
	if err != nil {
		return nil, fmt.Errorf("app: render scenario %q: %w", scenario.ID, err)
	}
	return mutation.NewPlan(b, operations, module.ValidateMutation)
}

// secretRefPattern matches {{.Secrets.Name}} references in templates.
var secretRefPattern = regexp.MustCompile(`\{\{\s*\.Secrets\.([A-Za-z0-9_]+)\s*\}\}`)

// referencedSecrets returns the secret names referenced by the
// implementation's templates, in first-reference order.
func referencedSecrets(files []catalog.FileSpec) []string {
	names := []string{}
	seen := map[string]struct{}{}
	for _, file := range files {
		for _, match := range secretRefPattern.FindAllStringSubmatch(file.Content, -1) {
			name := match[1]
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}
			names = append(names, name)
		}
	}
	return names
}
