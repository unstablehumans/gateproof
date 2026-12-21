package source

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/format/pktline"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/usage"
)

// Git is a public, read-only smart HTTPS source. A nonempty AllowedHosts
// further restricts the public destination policy to exact hostnames.
type Git struct {
	URL, Ref     string
	AllowedHosts []string
	Policy       Policy
	transport    http.RoundTripper // controlled transport for offline tests
}

// Validate checks the clone URL without resolving or contacting the host.
func (g Git) Validate() error { _, err := g.endpoint(); return err }

func (g Git) endpoint() (string, error) {
	u, err := url.Parse(g.URL)
	if err != nil ||
		u.Scheme != "https" ||
		u.User != nil ||
		u.Hostname() == "" ||
		u.Port() != "" && u.Port() != "443" ||
		u.RawQuery != "" ||
		u.ForceQuery ||
		strings.Contains(g.URL, "#") ||
		u.RawPath != "" ||
		strings.ContainsAny(u.Path, "\\\x00") {
		return "", ErrUnsafe
	}
	host := strings.ToLower(u.Hostname())
	if len(g.AllowedHosts) > 0 && !slices.Contains(g.AllowedHosts, host) {
		return "", ErrUnsafe
	}
	if ip, err := netip.ParseAddr(host); err == nil && !public(ip) {
		return "", ErrUnsafe
	}
	u.Path = strings.TrimSuffix(u.Path, "/")
	if u.Path == "" || u.Path == "/" || path.Clean(u.Path) != u.Path {
		return "", ErrUnsafe
	}
	return u.String(), nil
}

var blockedNets = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"), netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("3fff::/20"),
}

func public(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() ||
		ip.IsPrivate() ||
		ip.Zone() != "" ||
		ip.Is6() && !netip.MustParsePrefix("2000::/3").Contains(ip) {
		return false
	}
	for _, prefix := range blockedNets {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

type dialFunc func(context.Context, string, string) (net.Conn, error)

func publicDial(lookup func(context.Context, string, string) ([]netip.Addr, error), dial dialFunc) dialFunc {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil || port != "443" {
			return nil, ErrUnsafe
		}
		ips, err := lookup(ctx, "ip", host)
		if err != nil || len(ips) == 0 {
			return nil, ErrRead
		}
		for _, ip := range ips {
			if !public(ip) {
				return nil, ErrUnsafe
			}
		}
		for _, ip := range ips {
			conn, err := dial(ctx, network, net.JoinHostPort(ip.String(), port))
			if err == nil {
				return conn, nil
			}
		}
		return nil, ErrRead
	}
}

func (g Git) Capture(ctx context.Context) (domain.Snapshot, error) {
	s, err := g.Open(ctx)
	return captureOnce(ctx, s, err)
}

func (g Git) Open(ctx context.Context) (domain.Session, error) { return g.open(ctx, Repository{}) }

func (g Git) open(ctx context.Context, access Repository) (domain.Session, error) {
	base, err := g.endpoint()
	if err != nil {
		return nil, err
	}
	c, cancel := g.Policy.start(ctx)
	c.stage, err = newStage(ctx, "")
	if err != nil {
		cancel()
		return nil, err
	}
	scratch, err := c.createScratch()
	if err != nil {
		cancel()
		return nil, errors.Join(err, c.stage.Close())
	}
	stage := c.stage
	pack, err := g.fetch(c, base, access, scratch)
	// Even a rejected pack can leave materialized data until release.
	finishScratch := usage.From(ctx).Boundary()
	release := sync.OnceValue(func() error {
		finishScratch()
		opened, statErr := scratch.Stat()
		current, lookupErr := stage.root.Lstat("objects")
		err := cleanup(scratch.Close())
		if statErr != nil || lookupErr != nil || !os.SameFile(opened, current) {
			err = ErrCleanup
		} else {
			err = errors.Join(err, cleanup(stage.root.Remove("objects")))
		}
		if err != nil {
			stage.writeCloseErr = err
		}
		return c.scratchCharge.Release(err)
	})
	if err != nil {
		err = errors.Join(c.failure(err), release(), stage.Close())
		cancel()
		return nil, err
	}
	return &session{capture: c, cancel: cancel, release: release, read: pack.ReadConfig, extract: func() (string, error) {
		if e := c.extractPack(pack); e != nil {
			return "", e
		}
		return pack.revision.String(), release()
	}}, nil
}

func (g Git) fetch(c *capture, base string, access Repository, scratch *os.File) (*decodedPack, error) {
	transport := g.transport
	if transport == nil {
		// Honor platform DNS routing. publicDial validates every answer and
		// pins the actual connection to an approved numeric address.
		resolver := &net.Resolver{}
		transport = &http.Transport{
			DialContext:            publicDial(resolver.LookupNetIP, (&net.Dialer{}).DialContext),
			DisableKeepAlives:      true,
			DisableCompression:     true,
			MaxResponseHeaderBytes: 65536,
		}
	}
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	adv, err := c.request(client, access, base+"/info/refs?service=git-upload-pack", "")
	if err != nil {
		return nil, c.failure(err)
	}
	id, shallow, err := resolve(adv, g.Ref, c.MaxEntries)
	if err == nil {
		var b [1]byte
		if n, e := io.ReadFull(adv, b[:]); n != 0 || e != io.EOF {
			err = ErrRead
		}
	}
	err = errors.Join(err, cleanup(adv.Close()))
	if err != nil {
		return nil, err
	}
	want := "want " + id.String()
	if shallow {
		want += " shallow"
	}
	payload := frame(want + "\n")
	if shallow {
		payload += frame("deepen 1\n")
	}
	data, err := c.request(client, access, base+"/git-upload-pack", payload+"0000"+frame("done\n"))
	if err != nil {
		return nil, c.failure(err)
	}
	r := data
	lines := pktline.NewScanner(r)
	for lines.Scan() {
		line := string(lines.Bytes())
		if line == "NAK\n" {
			snap, err := c.decodePack(r, id, scratch)
			err = errors.Join(err, cleanup(data.Close()))
			if err != nil {
				return nil, c.failure(err)
			}
			return snap, nil
		}
		if !shallow || line != "" && !strings.HasPrefix(line, "shallow ") {
			break
		}
	}
	return nil, errors.Join(ErrRead, cleanup(data.Close()))
}

func frame(s string) string { return fmt.Sprintf("%04x%s", len(s)+4, s) }

func (c *capture) request(client *http.Client, access Repository, endpoint, payload string) (io.ReadCloser, error) {
	if err := c.ctx.Err(); err != nil {
		return nil, err
	}
	method := http.MethodGet
	if payload != "" {
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(c.ctx, method, endpoint, strings.NewReader(payload))
	if err != nil {
		return nil, ErrUnsafe
	}
	if payload != "" {
		req.Header.Set("Content-Type", "application/x-git-upload-pack-request")
	}
	if access.User != "" {
		req.SetBasicAuth(access.User, access.Password)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, errors.Join(ErrRead, cleanup(res.Body.Close()))
	}
	if res.ContentLength > c.MaxTransfer {
		return nil, errors.Join(ErrLimit, cleanup(res.Body.Close()))
	}
	return &transfer{res.Body, c}, nil
}

type transfer struct {
	io.ReadCloser
	c *capture
}

func (t *transfer) Read(p []byte) (int, error) {
	if err := t.c.ctx.Err(); err != nil {
		return 0, err
	}
	if int64(len(p)) > t.c.MaxTransfer {
		p = p[:t.c.MaxTransfer+1]
	}
	n, err := t.ReadCloser.Read(p)
	t.c.MaxTransfer -= int64(n)
	if t.c.MaxTransfer < 0 {
		return 0, ErrLimit
	}
	return n, err
}

var ErrRef = errors.New("source: missing or ambiguous Git ref")

// Smart HTTP v0 advertises HEAD and refs followed by a flush packet.
// Pin the want to the advertised object, even if the ref moves afterwards.
func resolve(data io.Reader, ref string, limit int) (plumbing.Hash, bool, error) {
	sc := pktline.NewScanner(data)
	if !sc.Scan() || string(sc.Bytes()) != "# service=git-upload-pack\n" || !sc.Scan() || len(sc.Bytes()) != 0 {
		return plumbing.ZeroHash, false, ErrRead
	}
	if ref == "" {
		ref = "HEAD"
	}
	var selected plumbing.Hash
	shallow := false
	for sc.Scan() {
		line := strings.TrimSuffix(string(sc.Bytes()), "\n")
		if line == "" {
			if plumbing.IsHash(ref) {
				selected = plumbing.NewHash(ref)
			}
			if selected.IsZero() {
				return selected, false, ErrRef
			}
			return selected, shallow, nil
		}
		if limit <= 0 {
			return plumbing.ZeroHash, false, ErrLimit
		}
		limit--
		pair, caps, _ := strings.Cut(line, "\x00")
		if slices.Contains(strings.Fields(caps), "shallow") {
			shallow = true
		}
		id, name, ok := strings.Cut(pair, " ")
		if !ok || !plumbing.IsHash(id) {
			return plumbing.ZeroHash, false, ErrRead
		}
		if matchesRef(ref, name) {
			if !selected.IsZero() {
				return plumbing.ZeroHash, false, ErrRef
			}
			selected = plumbing.NewHash(id)
		}
	}
	return plumbing.ZeroHash, false, ErrRead
}

func matchesRef(ref, name string) bool {
	switch {
	case ref == "HEAD":
		return name == "HEAD"
	case strings.HasPrefix(ref, "refs/heads/"), strings.HasPrefix(ref, "refs/tags/"):
		return name == ref
	case strings.HasPrefix(ref, "refs/"):
		return false
	default:
		return name == "refs/heads/"+ref || name == "refs/tags/"+ref
	}
}

// Repository is one operator-approved read-only Git endpoint.
type Repository struct{ URL, User, Password string }

func (g Git) CaptureAuthorized(ctx context.Context, access Repository) (domain.Snapshot, error) {
	s, err := g.OpenAuthorized(ctx, access)
	return captureOnce(ctx, s, err)
}

func (g Git) OpenAuthorized(ctx context.Context, access Repository) (domain.Session, error) {
	if g.URL != access.URL || (access.User == "") != (access.Password == "") || strings.Contains(access.User, ":") {
		return nil, ErrUnsafe
	}
	return g.open(ctx, access)
}
