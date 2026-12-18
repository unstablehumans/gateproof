package golang_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/execution/native"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/golang"
	"github.com/unstablehumans/gateproof/internal/storage"
	copies "github.com/unstablehumans/gateproof/internal/workspace"
)

type executorFunc func(context.Context, execution.Request) execution.Outcome

func (f executorFunc) Run(ctx context.Context, req execution.Request) execution.Outcome {
	return f(ctx, req)
}

func TestNativeToolsVersion(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": "module example.org/p\n\ngo 1.24\ntoolchain go1.25.0\n"})
	target := language.Target{Path: "", Metadata: map[string]string{"go": "1.24", "toolchain": "go1.25.0"}}
	tests := []struct {
		name string
		out  execution.Outcome
		want string
		bad  bool
	}{
		{name: "compatible", out: execution.Outcome{Stdout: "go version go1.26.2 darwin/arm64\n"}, want: "go1.26.2"},
		{name: "too old", out: execution.Outcome{Stdout: "go version go1.23.9 linux/amd64\n"}, bad: true},
		{name: "malformed", out: execution.Outcome{Stdout: "tool says hello"}, bad: true},
		{name: "missing", out: execution.Outcome{Err: execution.ErrStart}, bad: true},
		{name: "timeout", out: execution.Outcome{Err: execution.ErrTimeout}, bad: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := 0
			p := golang.NativeTools{Executor: executorFunc(func(_ context.Context, req execution.Request) execution.Outcome {
				called++
				if req.Program != "go" || strings.Join(req.Arguments, " ") != "version" || req.Scope != "." || !req.Internal {
					t.Fatalf("unexpected invocation: %+v", req)
				}
				if req.Env["GOTOOLCHAIN"] != "auto" || req.Env["GOENV"] != "off" || req.Env["GOWORK"] != "off" || req.Env["GOPROXY"] != "https://proxy.golang.org" || req.Env["GOSUMDB"] != "sum.golang.org" {
					t.Fatalf("unsafe Go environment: %#v", req.Env)
				}
				return tt.out
			})}
			got, err := p.Version(t.Context(), w, target)
			if (err != nil) != tt.bad || got != tt.want || called != 1 {
				t.Fatalf("Version() = %q, %v; calls=%d", got, err, called)
			}
		})
	}
}

func TestNativeToolsVersionPreservesExecutionErrors(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": "module example.org/p\n\ngo 1.24\n"})
	want := errors.Join(execution.ErrTimeout, errors.New("fixture"))
	p := golang.NativeTools{Executor: executorFunc(func(context.Context, execution.Request) execution.Outcome {
		return execution.Outcome{Err: want}
	})}
	_, err := p.Version(t.Context(), w, language.Target{Metadata: map[string]string{"go": "1.24"}})
	if !errors.Is(err, execution.ErrTimeout) {
		t.Fatal(err)
	}
}

// internalEnvironment is the exact internal Go request environment for the
// fixture proxy and caches.
func internalEnvironment() map[string]string {
	return map[string]string{
		"GOTOOLCHAIN": "auto",
		"GOPROXY":     "https://fixture.invalid",
		"GOSUMDB":     "sum.golang.org",
		"GOENV":       "off",
		"GOWORK":      "off",
		"GOMODCACHE":  "fixture-mod",
		"GOCACHE":     "fixture-build",
	}
}

func TestNativeToolsEnvironment(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": "module example.org/env\n\ngo 1.24\n"})
	target := language.Target{Path: "", Metadata: map[string]string{"go": "1.24"}}
	injected := internalEnvironment()
	for _, op := range []struct {
		name string
		run  func(golang.NativeTools) error
	}{
		{"version", func(p golang.NativeTools) error {
			_, err := p.Version(t.Context(), w, target)
			return err
		}},
		{"check", func(p golang.NativeTools) error {
			_, err := p.Check(t.Context(), w, target)
			return err
		}},
		{"download", func(p golang.NativeTools) error {
			return p.Download(t.Context(), w, target)
		}},
	} {
		t.Run(op.name, func(t *testing.T) {
			var captured map[string]string
			p := golang.NativeTools{
				Proxy: injected["GOPROXY"], ModCache: injected["GOMODCACHE"], BuildCache: injected["GOCACHE"],
				Executor: executorFunc(func(_ context.Context, req execution.Request) execution.Outcome {
					captured = req.Env
					if slices.Equal(req.Arguments, golang.VersionArgs()) {
						return execution.Outcome{Stdout: "go version go1.26.2 linux/amd64\n"}
					}
					return execution.Outcome{}
				}),
			}
			if err := op.run(p); err != nil {
				t.Fatal(err)
			}
			if !maps.Equal(captured, injected) {
				t.Fatalf("internal environment = %#v, want %#v", captured, injected)
			}
		})
	}
}

func TestNativeToolsDownload(t *testing.T) {
	interrupted := errors.Join(execution.ErrTimeout, errors.New("fixture"))
	for _, tc := range []struct {
		name      string
		vendored  bool
		out       execution.Outcome
		interrupt bool
		failed    bool
		calls     int
	}{
		{name: "resolved", calls: 1},
		{name: "vendored module needs no download", vendored: true},
		{name: "exit status fails without raw output", out: execution.Outcome{ExitCode: 1, Stderr: "go: example.org/missing@v1.0.0: 410 Gone"}, failed: true, calls: 1},
		{name: "interrupted", out: execution.Outcome{Err: interrupted}, interrupt: true, calls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"sub/go.mod": "module example.org/sub\n\ngo 1.24\n"}
			if tc.vendored {
				files["sub/vendor/modules.txt"] = "# example.org/lib v1.0.0\n"
			}
			w := workspace(t, files)
			env := internalEnvironment()
			calls := 0
			p := golang.NativeTools{
				Proxy: env["GOPROXY"], ModCache: env["GOMODCACHE"], BuildCache: env["GOCACHE"],
				Executor: executorFunc(func(_ context.Context, req execution.Request) execution.Outcome {
					calls++
					if req.Program != "go" || !slices.Equal(req.Arguments, golang.DownloadArgs()) || req.Scope != "sub" || req.Workspace != w || !req.Internal {
						t.Fatalf("unexpected invocation: %+v", req)
					}
					if !maps.Equal(req.Env, env) {
						t.Fatalf("unsafe Go environment: %#v", req.Env)
					}
					return tc.out
				}),
			}
			err := p.Download(t.Context(), w, language.Target{Path: "sub"})
			switch {
			case tc.interrupt:
				if !errors.Is(err, execution.ErrTimeout) {
					t.Fatalf("Download() error = %v, want the interruption", err)
				}
			case tc.failed:
				if err == nil || !strings.Contains(err.Error(), "dependency preparation failed") ||
					strings.Contains(err.Error(), "410 Gone") || strings.Contains(err.Error(), "example.org/missing") {
					t.Fatalf("Download() error = %v, want an explicit failure without raw output", err)
				}
			default:
				if err != nil {
					t.Fatalf("Download() = %v", err)
				}
			}
			if calls != tc.calls {
				t.Fatalf("go invoked %d times, want %d", calls, tc.calls)
			}
		})
	}
}

func TestNativeToolsDownloadUnavailable(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": "module example.org/p\n\ngo 1.24\n"})
	if err := (golang.NativeTools{}).Download(t.Context(), w, language.Target{}); !errors.Is(err, golang.ErrUnavailable) {
		t.Fatalf("Download() without an executor = %v, want ErrUnavailable", err)
	}
}

func TestNativeToolsDownloadCancelled(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": "module example.org/p\n\ngo 1.24\n"})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	called := false
	p := golang.NativeTools{Executor: executorFunc(func(context.Context, execution.Request) execution.Outcome {
		called = true
		return execution.Outcome{}
	})}
	if err := p.Download(ctx, w, language.Target{}); !errors.Is(err, context.Canceled) || called {
		t.Fatalf("Download() on a cancelled context = %v (go invoked: %t)", err, called)
	}
}

func TestNativeToolsDownloadRejectsEscapingReplacements(t *testing.T) {
	for _, tc := range []struct {
		name, manifest string
		want           error
	}{
		{"absolute replacement", "replace example.org/lib => /etc\n", language.ErrEscapesWorkspace},
		{"escaping replacement", "replace example.org/lib => ../outside\n", language.ErrEscapesWorkspace},
		{"missing manifest", "\x00missing", errors.New("golang: cannot read selected module manifest")},
		{"invalid manifest", "this is not a module\n", errors.New("golang: invalid selected module manifest")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{}
			if tc.manifest != "\x00missing" {
				files["go.mod"] = "module example.org/p\n\ngo 1.24\n" + tc.manifest
			}
			w := workspace(t, files)
			called := false
			p := golang.NativeTools{Executor: executorFunc(func(context.Context, execution.Request) execution.Outcome {
				called = true
				return execution.Outcome{}
			})}
			err := p.Download(t.Context(), w, language.Target{})
			if err == nil || err.Error() != tc.want.Error() || called {
				t.Fatalf("Download() = %v (go invoked: %t), want %v before invoking go", err, called, tc.want)
			}
		})
	}
}

func TestNativeToolsDownloadVendorModeFollowsTheGoDirective(t *testing.T) {
	for _, tc := range []struct {
		name, directive string
		calls           int
	}{
		{"go 1.14 and later use vendor mode", "go 1.14", 0},
		{"go 1.13 ignores the vendor directory", "go 1.13", 1},
		{"no go directive ignores the vendor directory", "", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := workspace(t, map[string]string{
				"go.mod":             "module example.org/p\n\n" + tc.directive + "\nrequire example.org/lib v1.0.0\n",
				"vendor/modules.txt": "# example.org/lib v1.0.0\n",
			})
			calls := 0
			p := golang.NativeTools{Executor: executorFunc(func(context.Context, execution.Request) execution.Outcome {
				calls++
				return execution.Outcome{}
			})}
			if err := p.Download(t.Context(), w, language.Target{}); err != nil || calls != tc.calls {
				t.Fatalf("Download() = %v with %d go invocations, want %d", err, calls, tc.calls)
			}
		})
	}
}

func TestNativeToolsGateEnvironment(t *testing.T) {
	offline := map[string]string{"GOPROXY": "off", "GOTOOLCHAIN": "auto", "GOENV": "off", "GOWORK": "off"}
	for _, tc := range []struct {
		name, mod, build string
		want             map[string]string
	}{
		{"both caches", "/synthetic/mod", "/synthetic/build", maps.Clone(offline)},
		{"no module cache", "", "/synthetic/build", nil},
		{"no build cache", "/synthetic/mod", "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.want != nil {
				tc.want["GOMODCACHE"], tc.want["GOCACHE"] = tc.mod, tc.build
			}
			p := golang.NativeTools{Proxy: "https://proxy.example", ModCache: tc.mod, BuildCache: tc.build}
			got := p.GateEnvironment()
			if !maps.Equal(got, tc.want) {
				t.Fatalf("GateEnvironment() = %#v, want %#v", got, tc.want)
			}
			if got != nil {
				got["GOPROXY"] = "mutated"
				if p.GateEnvironment()["GOPROXY"] != "off" {
					t.Fatal("GateEnvironment() returned a shared map")
				}
			}
		})
	}
}

func TestNativeToolsDefaultEnvironment(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": "module example.org/def\n\ngo 1.24\n"})
	var captured map[string]string
	p := golang.NativeTools{Executor: executorFunc(func(_ context.Context, req execution.Request) execution.Outcome {
		captured = req.Env
		return execution.Outcome{Stdout: "go version go1.26.2 linux/amd64\n"}
	})}
	if _, err := p.Version(t.Context(), w, language.Target{Metadata: map[string]string{"go": "1.24"}}); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"GOTOOLCHAIN": "auto",
		"GOPROXY":     "https://proxy.golang.org",
		"GOSUMDB":     "sum.golang.org",
		"GOENV":       "off",
		"GOWORK":      "off",
	}
	if !maps.Equal(captured, want) {
		t.Fatalf("default internal environment = %#v, want %#v", captured, want)
	}
}

func TestNativeToolsVersionFailuresNameVersions(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": "module example.org/f\n\ngo 1.24\n"})
	tests := []struct {
		name      string
		out       execution.Outcome
		target    language.Target
		fragments []string
		banned    []string
	}{
		{
			name:      "resolved below the requirement",
			out:       execution.Outcome{Stdout: "go version go1.23.9 linux/amd64\n"},
			target:    language.Target{Metadata: map[string]string{"go": "1.24"}},
			fragments: []string{"go1.23.9", "go1.24"},
		},
		{
			name:      "toolchain unavailable",
			out:       execution.Outcome{ExitCode: 1, Stderr: "go: download go1.24 for linux/amd64: toolchain not available\n"},
			target:    language.Target{Metadata: map[string]string{"go": "1.24"}},
			fragments: []string{"go1.24", "status 1"},
			banned:    []string{"toolchain not available", "download go1.24"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := golang.NativeTools{Proxy: "off", Executor: executorFunc(func(context.Context, execution.Request) execution.Outcome {
				return tt.out
			})}
			_, err := p.Version(t.Context(), w, tt.target)
			if err == nil {
				t.Fatal("Version() succeeded, want an explicit failure")
			}
			for _, fragment := range tt.fragments {
				if !strings.Contains(err.Error(), fragment) {
					t.Errorf("error %q misses %q", err, fragment)
				}
			}
			for _, banned := range tt.banned {
				if strings.Contains(err.Error(), banned) {
					t.Errorf("error %q leaks raw tool output %q", err, banned)
				}
			}
		})
	}
}

func localGoExecutor(t *testing.T, privateRoot string, files map[string]string) (*language.Workspace, execution.Executor) {
	t.Helper()
	manager, err := copies.New(privateRoot, "")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	policy := native.Policy{Trusted: true, Warn: func(string) error { return nil }}
	for _, args := range [][]string{golang.CheckArgs(false), golang.CheckArgs(true), golang.DownloadArgs()} {
		policy.Commands = append(policy.Commands, native.Command{Program: "go", Path: goPath, Arguments: args, Internal: true})
	}
	t.Cleanup(func() {
		entries, err := os.ReadDir(privateRoot)
		if err != nil || len(entries) != 0 {
			t.Errorf("temporary files remain: %v %v", entries, err)
		}
	})
	budget, err := storage.New(privateRoot, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	manager.Bind(budget)
	data := make(map[string][]byte, len(files))
	for k, v := range files {
		data[k] = []byte(v)
	}
	w, err := manager.Create(t.Context(), data)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := manager.Close(); err != nil {
			t.Error(err)
		}
	})
	return w, &native.Executor{PrepareHome: golang.PrepareHome, Policy: policy, Translator: tr, Scratch: privateRoot, Workspaces: manager, Timeout: 2 * time.Minute, OutputBytes: 1 << 20}
}

func TestGoDependencyInputsFailClosed(t *testing.T) {
	for _, fixture := range []struct {
		name, manifest string
		badVendor      bool
	}{
		{"absolute", "replace example.org/local => /outside", false},
		{"empty replacement", "replace example.org/local => ./missing", false},
		{"file as vendor", "", true},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			files := map[string]string{"go.mod": "module example.org/mod\n\ngo 1.24\n" + fixture.manifest + "\n"}
			if fixture.badVendor {
				files["vendor"] = "file"
			}
			w := workspace(t, files)
			tool := golang.NativeTools{Executor: executorFunc(func(context.Context, execution.Request) execution.Outcome {
				t.Fatal("started compiler with unsafe inputs")
				return execution.Outcome{}
			})}
			if _, err := tool.Check(t.Context(), w, language.Target{}); err == nil {
				t.Fatal("accepted invalid inputs")
			}
		})
	}
}

func TestNativeToolsUsesVendorTree(t *testing.T) {
	root := t.TempDir()
	w, nativeExec := localGoExecutor(t, root, map[string]string{
		"go.mod":                            "module example.org/vendorfixture\n\ngo 1.24\n\nrequire example.org/local v1.0.0\n",
		"api/lib.go":                        "package fixture\nimport \"example.org/local\"\nvar _ = local.Value\n",
		"vendor/modules.txt":                "# example.org/local v1.0.0\n## explicit; go 1.24\nexample.org/local\n",
		"vendor/example.org/local/local.go": "package local\nfunc Value() int { return 1 }\n",
	})
	p := golang.NativeTools{Executor: nativeExec, Proxy: "off"}
	for _, target := range []language.Target{{}, {Path: "api", Metadata: map[string]string{"project_root": "."}}} {
		if issues, err := p.Check(t.Context(), w, target); err != nil || len(issues) != 0 {
			t.Fatalf("vendored Check(%q) = %#v, %v", target.Path, issues, err)
		}
	}
}

func TestNativeToolsRejectsEscapingLocalReplacementBeforeExecution(t *testing.T) {
	w := workspace(t, map[string]string{
		"nested/go.mod": "module example.org/nested\n\ngo 1.24\n\nreplace example.org/local => ../../outside\n",
	})
	called := false
	p := golang.NativeTools{Executor: executorFunc(func(context.Context, execution.Request) execution.Outcome {
		called = true
		return execution.Outcome{}
	})}
	_, err := p.Check(t.Context(), w, language.Target{Path: "nested"})
	if !errors.Is(err, language.ErrEscapesWorkspace) || called {
		t.Fatalf("Check() error = %v, executor called = %v", err, called)
	}
}

func TestNativeToolsMissingDependencyFailsOffline(t *testing.T) {
	root := t.TempDir()
	w, nativeExec := localGoExecutor(t, root, map[string]string{
		"go.mod": "module example.org/offline\n\ngo 1.24\n\nrequire example.org/unavailable v1.0.0\n",
		"lib.go": "package offline\nimport _ \"example.org/unavailable\"\n",
	})
	p := golang.NativeTools{Executor: nativeExec, Proxy: "off"}
	_, err := p.Check(t.Context(), w, language.Target{})
	if err == nil || !strings.Contains(err.Error(), "unclassified diagnostics") && !strings.Contains(err.Error(), "reliable diagnostics") {
		t.Fatalf("Check() error = %v", err)
	}
	if strings.Contains(err.Error(), "example.org/unavailable") {
		t.Fatalf("error leaked raw dependency output: %v", err)
	}
}

func TestNativeToolsSkipsFetchProgressDiagnostics(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": "module example.org/fetch\n\ngo 1.24\n", "lib.go": "package fetch\n"})
	tests := []struct {
		name    string
		out     execution.Outcome
		wantLen int
	}{
		{
			name: "successful fetch progress only",
			out: execution.Outcome{
				Stderr: "go: downloading go1.26.0 (linux/amd64)\ngo: downloading golang.org/x/mod v0.43.0\n",
			},
		},
		{
			name: "fetch progress alongside a diagnostic",
			out: execution.Outcome{
				ExitCode: 1,
				Stderr:   "go: downloading golang.org/x/mod v0.43.0\n./lib.go:3:2: undefined: marker\n",
			},
			wantLen: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := golang.NativeTools{Executor: executorFunc(func(context.Context, execution.Request) execution.Outcome {
				return tt.out
			})}
			issues, err := p.Check(t.Context(), w, language.Target{})
			if err != nil {
				t.Fatal(err)
			}
			if len(issues) != tt.wantLen {
				t.Fatalf("Check() issues = %#v, want %d", issues, tt.wantLen)
			}
		})
	}
}

func TestNativeToolsDiagnosticsMapToWorkspaceAndMutation(t *testing.T) {
	const moduleDir = "services/api"
	const added = moduleDir + "/injected/added.go"
	const existing = moduleDir + "/existing_test.go"
	files := map[string]string{
		moduleDir + "/go.mod": "module example.org/api\n\ngo 1.24\n",
		added:                 "package api\n",
		existing:              "package api\n",
	}
	want := []language.ValidationIssue{
		{File: added, Message: "undefined: addedMarker", InMutationFiles: true},
		{File: existing, Message: "undefined: existingMarker"},
	}

	for _, tc := range []struct {
		name, addedName, existingName string
		rejected                      bool
	}{
		{name: "module relative", addedName: "./injected/added.go", existingName: "./existing_test.go"},
		{name: "issued absolute root", addedName: "{issued}/" + added, existingName: "{issued}/" + existing},
		{name: "foreign generation", addedName: "{restored}/" + added, rejected: true},
		{name: "lookalike prefix", addedName: "{issued}-sibling/" + added, rejected: true},
		{name: "above workspace", addedName: "../../../" + added, rejected: true},
		{name: "relative traversal", addedName: "injected/../injected/added.go", rejected: true},
		{name: "parent traversal", addedName: "{issued}/" + moduleDir + "/injected/../injected/added.go", rejected: true},
		{name: "dot component", addedName: "{issued}/./" + added, rejected: true},
		{name: "empty component", addedName: "{issued}//" + added, rejected: true},
		{name: "missing file", addedName: "{issued}/" + moduleDir + "/missing.go", rejected: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first := workspace(t, files)
			issued := first.Root()
			w, publish := language.ScopedWorkspace(first)
			restored := workspace(t, files)
			paths := strings.NewReplacer("{issued}", issued, "{restored}", restored.Root())
			p := golang.NativeTools{Executor: executorFunc(func(_ context.Context, req execution.Request) execution.Outcome {
				if req.Workspace != w || req.Scope != moduleDir || !slices.Equal(req.Arguments, golang.CheckArgs(false)) {
					t.Fatalf("unexpected invocation: %+v", req)
				}
				output := fmt.Sprintf("# example.org/api\n%s:3:2: undefined: addedMarker\n", paths.Replace(filepath.FromSlash(tc.addedName)))
				if tc.existingName != "" {
					output += fmt.Sprintf("%s:7:1: undefined: existingMarker\n", paths.Replace(filepath.FromSlash(tc.existingName)))
				}

				// Simulate disposing of the command generation and publishing the
				// restored input before Check parses stdout.
				if err := os.RemoveAll(issued); err != nil {
					t.Fatal(err)
				}
				publish(restored)
				return execution.Outcome{ExitCode: 1, Stdout: output, Stderr: "FAIL\texample.org/api [build failed]\nFAIL\n"}
			})}
			module := golang.Module{Tools: p}
			result, err := module.ValidateMutation(t.Context(), w, language.Target{Path: moduleDir}, language.Mutation{
				Files: []string{added}, DefectCheck: func(fs.FS) error { return nil },
			})
			if _, statErr := os.Stat(issued); !errors.Is(statErr, fs.ErrNotExist) {
				t.Fatalf("issued command directory still exists: %v", statErr)
			}
			if tc.rejected {
				if err == nil || result.Invalid || len(result.Issues) != 0 {
					t.Fatalf("ValidateMutation() = %#v, %v, want an unclassified failure", result, err)
				}
				if strings.Contains(err.Error(), issued) || strings.Contains(err.Error(), restored.Root()) {
					t.Fatalf("error exposed a private root: %v", err)
				}
				return
			}
			if err != nil || !result.DefectPresent || !result.Invalid || !slices.Equal(result.Issues, want) {
				t.Fatalf("ValidateMutation() = %#v, %v, want issues %#v", result, err, want)
			}
		})
	}
}

func TestNativeToolsRejectsUnclassifiedAndIncompleteDiagnostics(t *testing.T) {
	w := workspace(t, map[string]string{
		"go.mod": "module example.org/diagnostics\n\ngo 1.24\n",
		"bad.go": "package diagnostics\n", "subdir/file.go": "package other\n",
	})
	tests := []struct {
		name string
		out  execution.Outcome
		want error
	}{
		{name: "unclassified", out: execution.Outcome{ExitCode: 1, Stderr: "go: module lookup failed synthetic-output\n"}},
		{name: "mixed unknown failure", out: execution.Outcome{ExitCode: 1, Stderr: "bad.go:1:1: known\n? unrelated failure\n"}},
		{name: "non-file location", out: execution.Outcome{ExitCode: 1, Stderr: "subdir:1:1: unknown\n"}},
		{name: "unrelated setup failure", out: execution.Outcome{ExitCode: 1, Stderr: "bad.go:1:1: error\nFAIL\tother [setup failed]\n"}},
		{name: "bare failure", out: execution.Outcome{ExitCode: 1, Stdout: "FAIL\n"}},
		{name: "no diagnostics", out: execution.Outcome{ExitCode: 1}},
		{name: "overflow", out: execution.Outcome{Stdout: "bad.go:1:1: synthetic", Err: execution.ErrOverflow}, want: execution.ErrOverflow},
		{name: "cancelled", out: execution.Outcome{Err: context.Canceled}, want: context.Canceled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := golang.NativeTools{Executor: executorFunc(func(context.Context, execution.Request) execution.Outcome { return tt.out })}
			_, err := p.Check(t.Context(), w, language.Target{})
			if err == nil || tt.want != nil && !errors.Is(err, tt.want) {
				t.Fatalf("Check() error = %v", err)
			}
			if strings.Contains(err.Error(), "synthetic-output") || strings.Contains(err.Error(), "module lookup") {
				t.Fatalf("error leaked raw tool output: %v", err)
			}
		})
	}
}

func TestServiceNativeScopes(t *testing.T) {
	target := language.Target{Path: "tools/cmd", Metadata: map[string]string{"project_root": "tools"}}
	const mod = "module example.org/tool\ngo 1.24\n"
	files := map[string]string{
		"go.mod":            "module example.org/root\ngo 1.99\n",
		"tools/go.mod":      mod + "replace example.org/shared => ../shared\n",
		"shared/go.mod":     "module example.org/shared\n",
		"tools/cmd/test.go": "package cmd",
	}
	var calls []string
	p := golang.NativeTools{Executor: executorFunc(func(_ context.Context, req execution.Request) execution.Outcome {
		calls = append(calls, req.Scope+" "+strings.Join(req.Arguments, " "))
		return execution.Outcome{Stdout: "go version go1.24.0 linux/amd64"}
	})}
	w := workspace(t, files)
	if _, err := p.Version(t.Context(), w, target); err != nil {
		t.Error(err)
	}
	if err := p.Download(t.Context(), w, target); err != nil {
		t.Error(err)
	}
	if !slices.Equal(calls, []string{"tools version", "tools mod download"}) {
		t.Errorf("calls = %v", calls)
	}

	files["tools/vendor/modules.txt"] = ""
	w = workspace(t, files)
	calls = nil
	if err := p.Download(t.Context(), w, target); err != nil || len(calls) != 0 {
		t.Fatalf("vendored download = %v, %v", err, calls)
	}
	p.Executor = executorFunc(func(_ context.Context, req execution.Request) execution.Outcome {
		if req.Scope != "tools/cmd" || !slices.Equal(req.Arguments, golang.CheckArgs(true)) {
			t.Fatalf("unexpected check: %+v", req)
		}
		return execution.Outcome{ExitCode: 1, Stderr: "./test.go:1:1: bad\n" + filepath.Join(w.Root(), "tools/cmd/test.go") + ":1:1: bad"}
	})
	if issues, err := p.Check(t.Context(), w, target); err != nil || len(issues) != 2 || issues[0].File != "tools/cmd/test.go" || issues[1].File != issues[0].File {
		t.Fatalf("issues = %v, %v", issues, err)
	}

	files["tools/go.mod"] = mod + "replace example.org/shared => ../../shared\n"
	w = workspace(t, files)
	p.Executor = executorFunc(func(context.Context, execution.Request) execution.Outcome {
		t.Fatal("executed with escaping replacement")
		return execution.Outcome{}
	})
	if err := p.Download(t.Context(), w, target); !errors.Is(err, language.ErrEscapesWorkspace) {
		t.Error(err)
	}
	if _, err := p.Check(t.Context(), w, target); !errors.Is(err, language.ErrEscapesWorkspace) {
		t.Error(err)
	}
}
