package native

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/language"
)

func helperRequest(t *testing.T, args ...string) (*Executor, execution.Request) {
	t.Helper()
	root := t.TempDir()
	w, err := language.OpenWorkspace(root)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	argv := append([]string{"-test.run=^TestCommandHelper$", "--"}, args...)
	c := Command{Program: "helper", Path: bin, Arguments: argv, Version: "v1"}
	e := &Executor{Scratch: t.TempDir(), Policy: Policy{Trusted: true, Warn: func(string) error { return nil }, Commands: []Command{c}}, Translator: tr}
	return e, execution.Request{Program: "helper", Arguments: slices.Clone(argv), Workspace: w, Scope: ".", Timeout: 10 * time.Second, OutputBytes: 4096}
}

func TestCommandHelper(t *testing.T) {
	if len(os.Args) < 4 || os.Args[2] != "--" {
		return
	}
	if os.Args[3] == "fd" {
		if _, err := os.Stat("/dev/fd/9"); err == nil {
			os.Exit(23)
		}
		os.Exit(0)
	}
	if os.Args[3] != "env" {
		return
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	input, err := io.ReadAll(os.Stdin)
	if err != nil || len(input) != 0 {
		t.Fatal("stdin inherited")
	}
	for _, key := range []string{"TEST_SECRET", "SSH_AUTH_SOCK", "GIT_CONFIG", "GITHUB_TOKEN"} {
		if _, ok := os.LookupEnv(key); ok {
			t.Fatal("leaked environment")
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(append([]string{cwd, os.Getenv("PATH"), os.Getenv("HOME"), os.TempDir()}, os.Args[4:]...)); err != nil {
		t.Fatal(err)
	}
	os.Exit(0)
}

func TestCommandToolPathExtendsSearchPath(t *testing.T) {
	extra := t.TempDir()
	e, r := helperRequest(t, "env")
	r.ToolPath = []string{extra}
	if err := r.Workspace.WriteFile("helper", []byte("shadow"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd, err := command(context.Background(), r, e.Policy.Commands[0], e.Scratch)
	if err != nil {
		t.Fatal(err)
	}
	b, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	pathEnv := got[1]
	tool, err := filepath.EvalSymlinks(e.Policy.Commands[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(filepath.SplitList(pathEnv), []string{filepath.Dir(tool), extra}) {
		t.Fatalf("PATH = %q, want the tool directory first", pathEnv)
	}
	if !strings.Contains(pathEnv, extra) {
		t.Errorf("PATH = %q, want the composition tool directory %q", pathEnv, extra)
	}
}

func TestCommandRejectsRelativeToolPath(t *testing.T) {
	e, r := helperRequest(t, "env")
	r.ToolPath = []string{"relative"}
	if _, err := command(context.Background(), r, e.Policy.Commands[0], e.Scratch); !errors.Is(err, execution.ErrDenied) {
		t.Fatalf("command error = %v, want ErrDenied", err)
	}
}

func TestLiteralCommand(t *testing.T) {
	e, r := helperRequest(t, "env", "", "a b", "$HOME", "*", ";")
	r.Scope = "nested"
	if err := r.Workspace.WriteFile("nested/helper", []byte("shadow"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", r.Workspace.Root())
	t.Setenv("TEST_SECRET", "synthetic")
	t.Setenv("SSH_AUTH_SOCK", "private")
	cmd, err := command(context.Background(), r, e.Policy.Commands[0], e.Scratch)
	if err != nil {
		t.Fatal(err)
	}
	if len(cmd.ExtraFiles) != 0 || cmd.Stdin != nil {
		t.Fatal("inherited handles")
	}
	b, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	cwd, err := filepath.EvalSymlinks(filepath.Join(r.Workspace.Root(), r.Scope))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 9 || got[0] != cwd || got[1] == r.Workspace.Root() || got[2] != filepath.Join(e.Scratch, "home") || got[3] != filepath.Join(e.Scratch, "tmp") || !slices.Equal(got[4:], r.Arguments[3:]) {
		t.Fatalf("helper returned %q", got)
	}
}

func TestCommandBoundaries(t *testing.T) {
	e, r := helperRequest(t)
	if err := os.Symlink(t.TempDir(), filepath.Join(r.Workspace.Root(), "link")); err != nil {
		t.Fatal(err)
	}
	for _, scope := range []string{"../x", "missing", "link", "/", "link/x"} {
		r.Scope = scope
		if _, err := command(t.Context(), r, e.Policy.Commands[0], t.TempDir()); err == nil {
			t.Fatalf("accepted %q", scope)
		}
	}
	r.Scope = "."
	c := e.Policy.Commands[0]
	if err := r.Workspace.WriteFile("helper", nil, 0700); err != nil {
		t.Fatal(err)
	}
	c.Path = filepath.Join(r.Workspace.Root(), "helper")
	if _, err := command(t.Context(), r, c, t.TempDir()); err == nil {
		t.Fatal("workspace tool")
	}
}
