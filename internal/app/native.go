package app

import (
	"context"
	"path/filepath"
	"slices"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/execution/native"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/golang"
	"github.com/unstablehumans/gateproof/internal/workspace"
)

// NativeOptions are host decisions. Parent is a trusted temporary directory
// outside the source. GoPath authorizes the module's fixed tool operations.
type NativeOptions struct {
	Parent, GoPath string
	Policy         native.Policy
	Adapters       *gates.Registry
}

// RunNative builds a fresh execution boundary for one configured assessment.
// The non-executing App and its injected ports remain reusable.
func (a *App) RunNative(ctx context.Context, assessment engine.Assessment, src engine.SourceProvider, options NativeOptions, progress engine.Publisher) engine.Result {
	var sourceRoot string
	if local, ok := src.(interface{ LocalRoot() string }); ok {
		sourceRoot = local.LocalRoot()
	}
	policy := options.Policy
	policy.Commands = slices.Clone(policy.Commands)
	for _, args := range [][]string{golang.VersionArgs(), golang.CheckArgs(false), golang.CheckArgs(true)} {
		policy.Commands = append(policy.Commands, native.Command{Program: "go", Path: options.GoPath, Arguments: args, Internal: true})
	}
	executor := &native.Executor{PrepareHome: golang.PrepareHome, Policy: policy, Translator: a.translator}
	var modules []language.Module
	for _, id := range a.languages.Supported() {
		mod, err := a.languages.Get(id)
		if err != nil {
			return engine.Result{State: domain.StateFailed, Err: err}
		}
		if _, ok := mod.(golang.Module); ok {
			mod = golang.Module{Tools: golang.NativeTools{Executor: executor}}
		}
		modules = append(modules, mod)
	}
	run := *a
	registry, err := language.NewRegistry(modules...)
	if err != nil {
		return engine.Result{State: domain.StateFailed, Err: err}
	}
	run.languages = registry
	manager, root, err := workspace.NewAssessment(options.Parent, sourceRoot)
	if err != nil {
		return engine.Result{State: domain.StateFailed, Err: err}
	}
	executor.Workspaces = manager
	executor.Scratch = root
	runner := gates.Runner{Executor: executor, Adapters: options.Adapters}
	if options.GoPath != "" {
		// The composition exposes the Go toolchain directory on gate
		// PATHs from its own host knowledge, never from the ambient
		// environment.
		runner.ToolPath = []string{filepath.Dir(options.GoPath)}
	}
	ports := run.EnginePorts(src, manager, runner, progress)
	ports.Adapters = options.Adapters
	ports.ConfigureExecution = func(locale string, timeout time.Duration, output int64) {
		executor.Locale, executor.Timeout, executor.OutputBytes = locale, timeout, output
	}
	if assessment.Project == nil {
		assessment.Project = &engine.Project{}
	}
	return engine.Run(ctx, assessment, ports)
}
