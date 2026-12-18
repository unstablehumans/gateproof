package source

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
	selector "github.com/unstablehumans/gateproof/internal/source/selection"
)

func TestScopedLocal(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"lib/core/a", "lib/tmp/b", "library/c", "other/d", configName, "lib/.env"} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, sub := range []string{"lib/tmp", "library", "other"} {
		p := filepath.Join(dir, sub)
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(p, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(p, info.Mode().Perm()) })
	}
	for _, active := range []bool{false, true} {
		var trace []string
		local := Local{Dir: dir, Policy: Policy{Include: func(name string) bool { trace = append(trace, name); return true }}}
		s, err := local.Open(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if active {
			if _, _, err = s.ReadConfig(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
		snap, err := s.Capture(t.Context(), domain.Scope{Include: []string{"lib/core", "lib"}, Exclude: []string{"lib/tmp"}})
		if e := s.Close(); e != nil || err != nil {
			t.Fatal(e, err)
		}
		if !slices.Equal(trace, []string{"lib/core/a"}) {
			t.Fatal(trace)
		}
		want := []string{"lib/core/a"}
		if active {
			want = append([]string{configName}, want...)
		}
		var got []string
		for _, e := range snap.View.(*stage).entries {
			got = append(got, e.Name)
		}
		if !slices.Equal(got, want) {
			t.Fatal(got)
		}
		if err = snap.Close(); err != nil {
			t.Fatal(err)
		}
	}
	s, err := (Local{Dir: dir}).Open(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.Capture(t.Context(), domain.Scope{Include: []string{configName, "lib/core", "lib/.env"}})
	var missing *domain.MissingInput
	if !errors.As(err, &missing) || missing.Index != 1 {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestReviewContent(t *testing.T) {
	snap := domain.Snapshot{Revision: "same", Files: map[string][]byte{configName: []byte("yaml"), "a": []byte("v")}}
	scope := domain.Scope{Include: []string{"a"}}
	seen := map[[32]byte]bool{}
	check := func(explicit string) {
		d, err := Binding(t.Context(), snap, scope, explicit)
		if err != nil || seen[d] {
			t.Fatal("binding collision", err)
		}
		seen[d] = true
	}
	check("")
	check("yaml")
	check("yaml ")
	scope.Exclude = []string{"absent"}
	check("yaml")
	snap.Files["a"] = []byte("changed")
	check("yaml")
}

func TestSelectionOracle(t *testing.T) {
	names := []string{"lib", "Lib/a", "lib/core/a", "lib/tmp/b", "library/a", "library", "core", "a/b"}
	for _, include := range [][]string{nil, {"lib/core", "lib"}, {"lib", "lib/core"}, {"Lib", "a/b"}} {
		for _, exclude := range [][]string{nil, {"lib/tmp", "core"}, {"lib/core/a", "missing"}} {
			covers := func(list []string, name string) bool {
				return slices.ContainsFunc(list, func(root string) bool { return root == name || strings.HasPrefix(name, root+"/") })
			}
			s := selectPaths(domain.Scope{Include: include, Exclude: exclude}, false)
			var retained []entry
			for _, name := range names {
				want := (len(include) == 0 || covers(include, name)) && !covers(exclude, name)
				if s.allows(name, false) != want {
					t.Fatal(include, exclude, name)
				}
				if want {
					retained = append(retained, entry{Name: name})
				}
			}
			err := s.verify(retained)
			for i, root := range include {
				if !slices.ContainsFunc(retained, func(e entry) bool { return covers([]string{root}, e.Name) }) {
					var m *domain.MissingInput
					if !errors.As(err, &m) || m.Index != i {
						t.Fatal(root, err)
					}
					err = nil
					break
				}
			}
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestOnlyIncludePrefixesPermitDescent(t *testing.T) {
	s := selectPaths(domain.Scope{Include: []string{"service/main"}, Exclude: []string{"unrelated/tmp"}}, false)
	if s.allows("unrelated", true) || s.allows("service", false) || !s.allows("service", true) {
		t.Fatal("unselected prefix opened")
	}
}

func TestScopedFailuresReleaseBothProviders(t *testing.T) {
	for _, git := range []bool{false, true} {
		for _, cancelled := range []bool{false, true} {
			parent := t.TempDir()
			ctx := WithParent(t.Context(), parent)
			var provider interface {
				Open(context.Context) (domain.Session, error)
			} = Local{Dir: t.TempDir()}
			if git {
				g, _, _, _ := remoteFixture(t, "go.mod")
				provider = g
			}
			opened, err := provider.Open(ctx)
			if err != nil {
				t.Fatal(err)
			}
			s := opened.(*session)
			release := s.release
			s.release = func() error { return errors.Join(release(), ErrCleanup) }
			want := ErrRead
			if cancelled {
				want = context.Canceled
			}
			s.extract = func() (string, error) {
				if cancelled {
					s.cancel()
				}
				return "", s.stage.Add(s.ctx, "go.mod", &shortSource{t, chunk + 1, io.ErrUnexpectedEOF}, 2*chunk)
			}
			snap, err := s.Capture(ctx, domain.Scope{Include: []string{"go.mod"}})
			if !errors.Is(err, want) || snap.View != nil || !errors.Is(s.Close(), ErrCleanup) {
				t.Fatal(err, snap)
			}
			if entries, err := os.ReadDir(parent); err != nil || len(entries) != 0 {
				t.Fatal(entries, err)
			}
		}
	}
}

func TestFileCoverage(t *testing.T) {
	for _, tc := range []struct {
		scope domain.Scope
		want  bool
	}{
		{domain.Scope{}, true},
		{domain.Scope{Include: []string{"go.mod", "services"}}, true},
		{domain.Scope{Include: []string{"go.mod", "services/api"}}, false},
		{domain.Scope{Exclude: []string{"services/go.mod"}}, false},
		{domain.Scope{Exclude: []string{"services"}}, false},
	} {
		if selector.CoversFile(tc.scope)("services/go.mod") != tc.want {
			t.Error(tc.scope)
		}
	}
}
