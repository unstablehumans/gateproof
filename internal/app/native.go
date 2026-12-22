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
	"github.com/unstablehumans/gateproof/internal/storage"
	"github.com/unstablehumans/gateproof/internal/usage"
	"github.com/unstablehumans/gateproof/internal/workspace"
)

// PrivateCaches is the shared directory layout for the Web runner and its observer.
func PrivateCaches() usage.Caches {
	return usage.Caches{Dependency: golang.PrivateModuleDir, Build: golang.PrivateBuildDir}
}

// NativeOptions are host decisions. Parent is a trusted temporary directory
// outside the source. GoPath authorizes the module's fixed tool operations.
// GoProxy, GoModCache and GoBuildCache override the module fetch proxy and
// the persistent Go cache locations used by internal Go operations; empty
// selects the pinned proxy and the caller-resolved host caches.
// ScenarioConcurrency bounds how many scenarios the engine executes at
// once; it is a trusted host input and zero runs scenarios sequentially.
// They are trusted caller input, never repository configuration.
type NativeOptions struct {
	authorize           func([]gates.Gate) ([]native.Command, error)
	onLocale            func(string)
	Parent, GoPath      string
	GoProxy             string
	GoModCache          string
	GoBuildCache        string
	ScenarioConcurrency int
	StorageLimit        int64
	Policy              native.Policy
	Adapters            *gates.Registry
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
	for _, args := range [][]string{golang.VersionArgs(), golang.CheckArgs(false), golang.CheckArgs(true), golang.DownloadArgs()} {
		policy.Commands = append(policy.Commands, native.Command{Program: "go", Path: options.GoPath, Arguments: args, Internal: true})
	}
	executor := &native.Executor{PrepareHome: golang.PrepareHome, Policy: policy, Translator: a.translator}
	modCache, buildCache := options.GoModCache, options.GoBuildCache
	if modCache == "" || buildCache == "" {
		resolvedMod, resolvedBuild, err := golang.HostGoCaches()
		if err != nil {
			return engine.Result{State: domain.StateFailed, Err: err}
		}
		if modCache == "" {
			modCache = resolvedMod
		}
		if buildCache == "" {
			buildCache = resolvedBuild
		}
	}
	if sourceRoot != "" {
		for _, dir := range []string{modCache, buildCache} {
			if err := workspace.CheckCache(sourceRoot, dir); err != nil {
				return engine.Result{State: domain.StateFailed, Err: err}
			}
		}
	}
	tools := golang.NativeTools{Executor: executor, Proxy: options.GoProxy, ModCache: modCache, BuildCache: buildCache}
	// Gate commands run against the same contained host caches with
	// dependency fetching disabled, so only internal operations fetch.
	executor.GateEnvironment = tools.GateEnvironment()
	var modules []language.Module
	for _, id := range a.languages.Supported() {
		mod, err := a.languages.Get(id)
		if err != nil {
			return engine.Result{State: domain.StateFailed, Err: err}
		}
		if _, ok := mod.(golang.Module); ok {
			mod = golang.Module{Tools: tools}
		}
		modules = append(modules, mod)
	}
	run := *a
	registry, err := language.NewRegistry(modules...)
	if err != nil {
		return engine.Result{State: domain.StateFailed, Err: err}
	}
	run.languages = registry
	budget := storage.From(ctx)
	if budget == nil {
		budget, err = storage.New(options.Parent, max(1, options.ScenarioConcurrency), options.StorageLimit)
		if err != nil {
			return engine.Result{State: domain.StateFailed, Err: err}
		}
	}
	ctx = storage.WithBudget(ctx, budget)
	manager, root, err := workspace.NewBoundAssessment(options.Parent, sourceRoot, budget)
	if err != nil {
		return engine.Result{State: domain.StateFailed, Err: err}
	}
	if scope := usage.From(ctx); scope != nil {
		defer scope.Directory(root, manager.ParentIdentity(), usage.AssessmentLayout())()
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
	ports.ScenarioConcurrency = options.ScenarioConcurrency
	if options.authorize != nil {
		ports.Authorize = func(bound []gates.Gate) error {
			commands, err := options.authorize(bound)
			if err == nil {
				executor.Policy.Commands = append(executor.Policy.Commands, commands...)
			}
			return err
		}
	}
	ports.ConfigureExecution = func(locale string, timeout time.Duration, output int64) {
		if options.onLocale != nil {
			options.onLocale(locale)
		}
		executor.Locale, executor.Timeout, executor.OutputBytes = locale, timeout, output
	}
	if assessment.Project == nil {
		assessment.Project = &engine.Project{}
	}
	return engine.Run(ctx, assessment, ports)
}
