package golang

import (
	"context"
	"errors"
	"fmt"
	"go/version"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/language"
)

// NativeTools runs bounded, internal Go toolchain operations through the
// assessment's supervised executor.
type NativeTools struct {
	Executor execution.Executor
	// Proxy pins the module proxy serving toolchain and dependency fetches;
	// empty selects DefaultProxy. The value comes from the trusted caller,
	// never from project input.
	Proxy string
	// ModCache and BuildCache redirect the Go module and build caches to
	// caller-resolved persistent locations; empty leaves Go's per-invocation
	// scratch defaults.
	ModCache   string
	BuildCache string
}

// DefaultProxy is the pinned public module proxy for toolchain and
// dependency fetches: one official host, checksum-verified artifacts, no
// direct or VCS fallback.
const DefaultProxy = "https://proxy.golang.org"

var versionPattern = regexp.MustCompile(`^go version go(\d+)\.(\d+)(?:\.(\d+))?(?:\s|$)`)
var diagnosticPattern = regexp.MustCompile(`^(.+):(\d+):(\d+): (.+)$`)

func (n NativeTools) Version(ctx context.Context, w *language.Workspace, target language.Target) (string, error) {
	if n.Executor == nil {
		return "", ErrUnavailable
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	out := n.Executor.Run(ctx, execution.Request{
		Program: "go", Arguments: VersionArgs(), Scope: target.ProjectRoot(),
		Workspace: w, Internal: true, Env: n.goEnvironment(),
	})
	if out.Err != nil {
		return "", fmt.Errorf("golang: version probe failed: %w", out.Err)
	}
	required := target.Metadata["go"]
	if required == "" {
		var err error
		required, err = requiredGoVersion(w, target)
		if err != nil {
			return "", ErrUnavailable
		}
	}
	if out.ExitCode != 0 {
		if required != "" {
			return "", fmt.Errorf("golang: toolchain for required go%s is unavailable (version probe exited with status %d)",
				strings.TrimPrefix(required, "go"), out.ExitCode)
		}
		return "", fmt.Errorf("golang: version probe exited with status %d", out.ExitCode)
	}
	match := versionPattern.FindStringSubmatch(strings.TrimSpace(out.Stdout))
	if match == nil {
		return "", fmt.Errorf("golang: unrecognized toolchain version")
	}
	installed := match[1] + "." + match[2]
	if match[3] != "" {
		installed += "." + match[3]
	}
	if required != "" && lessGoVersion(installed, required) {
		return "", fmt.Errorf("golang: resolved toolchain go%s is below the required go%s",
			strings.TrimPrefix(installed, "go"), strings.TrimPrefix(required, "go"))
	}
	return "go" + installed, nil
}

func (n NativeTools) Check(ctx context.Context, w *language.Workspace, target language.Target) ([]language.ValidationIssue, error) {
	if n.Executor == nil {
		return nil, ErrUnavailable
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	moduleDir := target.ProjectRoot()
	modName := path.Join(moduleDir, "go.mod")

	data, err := w.ReadFile(modName)
	if err != nil {
		return nil, fmt.Errorf("golang: cannot read selected module manifest")
	}
	parsed, err := modfile.Parse(modName, data, nil)
	if err != nil {
		return nil, fmt.Errorf("golang: invalid selected module manifest")
	}
	if err := validateReplacements(w, moduleDir, parsed); err != nil {
		return nil, err
	}

	vendored, err := vendorDirectory(w, moduleDir)
	if err != nil {
		return nil, err
	}
	args := CheckArgs(vendored)
	env := n.goEnvironment()
	// Run can replace the workspace directory before returning. Retain the
	// issued path only as a lexical prefix for this invocation's diagnostics.
	issuedRoot := w.Root()
	out := n.Executor.Run(ctx, execution.Request{
		Program: "go", Arguments: args, Scope: targetScope(target), Workspace: w,
		Internal: true, Env: env,
	})
	if out.Err != nil {
		return nil, fmt.Errorf("golang: mutation check interrupted: %w", out.Err)
	}
	issues, parseErr := parseDiagnostics(w, issuedRoot, targetScope(target), out.Stdout+"\n"+out.Stderr)
	if parseErr != nil {
		return nil, parseErr
	}
	if out.ExitCode != 0 && len(issues) == 0 {
		return nil, fmt.Errorf("golang: mutation check failed without reliable diagnostics")
	}
	if out.ExitCode == 0 && len(issues) > 0 {
		return nil, fmt.Errorf("golang: successful mutation check returned diagnostics")
	}
	return issues, nil
}

// vendorDirectory reports whether the selected module vendors its
// dependencies. A vendor path that exists but is not a directory is invalid.
func vendorDirectory(w *language.Workspace, moduleDir string) (bool, error) {
	info, err := w.Lstat(path.Join(moduleDir, "vendor"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) || err == nil && !info.IsDir() {
		return false, fmt.Errorf("golang: invalid vendor directory")
	}
	return err == nil, nil
}

// gateVendorMode reports whether gate commands use the selected module's
// vendor directory: the directory exists and the manifest's go directive is
// at least 1.14, the version from which the go command defaults to vendor
// mode. Older directives leave gates in module mode, which needs downloads.
func gateVendorMode(w *language.Workspace, moduleDir string, f *modfile.File) (bool, error) {
	vendored, err := vendorDirectory(w, moduleDir)
	if err != nil || !vendored {
		return false, err
	}
	if f.Go == nil || !version.IsValid("go"+f.Go.Version) {
		return false, nil
	}
	return version.Compare("go"+f.Go.Version, "go1.14") >= 0, nil
}

// Download resolves the selected module's dependencies into the host
// module cache before any gate runs. It downloads only: nothing is built
// and no project test runs. A module whose gates use vendor mode needs no
// download.
func (n NativeTools) Download(ctx context.Context, w *language.Workspace, target language.Target) error {
	if n.Executor == nil {
		return ErrUnavailable
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	moduleDir := target.ProjectRoot()
	modName := path.Join(moduleDir, "go.mod")
	data, err := w.ReadFile(modName)
	if err != nil {
		return fmt.Errorf("golang: cannot read selected module manifest")
	}
	parsed, err := modfile.Parse(modName, data, nil)
	if err != nil {
		return fmt.Errorf("golang: invalid selected module manifest")
	}
	// Gate commands receive the manifest as written, so reject escaping
	// local replacements before the go command dereferences them.
	if err := validateReplacements(w, moduleDir, parsed); err != nil {
		return err
	}
	vendored, err := gateVendorMode(w, moduleDir, parsed)
	if err != nil {
		return err
	}
	if vendored {
		return nil
	}
	out := n.Executor.Run(ctx, execution.Request{
		Program: "go", Arguments: DownloadArgs(), Scope: moduleDir, Workspace: w,
		Internal: true, Env: n.goEnvironment(),
	})
	if out.Err != nil {
		return fmt.Errorf("golang: dependency preparation failed: %w", out.Err)
	}
	if out.ExitCode != 0 {
		return fmt.Errorf("golang: dependency preparation failed (exit status %d)", out.ExitCode)
	}
	return nil
}

// goEnvironment builds the internal Go operation environment: the go
// command selects its own toolchain (GOTOOLCHAIN=auto) and may fetch
// toolchains and dependencies from the pinned proxy, while user Go
// configuration and workspace discovery stay disabled.
func (n NativeTools) goEnvironment() map[string]string {
	proxy := n.Proxy
	if proxy == "" {
		proxy = DefaultProxy
	}
	env := map[string]string{
		"GOTOOLCHAIN": "auto", "GOPROXY": proxy, "GOSUMDB": "sum.golang.org",
		"GOENV": "off", "GOWORK": "off",
	}
	if n.ModCache != "" {
		env["GOMODCACHE"] = n.ModCache
	}
	if n.BuildCache != "" {
		env["GOCACHE"] = n.BuildCache
	}
	return env
}

// GateEnvironment returns the environment gate commands receive from the
// trusted composition: the caller-resolved host caches with dependency and
// toolchain fetching disabled, so gates run against prepared dependencies
// without network access. It returns nil unless both caches are configured;
// gates are never put offline without a cache to read.
func (n NativeTools) GateEnvironment() map[string]string {
	if n.ModCache == "" || n.BuildCache == "" {
		return nil
	}
	return map[string]string{
		"GOMODCACHE": n.ModCache, "GOCACHE": n.BuildCache,
		"GOPROXY": "off", "GOTOOLCHAIN": "auto", "GOENV": "off", "GOWORK": "off",
	}
}

// VersionArgs returns the fixed arguments used for the trusted local probe.
func VersionArgs() []string { return []string{"version"} }

// CheckArgs returns the fixed arguments used to compile package and test sources.
func CheckArgs(vendor bool) []string {
	mode := "-mod=readonly"
	if vendor {
		mode = "-mod=vendor"
	}
	return []string{"test", mode, "-c", "-vet=off", "-o", os.DevNull, "./..."}
}

// DownloadArgs returns the fixed arguments used to resolve the selected
// module's dependencies into the host module cache.
func DownloadArgs() []string { return []string{"mod", "download"} }

// HostGoCaches resolves the host's persistent Go cache locations from the
// trusted caller's environment, falling back to Go's standard defaults:
// GOMODCACHE, else the first GOPATH entry's pkg/mod (default $HOME/go);
// GOCACHE, else the user cache directory's go-build.
func HostGoCaches() (modCache, buildCache string, err error) {
	if modCache = os.Getenv("GOMODCACHE"); modCache == "" {
		gopath := os.Getenv("GOPATH")
		if gopath == "" {
			home, homeErr := os.UserHomeDir()
			if homeErr != nil {
				return "", "", fmt.Errorf("golang: resolve default module cache: %w", homeErr)
			}
			gopath = filepath.Join(home, "go")
		}
		modCache = filepath.Join(filepath.SplitList(gopath)[0], "pkg", "mod")
	}
	if buildCache = os.Getenv("GOCACHE"); buildCache == "" {
		dir, cacheErr := os.UserCacheDir()
		if cacheErr != nil {
			return "", "", fmt.Errorf("golang: resolve default build cache: %w", cacheErr)
		}
		buildCache = filepath.Join(dir, "go-build")
	}
	return modCache, buildCache, nil
}

func requiredGoVersion(w *language.Workspace, target language.Target) (string, error) {
	name := path.Join(target.ProjectRoot(), "go.mod")
	data, err := w.ReadFile(name)
	if err != nil {
		return "", err
	}
	f, err := modfile.Parse(name, data, nil)
	if err != nil || f.Go == nil {
		return "", err
	}
	return f.Go.Version, nil
}

func lessGoVersion(installed, required string) bool {
	installed = strings.TrimPrefix(installed, "go")
	required = strings.TrimPrefix(required, "go")
	return !version.IsValid("go"+installed) || !version.IsValid("go"+required) ||
		version.Compare("go"+installed, "go"+required) < 0
}

func validateReplacements(w *language.Workspace, moduleDir string, f *modfile.File) error {
	for _, replacement := range f.Replace {
		newPath := replacement.New.Path
		if replacement.New.Version != "" || newPath == "" {
			continue
		}
		if path.IsAbs(newPath) || strings.ContainsAny(newPath, "\\:") {
			return language.ErrEscapesWorkspace
		}

		local := path.Clean(path.Join(moduleDir, newPath))
		if local == ".." || strings.HasPrefix(local, "../") {
			return language.ErrEscapesWorkspace
		}
		if info, err := fs.Stat(w.FS(), local); err != nil || !info.IsDir() {
			return fmt.Errorf("golang: local replacement is unavailable")
		}
	}
	return nil
}

func parseDiagnostics(w *language.Workspace, issuedRoot, commandDir, output string) ([]language.ValidationIssue, error) {
	var issues []language.ValidationIssue
	buildFailed := false
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		line = strings.TrimSpace(line)
		// go test -c can append a standalone FAIL after the package summary.
		// Check still requires at least one classified compiler diagnostic.
		if strings.HasPrefix(line, "FAIL\t") && strings.HasSuffix(line, " [build failed]") {
			buildFailed = true
			continue
		}
		if line == "" || (line == "FAIL" && buildFailed) || strings.HasPrefix(line, "# ") || (strings.HasPrefix(line, "?") && strings.HasSuffix(line, "[no test files]")) {
			continue
		}
		// Toolchain and module fetch progress from the pinned proxy is benign
		// and must never be classified as a compile diagnostic.
		if strings.HasPrefix(line, "go: downloading ") {
			continue
		}
		match := diagnosticPattern.FindStringSubmatch(line)
		if match == nil {
			return nil, fmt.Errorf("golang: mutation check returned unclassified diagnostics")
		}
		full, err := diagnosticPath(issuedRoot, commandDir, match[1])
		if err != nil {
			return nil, err
		}
		if _, err := w.Resolve(full); err != nil {
			return nil, language.ErrEscapesWorkspace
		}
		if info, err := w.Lstat(full); err != nil || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("golang: diagnostic file is unavailable")
		}
		issues = append(issues, language.ValidationIssue{File: full, Message: match[4]})
	}
	return issues, nil
}

func diagnosticPath(issuedRoot, commandDir, name string) (string, error) {
	if filepath.IsAbs(name) || path.IsAbs(name) {
		prefix := strings.TrimSuffix(issuedRoot, string(filepath.Separator)) + string(filepath.Separator)
		suffix, ok := strings.CutPrefix(name, prefix)
		full := filepath.ToSlash(suffix)
		// Check the suffix before any path cleaning can hide traversal or
		// ambiguous spellings. The suffix is already repository-relative.
		if !ok || suffix != filepath.FromSlash(full) || full == "." || !domain.ValidPath(full) {
			return "", language.ErrEscapesWorkspace
		}
		return full, nil
	}
	// Shared imports can be above the service. Only consume leading parent
	// components while still inside the captured project. Keep the remaining
	// suffix strict so cleaning never masks embedded traversal.
	for strings.HasPrefix(name, "../") {
		if commandDir == "." {
			return "", language.ErrEscapesWorkspace
		}
		commandDir = path.Dir(commandDir)
		name = strings.TrimPrefix(name, "../")
	}
	name = strings.TrimPrefix(name, "./")
	if !domain.ValidPath(name) || name == "." || filepath.VolumeName(name) != "" {
		return "", language.ErrEscapesWorkspace
	}
	full := path.Join(commandDir, name)
	if full == ".." || strings.HasPrefix(full, "../") {
		return "", language.ErrEscapesWorkspace
	}
	return full, nil
}

func targetScope(target language.Target) string {
	if target.Path == "" {
		return "."
	}
	return target.Path
}

// PrepareHome disables background Go telemetry in an invocation's fresh
// private home. A detached telemetry child could recreate deleted scratch
// directories after a short command such as the version probe.
func PrepareHome(home string) error {
	configDir := ".config"
	if runtime.GOOS == "darwin" {
		configDir = "Library/Application Support"
	}
	dir := filepath.Join(home, configDir, "go", "telemetry")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "mode"), []byte("off\n"), 0600)
}

// Directory names for private, assessment-owned Go caches under the Web work root.
const (
	PrivateModuleDir = "mod"
	PrivateBuildDir  = "build"
)
