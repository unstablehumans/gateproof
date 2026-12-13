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

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/language"
)

// NativeTools runs bounded, internal Go toolchain operations through the
// assessment's supervised executor.
type NativeTools struct {
	Executor execution.Executor
}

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
		Program: "go", Arguments: VersionArgs(), Scope: targetScope(target),
		Workspace: w, Internal: true, Env: goEnvironment(),
	})
	if out.Err != nil {
		return "", fmt.Errorf("golang: version probe failed: %w", out.Err)
	}
	if out.ExitCode != 0 {
		return "", fmt.Errorf("golang: version probe exited with status %d", out.ExitCode)
	}
	match := versionPattern.FindStringSubmatch(strings.TrimSpace(out.Stdout))
	if match == nil {
		return "", fmt.Errorf("golang: unrecognized local Go version")
	}
	installed := match[1] + "." + match[2]
	if match[3] != "" {
		installed += "." + match[3]
	}
	required := target.Metadata["go"]
	if required == "" {
		var err error
		required, err = requiredGoVersion(w, target)
		if err != nil {
			return "", ErrUnavailable
		}
	}
	if required != "" && lessGoVersion(installed, required) {
		return "", fmt.Errorf("golang: local Go version is below the target requirement")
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
	moduleDir := target.Path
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

	vendor := path.Join(moduleDir, "vendor")
	info, err := w.Lstat(vendor)
	if err != nil && !errors.Is(err, fs.ErrNotExist) || err == nil && !info.IsDir() {
		return nil, fmt.Errorf("golang: invalid vendor directory")
	}
	useVendor := err == nil
	args := CheckArgs(useVendor)
	env := goEnvironment()
	out := n.Executor.Run(ctx, execution.Request{
		Program: "go", Arguments: args, Scope: targetScope(target), Workspace: w,
		Internal: true, Env: env,
	})
	if out.Err != nil {
		return nil, fmt.Errorf("golang: mutation check interrupted: %w", out.Err)
	}
	issues, parseErr := parseDiagnostics(w, moduleDir, out.Stdout+"\n"+out.Stderr)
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

func goEnvironment() map[string]string {
	return map[string]string{
		"GOTOOLCHAIN": "local", "GOENV": "off", "GOWORK": "off",
		"GOPROXY": "off", "GOSUMDB": "off",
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

func requiredGoVersion(w *language.Workspace, target language.Target) (string, error) {
	name := path.Join(target.Path, "go.mod")
	if target.Path == "" {
		name = "go.mod"
	}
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

func parseDiagnostics(w *language.Workspace, moduleDir, output string) ([]language.ValidationIssue, error) {
	var issues []language.ValidationIssue
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "# ") || (strings.HasPrefix(line, "FAIL\t") && strings.HasSuffix(line, " [build failed]")) || (strings.HasPrefix(line, "?") && strings.HasSuffix(line, "[no test files]")) {
			continue
		}
		match := diagnosticPattern.FindStringSubmatch(line)
		if match == nil {
			return nil, fmt.Errorf("golang: mutation check returned unclassified diagnostics")
		}
		name := strings.TrimPrefix(match[1], "./")
		if path.IsAbs(name) {
			return nil, language.ErrEscapesWorkspace
		}
		full := path.Clean(path.Join(moduleDir, name))
		if full == ".." || strings.HasPrefix(full, "../") {
			return nil, language.ErrEscapesWorkspace
		}
		if _, err := w.Resolve(full); err != nil {
			return nil, fmt.Errorf("golang: diagnostic path is outside workspace: %w", err)
		}
		if info, err := w.Lstat(full); err != nil || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("golang: diagnostic file is unavailable")
		}
		issues = append(issues, language.ValidationIssue{File: full, Message: match[4]})
	}
	return issues, nil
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
