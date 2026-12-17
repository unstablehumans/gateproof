//go:build integration

package source

import (
	"context"
	"net/http"
	"net/http/httptest"

	"github.com/unstablehumans/gateproof/internal/domain"
)

const FixtureURL = "https://example.test/team/private.git"

type fixtureTransport struct{ server *httptest.Server }

func (f fixtureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	switch req.URL.String() {
	case FixtureURL + "/info/refs?service=git-upload-pack", FixtureURL + "/git-upload-pack":
	default:
		return nil, ErrUnsafe
	}
	r := req.Clone(req.Context())
	r.URL.Host = f.server.Listener.Addr().String()
	return f.server.Client().Transport.RoundTrip(r)
}

// CaptureFixture confines the live integration suite's private Git traffic to
// its own TLS server. No test routing is compiled into the product.
func CaptureFixture(ctx context.Context, server *httptest.Server, repo Repository, ref string) (domain.Snapshot, error) {
	s, err := OpenFixture(ctx, server, repo, ref)
	return captureOnce(ctx, s, err)
}

// OpenFixture resolves a fixture-backed session with the production policy.
func OpenFixture(ctx context.Context, server *httptest.Server, repo Repository, ref string) (domain.Session, error) {
	g := Git{URL: FixtureURL, Ref: ref, Policy: Policy{Include: func(string) bool { return true }}, transport: fixtureTransport{server}}
	return g.OpenAuthorized(ctx, repo)
}
