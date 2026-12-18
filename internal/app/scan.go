package app

import (
	"context"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"time"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/execution/native"
	"github.com/unstablehumans/gateproof/internal/gates"
)

// GateError identifies the unresolved host tool without copying arguments.
type GateError struct {
	Name, Program string
	Err           error
}

func (e *GateError) Error() string {
	return fmt.Sprintf("app: gate %q executable %q unavailable", e.Name, e.Program)
}
func (e *GateError) Unwrap() error { return e.Err }

// AuthorizeGates resolves all gates in a caller-supplied configuration.
// Scan uses only the gates bound to the selected target instead.
func (a *App) AuthorizeGates(cfg *config.Config) ([]native.Command, error) {
	defs := slices.Concat(cfg.Gates, cfg.TargetGates)
	for _, target := range cfg.Targets {
		defs = append(defs, target.Gates...)
	}
	return authorizeBound(defs)
}

func authorizeBound(defs []gates.Gate) ([]native.Command, error) {
	commands := []native.Command{}
	for _, gate := range defs {
		if slices.ContainsFunc(commands, func(c native.Command) bool {
			return c.Program == gate.Executable && slices.Equal(c.Arguments, gate.Arguments)
		}) {
			continue
		}
		path, err := native.Resolve(gate.Executable)
		if err != nil {
			return nil, &GateError{gate.Name, filepath.Base(gate.Executable), err}
		}
		// Gate commands run as absolute host programs: a relative
		// resolution would be denied by the policy during the baseline
		// instead of failing here with the gate's name.
		if !filepath.IsAbs(path) {
			return nil, &GateError{gate.Name, filepath.Base(gate.Executable), errors.New("relative program")}
		}
		commands = append(commands, native.Command{
			Program:   gate.Executable,
			Path:      path,
			Arguments: slices.Clone(gate.Arguments),
		})
	}
	return commands, nil
}

// ScanPreview contains only relative paths and display fields from bound gates.
type ScanPreview struct {
	Locale, ID, Language, Directory, ProjectRoot, Manifest string
	Gates                                                  []GateDirectory
}

type GateDirectory struct {
	Name, Directory string
}

// ScanOptions carries the caller decisions for one scan. Source is
// the caller-assembled project selection: the source package's policy is
// supplied by the trusted caller, and scan's documented selection lives
// with the CLI that owns it. Parent is a trusted temporary directory
// outside the source; Warn receives the localized native-execution
// warning. ScenarioConcurrency is the trusted maximum number of scenarios
// executing at once; zero runs scenarios sequentially.
type ScanOptions struct {
	Selection           *config.Selection
	Format              string
	OnLocale            func(string)
	ConfigFile          string
	Target              string
	TargetPath          string
	Preview             func(ScanPreview) error
	Locale              string
	Timeout             time.Duration
	Parent              string
	Source              engine.SourceProvider
	ScenarioConcurrency int
	StorageLimit        int64
	Warn                func(string) error
}

// Scan authorizes the bound commands from the same configuration as the engine.
func (a *App) Scan(ctx context.Context, opts ScanOptions, progress engine.Publisher) engine.Result {
	if opts.Source == nil {
		return engine.Result{State: domain.StateFailed, Err: errors.New("app: scan source is missing")}
	}
	// A missing tool must not mask configuration or target errors.
	goPath, toolErr := native.Resolve("go")
	assessment := engine.Assessment{
		TargetID:   opts.Target,
		TargetPath: opts.TargetPath,
		Project: &engine.Project{
			ConfigFile: opts.ConfigFile, Selection: opts.Selection, Format: opts.Format,
			Locale: opts.Locale,
			Limits: config.Limits{Timeout: opts.Timeout},
		},
	}
	if opts.Preview != nil {
		assessment.OnResolved = func(res engine.Resolution, bound []gates.Gate, cfg *config.Config, _ []catalog.Scenario) error {
			target := res.Target
			preview := ScanPreview{Locale: cfg.Locale, ID: target.ID, Language: string(target.Language), Directory: path.Clean(target.Path), ProjectRoot: target.ProjectRoot(), Manifest: res.Manifest}
			for _, gate := range bound {
				preview.Gates = append(preview.Gates, GateDirectory{Name: gate.Name, Directory: gate.Scope})
			}
			return opts.Preview(preview)
		}
	}
	return a.RunNative(ctx, assessment, opts.Source, NativeOptions{
		Parent: opts.Parent, StorageLimit: opts.StorageLimit,
		GoPath:              goPath,
		ScenarioConcurrency: opts.ScenarioConcurrency,
		Adapters:            a.adapters,
		Policy:              native.Policy{Trusted: true, Warn: opts.Warn},
		onLocale:            opts.OnLocale,
		authorize: func(bound []gates.Gate) ([]native.Command, error) {
			commands, err := authorizeBound(bound)
			if err != nil {
				return nil, err
			}
			if toolErr != nil {
				return nil, fmt.Errorf("app: locate the Go toolchain: %w", toolErr)
			}
			return commands, nil
		},
	}, progress)
}
