package source

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/format/pktline"

	"github.com/unstablehumans/gateproof/internal/domain"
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
	return g.capture(ctx, Repository{})
}

func (g Git) capture(ctx context.Context, access Repository) (domain.Snapshot, error) {
	base, err := g.endpoint()
	if err != nil {
		return domain.Snapshot{}, err
	}
	c, cancel := g.Policy.start(ctx)
	defer cancel()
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
		return domain.Snapshot{}, c.failure(err)
	}
	id, shallow, err := resolve(adv, g.Ref, c.MaxEntries)
	if err != nil {
		return domain.Snapshot{}, err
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
		return domain.Snapshot{}, c.failure(err)
	}
	r := bytes.NewReader(data)
	lines := pktline.NewScanner(r)
	for lines.Scan() {
		line := string(lines.Bytes())
		if line == "NAK\n" {
			snap, err := c.unpack(r, id)
			if err != nil {
				return domain.Snapshot{}, c.failure(err)
			}
			return snap, nil
		}
		if !shallow || line != "" && !strings.HasPrefix(line, "shallow ") {
			break
		}
	}
	return domain.Snapshot{}, ErrRead
}

func frame(s string) string { return fmt.Sprintf("%04x%s", len(s)+4, s) }

func (c *capture) request(client *http.Client, access Repository, endpoint, payload string) ([]byte, error) {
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
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, ErrRead
	}
	if res.ContentLength > c.MaxTransfer {
		return nil, ErrLimit
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, c.MaxTransfer+1))
	if err != nil {
		return nil, err
	}
	c.MaxTransfer -= int64(len(b))
	if c.MaxTransfer < 0 {
		return nil, ErrLimit
	}
	return b, c.ctx.Err()
}

var ErrRef = errors.New("source: missing or ambiguous Git ref")

// Smart HTTP v0 advertises HEAD and refs followed by a flush packet.
// Pin the want to the advertised object, even if the ref moves afterwards.
func resolve(data []byte, ref string, limit int) (plumbing.Hash, bool, error) {
	sc := pktline.NewScanner(bytes.NewReader(data))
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
	if g.URL != access.URL || (access.User == "") != (access.Password == "") || strings.Contains(access.User, ":") {
		return domain.Snapshot{}, ErrUnsafe
	}
	return g.capture(ctx, access)
}
