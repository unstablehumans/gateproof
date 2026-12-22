//go:build darwin || linux

// Command gpweb runs a trusted loopback service or one of its private children.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/backend"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/execution/lease"
	"github.com/unstablehumans/gateproof/internal/execution/native"
	"github.com/unstablehumans/gateproof/internal/source"
)

func main() {
	var err error
	switch {
	case len(os.Args) == 4 && os.Args[1] == "runner":
		var parentPID int
		parentPID, err = strconv.Atoi(os.Args[3])
		if err == nil && parentPID > 1 {
			err = work(os.Args[2], parentPID)
		} else {
			err = source.ErrUnsafe
		}
	case len(os.Args) > 2 && os.Args[1] == "guard":
		signal.Ignore(syscall.SIGPIPE)
		err = native.Guard()
	case len(os.Args) == 1:
		slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
		err = serve()
		if err != nil {
			slog.Error("service stopped", "reason", "check policy, private storage and loopback listener")
		}
	default:
		err = source.ErrUnsafe
	}
	if err != nil {
		os.Exit(1)
	}
}

type policy struct {
	Address, Go, Assets    string
	Repositories           []source.Repository
	Commands               []backend.Command
	Workers, Pending       int
	ReportRetentionSeconds int `json:"report_retention_seconds"`
	SessionSeconds         int `json:"session_seconds"`
	ScenarioWorkers        int `json:"scenario_workers"`
}

func executable(name string) bool {
	if !filepath.IsAbs(name) || strings.ContainsAny(name, ":\x00") {
		return false
	}
	info, err := os.Stat(name)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0
}
func readPolicy(input io.Reader) (policy, error) {
	p := policy{ReportRetentionSeconds: 86400, SessionSeconds: 1800, Workers: 1, Pending: 2, ScenarioWorkers: 1}
	if !backend.Decode(input, &p) {
		return policy{}, source.ErrUnsafe
	}
	addr, err := netip.ParseAddrPort(p.Address)
	if err != nil || addr.Addr().String() != "127.0.0.1" || addr.Port() == 0 || addr.String() != p.Address || !executable(p.Go) || p.ReportRetentionSeconds < 1 || p.ReportRetentionSeconds > 86400 || p.SessionSeconds < 1 || p.SessionSeconds > 86400 || p.Workers < 1 || p.Workers > 8 || p.Pending < 0 || p.Pending > 16 || p.ScenarioWorkers < 1 || p.ScenarioWorkers > 8 || len(p.Repositories) == 0 || len(p.Commands) == 0 {
		return policy{}, source.ErrUnsafe
	}
	seen := map[string]bool{}
	clone := regexp.MustCompile(`^https://[a-zA-Z0-9.-]+(:443)?/[a-zA-Z0-9._/-]+$`)
	for _, repo := range p.Repositories {
		if seen[repo.URL] || !clone.MatchString(repo.URL) || strings.HasSuffix(repo.URL, "/") || (source.Git{URL: repo.URL}).Validate() != nil || (repo.User == "") != (repo.Password == "") || strings.Contains(repo.User, ":") {
			return policy{}, source.ErrUnsafe
		}
		seen[repo.URL] = true
	}
	for i, c := range p.Commands {
		if c.Program == "" || filepath.Base(c.Program) != c.Program || !executable(c.Path) || c.Program == "go" && p.Go != c.Path {
			return policy{}, source.ErrUnsafe
		}
		for _, prev := range p.Commands[:i] {
			if prev.Program == c.Program && slices.Equal(prev.Arguments, c.Arguments) {
				return policy{}, source.ErrUnsafe
			}
		}
	}
	return p, nil
}
func openSource(ctx context.Context, repo source.Repository, ref string) (domain.Session, error) {
	g := source.Git{URL: repo.URL, Ref: ref, Policy: source.Policy{Include: func(string) bool { return true }}}
	return g.OpenAuthorized(ctx, repo)
}

func storage(port uint16) (string, *os.File, error) {
	root := filepath.Join(os.TempDir(), fmt.Sprintf("gateproof-web-%d-%d", os.Getuid(), port))
	if err := os.Mkdir(root, 0700); err != nil && !os.IsExist(err) {
		return "", nil, err
	}
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() || info.Mode().Perm() != 0700 || int(info.Sys().(*syscall.Stat_t).Uid) != os.Getuid() {
		return "", nil, source.ErrUnsafe
	}
	lock, err := lease.Own(root)
	if err != nil {
		return "", nil, err
	}
	entries, err := os.ReadDir(root)
	if err == nil {
		for _, e := range entries {
			if !e.IsDir() || !strings.HasPrefix(e.Name(), "job-") && !strings.HasPrefix(e.Name(), "assessment-") {
				err = source.ErrUnsafe
				break
			}
			if err = releaseOwned(filepath.Join(root, e.Name()), nil); err != nil {
				break
			}
		}
	}
	if err != nil {
		_ = lock.Close()
		return "", nil, err
	}
	return root, lock, nil
}
func serve() error {
	p, err := readPolicy(os.Stdin)
	if err != nil {
		return err
	}
	address, _ := netip.ParseAddrPort(p.Address)
	root, lock, err := storage(address.Port())
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()
	server, api, err := service(p, root, openSource)
	if err != nil {
		return err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err = <-done:
	case <-ctx.Done():
		err = server.Close()
		if e := <-done; !errors.Is(e, http.ErrServerClosed) {
			err = e
		}
	}
	api.Close()
	return err
}

func service(p policy, root string, open func(context.Context, source.Repository, string) (domain.Session, error)) (*http.Server, *backend.Server, error) {
	a, err := app.New()
	if err != nil {
		return nil, nil, err
	}
	api := backend.New(backend.Options{PrivateCaches: app.PrivateCaches(), Origin: "http://" + p.Address, Root: root, ReportRetention: time.Duration(p.ReportRetentionSeconds) * time.Second, TTL: time.Duration(p.SessionSeconds) * time.Second, Workers: p.Workers, Pending: p.Pending, ScenarioConcurrency: p.ScenarioWorkers, Repositories: p.Repositories, Commands: p.Commands, Translator: a.Translator(), Ports: a.EnginePorts(nil, nil, nil, engine.Publisher{}), Open: open, Run: runner(p.Go)})
	handler, err := application(p, api)
	if err != nil {
		api.Close()
		return nil, nil, err
	}
	server := &http.Server{Addr: p.Address, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 90 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	return server, api, nil
}
