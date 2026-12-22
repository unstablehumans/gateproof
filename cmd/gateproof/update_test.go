package main

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/unstablehumans/gateproof/internal/i18n"
)

type fixtureTransport func(*http.Request) (*http.Response, error)

func (f fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(body string) *http.Response {
	return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestSelectRelease(t *testing.T) {
	releases := []githubRelease{
		{Tag: "v1.0.0-preview.10", Preview: true}, {Tag: "v1.0.0-preview.3", Preview: true},
		{Tag: "v0.9.9"}, {Tag: "v3.0.0", Draft: true}, {Tag: "v4.0.0", Preview: true}, {Tag: "v3.0.0-beta"}, {Tag: "v5.0"}, {Tag: "invalid"},
	}
	for _, tc := range []struct {
		current, pin string
		preview      bool
		want         string
		fail         bool
	}{
		{"v1.0.0-preview.2", "", false, "v1.0.0-preview.10", false},
		{"v0.9.9", "", false, "v0.9.9", false},
		{"v0.9.9", "", true, "v1.0.0-preview.10", false},
		{"v1.0.1", "v1.0.0-preview.3", false, "v1.0.0-preview.3", false},
		{"v1.0.1", "v0.9.9", false, "v0.9.9", false},
		{"v0.9.9", "v0.9.9", false, "v0.9.9", false},
		{"v1.0.1", "v3.0.0", false, "", true},
		{"v1.0.1", "v5.0", false, "", true},
		{"v0.9.9+local", "", false, "v0.9.9+local", false},
	} {
		got, err := selectRelease(releases, tc.current, tc.pin, tc.preview)
		if (err != nil) != tc.fail || got != tc.want {
			t.Errorf("%+v: %q %v", tc, got, err)
		}
	}
	releases = append(releases, githubRelease{Tag: "v1.0.0"})
	if got, err := selectRelease(releases, "v1.0.0-preview.2", "", false); err != nil || got != "v1.0.0" {
		t.Fatal(got, err)
	}
	releases = append(releases, githubRelease{Tag: "v1.0.0+build"})
	if _, err := selectRelease(releases, "v0.9.0", "", false); err == nil {
		t.Fatal("accepted ambiguous upgrade")
	}
}

func TestUpdateCheck(t *testing.T) {
	tr, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, tc := range []struct{ flag, want string }{
		{"--locale=en", "Current"}, {"--locale=ru", "Установлено"}, {"--prerelease", "v2.0.0-preview.1"}, {"--version=v0.1.0", "v0.1.0"},
	} {
		var out bytes.Buffer
		calls := 0
		transport := fixtureTransport(func(r *http.Request) (*http.Response, error) {
			calls++
			if r.URL.Host != "api.github.com" || r.URL.Path != "/repos/unstablehumans/gateproof/releases" || r.Header.Get("Authorization") != "" {
				t.Fatal(r.URL)
			}
			switch r.URL.Query().Get("page") {
			case "1":
				resp := response(`[{"tag_name":"v0.1.0"}]`)
				resp.Header.Set("Link", `<https://api.github.com/repos/unstablehumans/gateproof/releases?per_page=100&page=2>; rel="next"`)
				return resp, nil
			case "2":
				return response(`[{"tag_name":"v2.0.0-preview.1","prerelease":true},{"tag_name":"v1.2.0"}]`), nil
			default:
				t.Fatal("unexpected page")
				return nil, nil
			}
		})
		cmd := newUpdateCommand(tr, "v1.0.0", transport)
		cmd.Flags().String("locale", "en", "")
		cmd.SetOut(&out)
		cmd.SetArgs([]string{"--check", tc.flag})
		if err := cmd.Execute(); err != nil || calls != 2 {
			t.Fatal(err, calls)
		}
		requireText(t, out.String(), "v1.0.0", tc.want)
	}
	if files, err := os.ReadDir(home); err != nil || len(files) != 0 {
		t.Fatal(files, err)
	}
}

// Exercise the real root command with a tagged build and a recording transport.
// Restore both process-wide values before any parallel tests resume.
func taggedCLI(t *testing.T, transport fixtureTransport) {
	t.Helper()
	oldMarker, oldTransport := releaseMarker, http.DefaultTransport
	t.Cleanup(func() { releaseMarker = oldMarker; http.DefaultTransport = oldTransport })
	releaseMarker = "GateProofCLI[v1.0.0]"
	http.DefaultTransport = transport
}

func TestUpdateIsExplicit(t *testing.T) {
	requireText(t, runCLI(t, 4, "update", "--check"), "source")
	var calls atomic.Int32
	taggedCLI(t, func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		return response("[]"), nil
	})
	requireText(t, runCLI(t, 0, "update", "--help", "--locale=ru"), "--check", "--prerelease", "--version", "Обновить")
	requireText(t, runCLI(t, 0, "version"), "CLI release: v1.0.0")
	for _, args := range [][]string{{"--help"}, {"scenarios", "list"}, {"scan", "--help"}} {
		if strings.Contains(runCLI(t, 0, args...), "Current:") {
			t.Fatal(args)
		}
	}
	for _, invalid := range []string{"", "v1.0", "v1.2.3/../x", "latest"} {
		requireText(t, runCLI(t, 2, "update", "--version="+invalid), "complete tag")
	}
	if calls.Load() != 0 {
		t.Fatal("unexpected network request")
	}
	requireText(t, runCLI(t, 0, "update"), "Already")
	if calls.Load() != 1 {
		t.Fatal("no-op must request metadata only")
	}
}

func TestUpdateFailsOnIncompleteDiscovery(t *testing.T) {
	for _, body := range []string{"invalid JSON", "null", "rate limit"} {
		calls := 0
		taggedCLI(t, func(r *http.Request) (*http.Response, error) {
			calls++
			if calls == 1 {
				page := response(`[{"tag_name":"v1.2.3"}]`)
				page.Header.Set("Link", `<https://api.github.com/repos/unstablehumans/gateproof/releases?page=2>; rel="next"`)
				return page, nil
			}
			if calls != 2 || r.URL.Query().Get("page") != "2" {
				t.Fatal(r.URL)
			}
			page := response(body)
			if body == "rate limit" {
				page.StatusCode = http.StatusForbidden
			}
			return page, nil
		})
		requireText(t, runCLI(t, 4, "update"), "Cannot read GitHub Releases")
		if calls != 2 {
			t.Fatal(calls)
		}
	}
}
