package app

import (
	"context"
	"errors"
	"fmt"
	"os"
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
				return fmt.Errorf("app: gate %q: %w", gate.Name, err)
			}
			// Gate commands run as absolute host programs: a relative
			// resolution would be denied by the policy during the baseline
			// instead of failing here with the gate's name.
			if !filepath.IsAbs(path) {
				return fmt.Errorf("app: gate %q: executable %q is not an absolute host path", gate.Name, gate.Executable)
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

// ScanOptions carries the caller decisions for one local scan. Source is
// the caller-assembled project selection: the source package's policy is
// supplied by the trusted caller, and scan's documented selection lives
// with the CLI that owns it. Parent is a trusted temporary directory
// outside the source; Warn receives the localized native-execution
// warning.
type ScanOptions struct {
	Path       string
	ConfigFile string
	Target     string
	Locale     string
	Timeout    time.Duration
	Parent     string
	Source     engine.SourceProvider
	Warn       func(string) error
}

// Scan runs one local assessment end to end: read and validate the
// configuration, authorize its gate commands, then run the engine natively
// with the production adapter set. Every failure travels in the returned
// result; configuration failures carry a *config.Diagnostic, preparation
// failures an explicit error, and neither contains project secrets or tool
// output.
func (a *App) Scan(ctx context.Context, opts ScanOptions, progress engine.Publisher) engine.Result {
	cfg, err := ReadScanConfig(opts)
	if err != nil {
		return engine.Result{State: domain.StateFailed, Err: err}
	}
	commands, err := a.AuthorizeGates(cfg)
	if err != nil {
		return engine.Result{State: domain.StateFailed, Err: err}
	}
	if opts.Source == nil {
		return engine.Result{State: domain.StateFailed, Err: errors.New("app: scan source is missing")}
	}
	return a.runScan(ctx, opts, commands, progress)
}

// runScan assembles the native run after the configuration and its gate
// commands validated.
func (a *App) runScan(
	ctx context.Context,
	opts ScanOptions,
	commands []native.Command,
	progress engine.Publisher,
) engine.Result {
	goPath, err := native.Resolve("go")
	if err != nil {
		return engine.Result{State: domain.StateFailed, Err: fmt.Errorf("app: locate the Go toolchain: %w", err)}
	}
	assessment := engine.Assessment{
		TargetID: opts.Target,
		Project: &engine.Project{
			ConfigFile: opts.ConfigFile,
			Locale:     opts.Locale,
			Limits:     config.Limits{Timeout: opts.Timeout},
		},
	}
	return a.RunNative(ctx, assessment, opts.Source, NativeOptions{
		Parent:   opts.Parent,
		GoPath:   goPath,
		Adapters: a.adapters,
		Policy:   native.Policy{Trusted: true, Commands: commands, Warn: opts.Warn},
	}, progress)
}

// ReadScanConfig loads the explicit configuration file or the project
// root's default document with the same strict rules the engine applies.
// The caller uses it for locale resolution and early diagnostics.
func ReadScanConfig(opts ScanOptions) (*config.Config, error) {
	if opts.ConfigFile != "" {
		cfg, err := config.Load(opts.ConfigFile, nil)
		if err != nil {
			return nil, err
		}
		return &cfg, nil
	}
	data, err := os.ReadFile(filepath.Join(opts.Path, config.DefaultFile))
	if err != nil {
		return nil, &config.Diagnostic{Field: config.DefaultFile, Reason: "file"}
	}
	cfg, err := config.Read(strings.NewReader(string(data)))
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}
