package backend

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/source"
	"github.com/unstablehumans/gateproof/internal/storage"
)

func TestSessionTransport(t *testing.T) {
	for _, tc := range []struct {
		host        string
		tls, secure bool
	}{
		{"127.0.0.1:8800", false, false}, {"127.0.0.1:8800", true, true},
		{"example.test:8800", false, true}, {"127.0.0.1.example.test:8800", false, true},
		{"127.0.0.1:0", false, true}, {"127.0.0.1:08800", false, true},
	} {
		t.Run(tc.host, func(t *testing.T) {
			origin := "http://" + tc.host
			s := New(Options{Origin: origin, TTL: time.Minute})
			defer s.Close()
			var grant *http.Cookie
			for _, method := range []string{"POST", "DELETE"} {
				r := httptest.NewRequest(method, origin+"/api/v1/session", nil)
				if tc.tls {
					r.TLS = &tls.ConnectionState{}
				}
				r.Header.Set("X-Forwarded-Proto", "http")
				r.Header.Set("X-Forwarded-Host", "127.0.0.1:8800")
				r.Header.Set("Origin", origin)
				r.Header.Set("X-GateProof-Request", "1")
				if grant != nil {
					r.AddCookie(grant)
				}
				w := httptest.NewRecorder()
				s.ServeHTTP(w, r)
				cookies := w.Result().Cookies()
				if len(cookies) != 1 {
					t.Fatal(method, w.Code)
				}
				c := cookies[0]
				if c.Secure != tc.secure || c.Path != "/" || c.Domain != "" ||
					!c.HttpOnly || c.SameSite != http.SameSiteStrictMode ||
					c.Name != "gateproof_session" || (c.MaxAge < 0) != (method == "DELETE") {
					t.Errorf("unexpected %s cookie attributes", method)
				}
				grant = c
			}
		})
	}
}

func TestNoPageAliasesForAmbiguousOrNonGitHubSources(t *testing.T) {
	for _, page := range []string{
		"https://git.example.test/owner/project",
		"https://github.com:443/owner/project",
		"https://github.com/owner/project/tree/main",
		"https://github.com/owner/project.git",
		"https://github.com/owner/project.GIT",
		"https://github.com/owner/..",
		"https://github.com/owner/.",
		"https://github.com/-owner/project",
		"https://github.com/owner-/project",
		"https://github.com/own--er/project",
	} {
		t.Run(page, func(t *testing.T) {
			s := New(Options{Repositories: []source.Repository{{URL: page + ".git"}},
				Open: func(context.Context, source.Repository, string) (domain.Session, error) {
					t.Fatal("unexpected capture")
					return nil, source.ErrUnsafe
				},
			})
			defer s.Close()
			if _, fail := s.review(t.Context(), setup{URL: page}, "", true, false, &Job{}); fail != denied {
				t.Fatal("expected policy denial")
			}
		})
	}
}

func TestGitHubLookup(t *testing.T) {
	const page = "https://github.com/owner/project"
	clone := source.Repository{URL: page + ".git", User: "reader", Password: "synthetic"}
	exact := source.Repository{URL: page}
	calls := 0
	var got source.Repository
	s := New(Options{Root: t.TempDir(), Repositories: []source.Repository{clone}, Open: func(_ context.Context, r source.Repository, _ string) (domain.Session, error) {
		calls++
		got = r
		return nil, source.ErrUnsafe
	}})
	defer s.Close()
	inspect := func(url string) { _, _ = s.review(t.Context(), setup{URL: url}, "", true, false, &Job{}) }
	for _, u := range []string{
		page + "/other", page + "//", page + "?x", page + "#junk", page + ".git/", page + ".git.git",
		"https://github.com/owner/project2", "https://github.com/other/project",
		"https://github.com:443/owner/project", "https://github.com.evil.test/owner/project",
		"https://x@github.com/owner/project", "https://github.com/owner/%70roject",
		"https://github.com/owner/../project", "http://github.com/owner/project",
	} {
		inspect(u)
	}
	if calls != 0 {
		t.Fatal("unapproved acquisition")
	}
	for _, u := range []string{page, page + "/", clone.URL} {
		calls = 0
		inspect(u)
		if calls != 1 || got != clone {
			t.Errorf("wrong acquisition for %q", u)
		}
	}
	s.o.Repositories = append(s.o.Repositories, exact)
	inspect(page)
	if got != exact {
		t.Fatal("exact match lost precedence")
	}
}

func TestRejectedInspectionCleansPrivateParent(t *testing.T) {
	root := t.TempDir()
	const url = "https://git.example.test/team/sample.git"
	s := New(Options{Root: root, Repositories: []source.Repository{{URL: url}},
		Open: func(context.Context, source.Repository, string) (domain.Session, error) {
			entries, err := os.ReadDir(root)
			if err != nil || len(entries) != 1 || !entries[0].IsDir() {
				t.Fatalf("acquisition has no private parent: %v %v", entries, err)
			}
			if err := os.WriteFile(filepath.Join(root, entries[0].Name(), "partial"), []byte("synthetic"), 0600); err != nil {
				t.Fatal(err)
			}
			return nil, source.ErrUnsafe
		},
	})
	defer s.Close()
	if _, fail := s.review(t.Context(), setup{URL: url}, "", true, false, &Job{}); fail != denied {
		t.Fatal(fail)
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatalf("inspection left storage: %v %v", entries, err)
	}
}

func TestInspectionBudgetsBeforeDiscovery(t *testing.T) {
	const url = "https://git.example.test/team/sample.git"
	for _, limit := range []int64{storage.Margin, storage.Margin + (1 << 20)} {
		root := t.TempDir()
		opened := false
		s := New(Options{Root: root, StorageLimit: limit, Repositories: []source.Repository{{URL: url}}, Open: func(ctx context.Context, _ source.Repository, _ string) (domain.Session, error) {
			opened = true
			if b := storage.From(ctx); b == nil || b.Ceiling() != limit {
				t.Fatalf("missing trusted budget %v", b)
			}
			return domain.Prepared{Snapshot: domain.Snapshot{Revision: "synthetic", Files: map[string][]byte{"go.mod": []byte("module example.test/fixture")}}}, nil
		}})
		_, fail := s.review(t.Context(), setup{URL: url}, "", true, false, &Job{})
		s.Close()
		if fail != unavailable || opened != (limit > storage.Margin) {
			t.Fatalf("limit %d opened=%v failure=%v", limit, opened, fail)
		}
		if entries, err := os.ReadDir(root); err != nil || len(entries) > 0 {
			t.Fatal(entries, err)
		}
	}
}
