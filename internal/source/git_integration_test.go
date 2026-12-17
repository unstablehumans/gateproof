//go:build integration

package source

import (
	"os"
	"testing"
)

// TestPublicHTTPS exercises the host's actual resolver and Git transport
// when explicitly run in a connected environment. No project code runs.
func TestPublicHTTPS(t *testing.T) {
	if os.Getenv("GATEPROOF_TEST_PUBLIC_HTTPS") != "1" {
		t.Skip("requires outbound public Git access")
	}
	const revision = "62dbbb25e29088dfcce43f67ab3ce4f762f84b63"
	g := Git{URL: "https://github.com/unstablehumans/gateproof.git", Ref: revision, Policy: Policy{Include: func(p string) bool { return p == "go.mod" }}}
	snap, err := g.Capture(t.Context())
	t.Cleanup(func() {
		if e := snap.Close(); e != nil {
			t.Error(e)
		}
	})
	if err != nil || snap.Revision != revision || len(FixtureFiles(t, snap)["go.mod"]) == 0 {
		t.Fatal(snap.Revision, err)
	}
}
