//go:build integration && (darwin || linux)

package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/unstablehumans/gateproof/internal/backend"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/source"
)

func privateGit(t *testing.T, repo source.Repository) (*httptest.Server, string) {
	t.Helper()
	return privateGitWithPayload(t, repo, 0)
}

func privateGitWithPayload(t *testing.T, repo source.Repository, size int64) (*httptest.Server, string) {
	t.Helper()
	return gitWithFiles(t, repo, size, map[string]string{"go.mod": "module example.test/private\n\ngo 1.24\n", "sample.go": "package sample\n"})
}

func gitWithFiles(t *testing.T, repo source.Repository, size int64, files map[string]string) (*httptest.Server, string) {
	t.Helper()
	dir := t.TempDir()
	git := func(cmd *exec.Cmd) *exec.Cmd {
		cmd.Dir = dir
		cmd.Env = []string{"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "HOME=" + dir, "PATH=/usr/bin:/bin"}
		return cmd
	}
	run := func(cmd *exec.Cmd) string {
		data, err := git(cmd).CombinedOutput()
		if err != nil {
			t.Fatalf("git: %v %s", err, data)
		}
		return strings.TrimSpace(string(data))
	}
	run(exec.CommandContext(t.Context(), "git", "init", "--template=", "--initial-branch=main"))
	for name, data := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if size > 0 {
		f, err := os.Create(filepath.Join(dir, "synthetic.dat"))
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Truncate(size); err != nil {
			_ = f.Close()
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	run(exec.CommandContext(t.Context(), "git", "add", "."))
	run(exec.CommandContext(t.Context(), "git", "-c", "user.name=fixture", "-c", "user.email=fixture@example.test", "commit", "-m", "fixture"))
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, password, ok := r.BasicAuth()
		if ok != (repo.User != "") || user != repo.User || password != repo.Password {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var cmd *exec.Cmd
		switch r.Method + " " + r.URL.RequestURI() {
		case "GET /team/private.git/info/refs?service=git-upload-pack":
			cmd = git(exec.CommandContext(r.Context(), "git", "upload-pack", "--stateless-rpc", "--advertise-refs", "."))
			_, _ = io.WriteString(w, "001e# service=git-upload-pack\n0000")
		case "POST /team/private.git/git-upload-pack":
			cmd = git(exec.CommandContext(r.Context(), "git", "upload-pack", "--stateless-rpc", "."))
		default:
			w.WriteHeader(http.StatusForbidden)
			return
		}

		cmd.Stdin = http.MaxBytesReader(w, r.Body, 4096)
		cmd.Stdout = w
		if err := cmd.Run(); err != nil && r.Context().Err() == nil {
			t.Error(err)
		}
	}))
	t.Cleanup(ts.Close)
	return ts, run(exec.CommandContext(t.Context(), "git", "rev-parse", "HEAD"))
}

func TestLiveWeb(t *testing.T) {
	if os.Getenv("GATEPROOF_TEST_LIVE") != "1" {
		t.Skip("requires reviewed source, connected Git, built SPA and Playwright")
	}
	private := source.Repository{URL: source.FixtureURL, User: "reader", Password: "synthetic-read-only"}
	ts, revision := privateGit(t, private)
	if _, err := source.CaptureFixture(t.Context(), ts, source.Repository{URL: private.URL}, revision); err == nil {
		t.Fatal("missing authentication accepted")
	}
	acquire := func(ctx context.Context, repo source.Repository, ref string) (domain.Session, error) {
		if repo.URL == private.URL {
			return source.OpenFixture(ctx, ts, repo, ref)
		}
		return openSource(ctx, repo, ref)
	}
	regular := liveService(t, private, acquire, 900, 86400)
	short := liveService(t, private, acquire, 5, 60)
	cmd := exec.CommandContext(t.Context(), "pnpm", "exec", "playwright", "test", "--config", "live.config.ts")
	cmd.Dir = "../../web"
	cmd.Env = append(os.Environ(), "GATEPROOF_LIVE_ORIGIN="+regular, "GATEPROOF_EXPIRING_ORIGIN="+short, "GATEPROOF_PRIVATE_REVISION="+revision)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Error(err)
	}
}
func liveService(t *testing.T, private source.Repository, acquire func(context.Context, source.Repository, string) (domain.Session, error), ttl, retention int) string {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	assets, err := filepath.Abs("../../web/dist")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	p := policy{Address: listener.Addr().String(), Go: goPath, Assets: assets, Workers: 1, Pending: 2, ScenarioWorkers: 1, SessionSeconds: ttl, ReportRetentionSeconds: retention,
		Repositories: []source.Repository{private, {URL: "https://github.com/unstablehumans/gateproof.git"}},
		Commands:     []backend.Command{{Program: "go", Path: goPath, Arguments: []string{"vet", "./..."}}}}
	server, api, err := service(p, root, acquire)
	if err != nil {
		t.Fatal(err)
	}
	var leaked atomic.Bool
	handler := server.Handler
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w = &observedResponse{ResponseWriter: w, marker: private.Password, leaked: &leaked}
		}
		handler.ServeHTTP(w, r)
	})
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	t.Cleanup(func() {
		_ = server.Close()
		if e := <-done; e != http.ErrServerClosed {
			t.Error(e)
		}
		api.Close()
		if leaked.Load() {
			t.Error("private Git marker present in API response")
		}
		if files, err := os.ReadDir(root); err != nil || len(files) != 0 {
			t.Fatal("runner workspace not released", err, files)
		}
	})
	return "http://" + p.Address

}

func TestObservePrivateResponses(t *testing.T) {
	var leaked atomic.Bool
	out := httptest.NewRecorder()
	w := &observedResponse{ResponseWriter: out, marker: "synthetic-marker", leaked: &leaked}
	_, _ = w.Write([]byte("event synthetic-"))
	if leaked.Load() {
		t.Fatal("false positive")
	}
	_, _ = w.Write([]byte("marker"))
	if !leaked.Load() || out.Body.String() != "event synthetic-marker" {
		t.Fatal("missed split marker or modified response")
	}
}

// Observe JSON and SSE writes without replacing the API or buffering the stream.
type observedResponse struct {
	http.ResponseWriter
	marker, tail string
	leaked       *atomic.Bool
}

func (w *observedResponse) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *observedResponse) Write(p []byte) (int, error) {
	data := w.tail + string(p)
	if strings.Contains(data, w.marker) {
		w.leaked.Store(true)
	}
	w.tail = strings.Clone(data[max(0, len(data)-len(w.marker)+1):])
	return w.ResponseWriter.Write(p)
}
