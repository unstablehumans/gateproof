package app

import (
	"context"
	"errors"
	"fmt"

	"path/filepath"
	"slices"
	"strings"
	"time"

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

// AuthorizeGates approves the exact commands of every declared gate: each
// executable is resolved on the host and identical program and argument
// vectors are approved once. A missing executable is an error naming the
// gate. Target gates are approved too, because the engine selects the
// target only during preparation.
func (a *App) AuthorizeGates(cfg *config.Config) ([]native.Command, error) {
	commands := []native.Command{}
	seen := map[string]struct{}{}
	add := func(gateList []gates.Gate) error {
		for _, gate := range gateList {
			key := gate.Executable + "\x00" + strings.Join(gate.Arguments, "\x00")
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			path, err := native.Resolve(gate.Executable)
			if err != nil {
				return &GateError{gate.Name, filepath.Base(gate.Executable), err}
			}
			// Gate commands run as absolute host programs: a relative
			// resolution would be denied by the policy during the baseline
			// instead of failing here with the gate's name.
			if !filepath.IsAbs(path) {
				return &GateError{gate.Name, filepath.Base(gate.Executable), errors.New("relative program")}
			}
			commands = append(commands, native.Command{
				Program:   gate.Executable,
				Path:      path,
				Arguments: slices.Clone(gate.Arguments),
			})
		}
		return nil
	}
	if err := add(cfg.Gates); err != nil {
		return nil, err
	}
	for _, target := range cfg.Targets {
		if err := add(target.Gates); err != nil {
			return nil, err
		}
	}
	return commands, nil
}

// ScanOptions carries the caller decisions for one scan. Source is
// the caller-assembled project selection: the source package's policy is
// supplied by the trusted caller, and scan's documented selection lives
// with the CLI that owns it. Parent is a trusted temporary directory
// outside the source; Warn receives the localized native-execution
// warning.
type ScanOptions struct {
	Path       string
	Selection  *config.Selection
	Format     string
	OnLocale   func(string)
	ConfigFile string
	Target     string
	Locale     string
	Timeout    time.Duration
	Parent     string
	Source     engine.SourceProvider
	Warn       func(string) error
}

// Scan authorizes the bound commands from the same configuration as the engine.
func (a *App) Scan(ctx context.Context, opts ScanOptions, progress engine.Publisher) engine.Result {
	if opts.Source == nil {
		return engine.Result{State: domain.StateFailed, Err: errors.New("app: scan source is missing")}
	}
	goPath, err := native.Resolve("go")
	if err != nil {
		return engine.Result{State: domain.StateFailed, Err: fmt.Errorf("app: locate the Go toolchain: %w", err)}
	}
	assessment := engine.Assessment{
		TargetID: opts.Target,
		Project: &engine.Project{
			ConfigFile: opts.ConfigFile, Selection: opts.Selection, Format: opts.Format,
			Locale: opts.Locale,
			Limits: config.Limits{Timeout: opts.Timeout},
		},
	}
	return a.RunNative(ctx, assessment, opts.Source, NativeOptions{
		Parent:   opts.Parent,
		GoPath:   goPath,
		Adapters: a.adapters,
		Policy:   native.Policy{Trusted: true, Warn: opts.Warn},
		onLocale: opts.OnLocale,
		authorize: func(bound []gates.Gate) ([]native.Command, error) {
			return a.AuthorizeGates(&config.Config{Gates: bound})
		},
	}, progress)
}
