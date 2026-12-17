package source

import (
	"bytes"
	"compress/zlib"
	"context"
	"crypto"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/hash"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (rt roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return rt(r) }

type body struct {
	io.Reader
	closed bool
}

func (b *body) Close() error { b.closed = true; return nil }
func TestDestinations(t *testing.T) {
	for _, raw := range []string{
		"file:///x",
		"https://gp-synthetic@code.example/repo",
		"http://code.example/x",
		"https://code.example:8080/a",
		"https://forbidden.example/x",
		"https://code.example/x?q=bad",
		"https://code.example/x#y",
		"https://code.example/../x",
		"https://127.0.0.1/x",
	} {
		g := Git{URL: raw, AllowedHosts: []string{"code.example"}, transport: roundTrip(func(*http.Request) (*http.Response, error) { t.Fatal("unexpected request"); return nil, nil })}
		if _, err := g.Capture(t.Context()); err == nil || strings.Contains(err.Error(), "gp-synthetic") {
			t.Fatal(err)
		}
	}
	calls := 0
	g := Git{URL: "https://code.example/project", transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": []string{"https://other.example/"}}, Body: http.NoBody, Request: r}, nil
	})}
	if _, err := g.Capture(t.Context()); err == nil || calls != 1 {
		t.Fatal(err, calls)
	}
}

func TestPinDial(t *testing.T) {
	next := []netip.Addr{netip.MustParseAddr("8.8.8.8")}
	var dialed []string
	dial := publicDial(func(context.Context, string, string) ([]netip.Addr, error) { return next, nil }, func(_ context.Context, _, addr string) (net.Conn, error) {
		dialed = append(dialed, addr)
		return nil, errors.New("test")
	})
	_, _ = dial(t.Context(), "tcp", "code.example:443")
	for _, bad := range []string{
		"127.0.0.1",
		"::1",
		"10.0.0.1",
		"169.254.169.254",
		"::ffff:192.168.1.1",
		"100.64.0.1",
		"2001:db8::1",
		"fc00::1",
		"64:ff9b::a00:1",
	} {
		next = []netip.Addr{netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr(bad)}
		if _, err := dial(t.Context(), "tcp", "code.example:443"); !errors.Is(err, ErrUnsafe) {
			t.Fatal(bad, err)
		}
	}
	if len(dialed) != 1 || dialed[0] != "8.8.8.8:443" {
		t.Fatal(dialed)
	}
}

func packet(s string) string { return fmt.Sprintf("%04x%s", len(s)+4, s) }

// Construct a complete Git pack, including a real tree, tag and trailer.
func gitFixture(t *testing.T, name string) (string, string, []byte) {
	t.Helper()
	var pack bytes.Buffer
	pack.WriteString("PACK")
	pack.Write(binary.BigEndian.AppendUint32(nil, 2))
	pack.Write(binary.BigEndian.AppendUint32(nil, 5))
	add := func(kind plumbing.ObjectType, b []byte, base ...plumbing.Hash) plumbing.Hash {
		n := len(b)
		if kind < 0 || kind > 7 {
			t.Fatal(kind)
		}
		v := byte(kind&7)<<4 | byte(n&15)
		n >>= 4
		for n > 0 {
			pack.WriteByte(v | 128)
			v = byte(n & 127)
			n >>= 7
		}
		pack.WriteByte(v)
		for _, id := range base {
			pack.Write(id[:])
		}
		w := zlib.NewWriter(&pack)
		if _, err := w.Write(b); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return plumbing.ComputeHash(kind, b)
	}
	// Include a REF_DELTA so captures exercise reconstruction as well as zlib.
	base := add(plumbing.BlobObject, []byte("module "))
	data := []byte("module example.org/project\n")
	delta := []byte{7, 27, 0x90, 7, 20}
	add(plumbing.REFDeltaObject, append(delta, data[7:]...), base)
	blob := plumbing.ComputeHash(plumbing.BlobObject, data)
	tree := add(plumbing.TreeObject, append([]byte("100644 "+name+"\x00"), blob[:]...))
	commit := add(plumbing.CommitObject, []byte("tree "+tree.String()+"\n\nfixture\n"))
	tag := add(plumbing.TagObject, []byte("object "+commit.String()+"\ntype commit\ntag v1\n\nfixture\n"))
	h := hash.New(crypto.SHA1)
	if _, err := h.Write(pack.Bytes()); err != nil {
		t.Fatal(err)
	}
	pack.Write(h.Sum(nil))
	return commit.String(), tag.String(), pack.Bytes()
}

// gitFixtureContent builds a simpler pack (no REF_DELTA) with an explicit
// blob content, so tests can exercise capture behavior for arbitrary file
// contents.
func gitFixtureContent(t *testing.T, name, content string) (string, string, []byte) {
	t.Helper()
	var pack bytes.Buffer
	pack.WriteString("PACK")
	pack.Write(binary.BigEndian.AppendUint32(nil, 2))
	pack.Write(binary.BigEndian.AppendUint32(nil, 3))
	add := func(kind plumbing.ObjectType, b []byte) plumbing.Hash {
		n := len(b)
		if kind < 0 || kind > 7 {
			t.Fatal(kind)
		}
		v := byte(kind&7)<<4 | byte(n&15)
		n >>= 4
		for n > 0 {
			pack.WriteByte(v | 128)
			v = byte(n & 127)
			n >>= 7
		}
		pack.WriteByte(v)
		w := zlib.NewWriter(&pack)
		if _, err := w.Write(b); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return plumbing.ComputeHash(kind, b)
	}
	blob := add(plumbing.BlobObject, []byte(content))
	tree := add(plumbing.TreeObject, append([]byte("100644 "+name+"\x00"), blob[:]...))
	commit := add(plumbing.CommitObject, []byte("tree "+tree.String()+"\n\nfixture\n"))
	h := hash.New(crypto.SHA1)
	if _, err := h.Write(pack.Bytes()); err != nil {
		t.Fatal(err)
	}
	pack.Write(h.Sum(nil))
	return commit.String(), "", pack.Bytes()
}

func remoteFixture(t *testing.T, name string) (Git, string, *body, *body) {
	t.Helper()
	id, tag, data := gitFixture(t, name)
	adv := packet("# service=git-upload-pack\n") + "0000" +
		packet(id+" HEAD\x00shallow ofs-delta\n") + packet(id+" refs/heads/main\n") + packet(tag+" refs/tags/v1\n") + packet(id+" refs/heads/dup\n") + packet(tag+" refs/tags/dup\n") + "0000"
	refs := &body{Reader: strings.NewReader(adv)}
	result := &body{Reader: bytes.NewReader(append([]byte("0000"+packet("NAK\n")), data...))}
	g := Git{URL: "https://code.example/repo.git", Policy: Policy{Include: func(string) bool { return true }}}
	g.transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("Authorization") != "" || req.Header.Get("Cookie") != "" {
			t.Fatal("ambient credentials")
		}
		var b io.ReadCloser = refs
		if req.Method == "POST" {
			b = result
			payload, err := io.ReadAll(req.Body)
			if err != nil || (!bytes.Contains(payload, []byte("want "+id)) && !bytes.Contains(payload, []byte("want "+tag))) {
				t.Fatal(string(payload), err)
			}
		} else if req.Method != "GET" || !strings.HasSuffix(req.URL.Path, "/info/refs") {
			t.Fatal(req.URL)
		}
		return &http.Response{StatusCode: 200, Body: b, Request: req}, nil
	})
	return g, id, refs, result
}

// TestGitCapturesSecretShapedContent pins the documented selection
// boundary for Git sources: file contents are never analyzed for
// secret-like patterns.
func TestGitCapturesSecretShapedContent(t *testing.T) {
	const content = "password = \"gp-synthetic-password\"\n"
	id, _, data := gitFixtureContent(t, "login_test.go", content)
	adv := packet("# service=git-upload-pack\n") + "0000" +
		packet(id+" HEAD\x00shallow ofs-delta\n") + packet(id+" refs/heads/main\n") + "0000"
	refs := &body{Reader: strings.NewReader(adv)}
	result := &body{Reader: bytes.NewReader(append([]byte("0000"+packet("NAK\n")), data...))}
	g := Git{URL: "https://code.example/repo.git", Policy: Policy{Include: func(string) bool { return true }}}
	g.transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		var b io.ReadCloser = refs
		if req.Method == "POST" {
			b = result
		}
		return &http.Response{StatusCode: 200, Body: b, Request: req}, nil
	})

	snap, err := g.Capture(t.Context())
	t.Cleanup(func() {
		if e := snap.Close(); e != nil {
			t.Error(e)
		}
	})
	if err != nil {
		t.Fatalf("capture failed on secret-shaped content: %v", err)
	}
	if got := FixtureFiles(t, snap)["login_test.go"]; string(got) != content {
		t.Fatalf("captured %q, want the original bytes", got)
	}
}

func TestRemote(t *testing.T) {
	for _, ref := range []string{"", "main", "refs/heads/main", "v1", "SHA", "dup", "missing"} {
		t.Run("ref-"+ref, func(t *testing.T) {
			g, id, refs, result := remoteFixture(t, "go.mod")
			g.Ref = ref
			if ref == "SHA" {
				g.Ref = id
			}
			snap, err := g.Capture(t.Context())
			t.Cleanup(func() {
				if e := snap.Close(); e != nil {
					t.Error(e)
				}
			})
			if !refs.closed {
				t.Fatal("refs left open")
			}
			if ref == "dup" || ref == "missing" {
				if err == nil || FixtureFiles(t, snap) != nil {
					t.Fatal("unexpected ref")
				}
				return
			}
			if err != nil ||
				snap.Revision != id ||
				string(FixtureFiles(t, snap)["go.mod"]) != "module example.org/project\n" ||
				!result.closed {
				t.Fatal(snap, err)
			}
		})
	}
}

func TestGitFailsClosed(t *testing.T) {
	for _, mode := range []string{
		"traversal",
		"truncated",
		"corrupt",
		"transfer",
		"expansion",
		"timeout",
		"cancel",
		"missing object",
		"non-commit",
	} {
		t.Run(mode, func(t *testing.T) {
			name := "go.mod"
			if mode == "traversal" {
				name = "../outside"
			}
			g, _, refs, result := remoteFixture(t, name)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			switch mode {
			case "truncated":
				result.Reader = io.LimitReader(result.Reader, 20)
			case "corrupt":
				data, err := io.ReadAll(result)
				if err != nil {
					t.Fatal(err)
				}
				data[len(data)-1] ^= 1
				result.Reader = bytes.NewReader(data)
			case "transfer":
				g.Policy.MaxTransfer = 4
			case "expansion":
				g.Policy.MaxBytes = 3
			case "timeout":
				g.Policy.Timeout = time.Nanosecond
			case "cancel":
				cancel()
			case "missing object", "non-commit":
				id := strings.Repeat("a", 40)
				if mode == "non-commit" {
					id = plumbing.ComputeHash(plumbing.BlobObject, []byte("module example.org/project\n")).String()
				}
				refs.Reader = strings.NewReader(packet("# service=git-upload-pack\n") + "0000" + packet(id+" HEAD\x00shallow\n") + "0000")
				original := g.transport
				g.transport = roundTrip(func(r *http.Request) (*http.Response, error) {
					if r.Method == "POST" {
						return &http.Response{StatusCode: 200, Body: result, Request: r}, nil
					}
					return original.RoundTrip(r)
				})
			}
			got, err := g.Capture(ctx)
			if err == nil || FixtureFiles(t, got) != nil {
				t.Fatal(got, err)
			}
			if mode != "timeout" && mode != "cancel" && (!refs.closed || mode != "transfer" && !result.closed) {
				t.Fatal("open response")
			}
		})
	}
}

func TestMovedRefAndExcludedGitEntries(t *testing.T) {
	for _, name := range []string{".env", "id_rsa", "go.mod"} {
		t.Run(name, func(t *testing.T) {
			g, id, _, _ := remoteFixture(t, name)
			g.Ref = "main"
			tr := g.transport
			var wants []string
			tip := id
			g.transport = roundTrip(func(req *http.Request) (*http.Response, error) {
				if req.Method == "GET" {
					if tip != id {
						t.Fatal("re-resolved the moving branch")
					}
					tip = strings.Repeat("b", 40)
				}
				if req.Method == "POST" {
					b, err := io.ReadAll(req.Body)
					if err != nil {
						t.Fatal(err)
					}
					wants = append(wants, string(b))
					req.Body = io.NopCloser(bytes.NewReader(b))
				}
				return tr.RoundTrip(req)
			})
			got, err := g.Capture(t.Context())
			t.Cleanup(func() {
				if e := got.Close(); e != nil {
					t.Error(e)
				}
			})
			if err != nil || len(wants) != 1 || !strings.Contains(wants[0], "want "+id) || got.Revision != id {
				t.Fatal(err, wants)
			}
			if name != "go.mod" && len(FixtureFiles(t, got)) != 0 {
				t.Fatal("credential file retained")
			}
		})
	}
}

func TestRemoteCredentialLikeNames(t *testing.T) {
	for name, want := range map[string]bool{
		"env.go": true, "secrets.go": true, "credentials.go": true, "id_rsa.go": true,
		".env.development": false, "id_rsa": false, "secrets.json": false,
	} {
		t.Run(name, func(t *testing.T) {
			g, _, _, _ := remoteFixture(t, name)
			snap, err := g.Capture(t.Context())
			t.Cleanup(func() {
				if e := snap.Close(); e != nil {
					t.Error(e)
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := FixtureFiles(t, snap)[name]; ok != want {
				t.Fatalf("included = %t, want %t", ok, want)
			}
		})
	}
}

func TestAuthorizedGit(t *testing.T) {
	for _, private := range []bool{false, true} {
		t.Run(fmt.Sprintf("private=%v", private), func(t *testing.T) {
			g, id, _, _ := remoteFixture(t, "go.mod")
			access := Repository{URL: g.URL}
			if private {
				access.User, access.Password = "reader", "synthetic-only"
			}
			old := g.transport
			calls := 0
			g.transport = roundTrip(func(req *http.Request) (*http.Response, error) {
				calls++
				user, password, ok := req.BasicAuth()
				if ok != private || user != access.User || password != access.Password {
					t.Fatal("wrong authorization")
				}
				req.Header.Del("Authorization")
				return old.RoundTrip(req)
			})
			other := g
			other.URL += ".other"
			if _, err := other.CaptureAuthorized(t.Context(), access); !errors.Is(err, ErrUnsafe) || calls != 0 {
				t.Fatal("unapproved request")
			}
			snap, err := g.CaptureAuthorized(t.Context(), access)
			if err != nil || snap.Revision != id || calls != 2 || strings.Contains(string(FixtureFiles(t, snap)["go.mod"]), "synthetic-only") {
				t.Fatal(err, calls)
			}
		})
	}
}

func TestCumulativeTransfer(t *testing.T) {
	for _, extra := range []int64{-1, 0} {
		g, _, a, b := remoteFixture(t, "go.mod")
		adv, _ := io.ReadAll(a)
		pack, _ := io.ReadAll(b)
		a.Reader = bytes.NewReader(adv)
		b.Reader = bytes.NewReader(pack)
		g.Policy.MaxTransfer = int64(len(adv)+len(pack)) + extra
		snap, err := g.Capture(t.Context())
		t.Cleanup(func() {
			if e := snap.Close(); e != nil {
				t.Error(e)
			}
		})
		if (extra == 0 && err != nil) || (extra < 0 && !errors.Is(err, ErrLimit)) {
			t.Fatal(extra, err)
		}
		if err = snap.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
