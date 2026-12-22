// Package backend serves session-scoped assessments over the Web API.
package backend

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/source"
	"github.com/unstablehumans/gateproof/internal/usage"
	"io"
	"maps"
	"mime"
	"net/http"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type Command struct {
	Program, Path string
	Arguments     []string
}
type Runner func(context.Context, Job, func(Update)) (*Result, error)

type Options struct {
	PrivateCaches        usage.Caches
	Translator           *i18n.Translator
	Origin, Root         string
	TTL, ReportRetention time.Duration
	Workers, Pending     int
	// ScenarioConcurrency is the operator's per-assessment limit on
	// scenarios executing at once; zero runs scenarios sequentially.
	ScenarioConcurrency int
	StorageLimit        int64
	Repositories        []source.Repository
	Commands            []Command
	Ports               engine.Ports
	Open                func(context.Context, source.Repository, string) (domain.Session, error)
	Run                 Runner
}
type object = map[string]any
type Server struct {
	o            Options
	active       int
	draining     int
	queue        []*run
	mu           sync.Mutex
	sessions     map[string]*session
	acquisitions chan struct{}
	stop         chan struct{}
	wg           sync.WaitGroup
}
type session struct {
	ctx     context.Context
	cancel  context.CancelFunc
	expires time.Time
	reviews map[string]binding
	runs    map[string]*run
}
type binding struct {
	input, effective, source, operation [32]byte
	until                               time.Time
	pending                             *reservation
	budget                              time.Duration
	total                               int
}

type reservation struct {
	request [32]byte
	done    chan struct{}
	failure *failure
}

func New(o Options) *Server {
	if o.ReportRetention == 0 {
		o.ReportRetention = 24 * time.Hour
	}
	s := &Server{o: o, sessions: map[string]*session{}, acquisitions: make(chan struct{}, 4), stop: make(chan struct{})}
	s.wg.Go(func() {
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-s.stop:
				return
			case <-tick.C:
				s.mu.Lock()
				s.sweep()
				s.mu.Unlock()
			}
		}
	})
	return s
}

// prune runs under Server.mu, including on reads between sweeps.
// A reserved review keeps its owner alive until the admission decision.
func (v *session) prune(now time.Time) bool {
	if v.ctx.Err() != nil {
		return false
	}
	for id, b := range v.reviews {
		if b.pending == nil && !now.Before(b.until) {
			delete(v.reviews, id)
		}
	}
	for id, j := range v.runs {
		if !j.expires.IsZero() && !now.Before(j.expires) {
			delete(v.runs, id)
		}
	}
	return now.Before(v.expires) || len(v.reviews) > 0 || len(v.runs) > 0
}

func (s *Server) sweep() {
	now := time.Now()
	for key, v := range s.sessions {
		if !v.prune(now) {
			s.revoke(key)
		}
	}
}

func (s *Server) revoke(key string) {
	v := s.sessions[key]
	v.cancel()
	delete(s.sessions, key)
	for _, j := range v.runs {
		s.cancel(j)
	}
	v.runs = nil
	v.reviews = nil
}
func (s *Server) Close() {
	s.mu.Lock()
	close(s.stop)
	for k := range s.sessions {
		s.revoke(k)
	}
	s.mu.Unlock()
	s.wg.Wait()
}

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		_ = json.NewEncoder(w).Encode(data)
	}
}

type failure struct {
	status     int
	code       string
	diagnostic object
}

func (f *failure) send(w http.ResponseWriter) {
	data := object{"code": f.code}
	if f.diagnostic != nil {
		data["diagnostics"] = []object{f.diagnostic}
	}
	respond(w, f.status, data)
}

var (
	bad         = &failure{400, "BAD_REQUEST", nil}
	denied      = &failure{403, "POLICY_DENIED", nil}
	lost        = &failure{401, "SESSION_UNAVAILABLE", nil}
	missing     = &failure{404, "NOT_FOUND", nil}
	unavailable = &failure{503, "SERVICE_UNAVAILABLE", nil}
	stale       = &failure{409, "STALE_SETUP", nil}
)

const cookieName = "gateproof_session"

// ServeHTTP has already matched Host against the configured HTTP origin.
// Only the dedicated numeric loopback listener may omit Secure.
func loopbackAuthority(host string) bool {
	addr, err := netip.ParseAddrPort(host)
	return err == nil && addr.Addr().String() == "127.0.0.1" &&
		addr.Port() != 0 && addr.String() == host
}

func (s *Server) access(w http.ResponseWriter, r *http.Request, route string) (*session, time.Time) {
	cookies := r.CookiesNamed(cookieName)
	key := ""
	if len(cookies) == 1 {
		key = cookies[0].Value
	}
	s.mu.Lock()
	select {
	case <-s.stop:
		s.mu.Unlock()
		unavailable.send(w)
		return nil, time.Time{}
	default:
	}
	if route == "POST /api/v1/session" {
		s.sweep()
	}
	v := s.sessions[key]
	if v != nil && !v.prune(time.Now()) {
		s.revoke(key)
		v = nil
	}
	status := 200
	if v == nil && route == "POST /api/v1/session" {
		if len(s.sessions) >= 64 {
			s.mu.Unlock()
			unavailable.send(w)
			return nil, time.Time{}
		}
		key = hex.EncodeToString(randomKey())
		ctx, cancel := context.WithCancel(context.Background())
		v = &session{ctx: ctx, cancel: cancel, runs: map[string]*run{}, reviews: make(map[string]binding)}
		s.sessions[key] = v
		status = 201
	}
	var cutoff time.Time
	if v != nil {
		if route == "POST /api/v1/session" {
			v.expires = time.Now().UTC().Add(s.o.TTL)
		}
		cutoff = v.expires
	}
	if v != nil && route == "DELETE /api/v1/session" {
		s.revoke(key)
		status = 204
	}
	s.mu.Unlock()
	if v == nil {
		lost.send(w)
		return nil, time.Time{}
	}
	if status != 200 {
		c := &http.Cookie{Name: cookieName, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode, Value: key}
		if r.TLS == nil {
			c.Secure = !loopbackAuthority(r.Host)
		}
		if status == 204 {
			c.Value = ""
			c.MaxAge = -1
		}
		http.SetCookie(w, c)
	}
	if r.URL.Path == "/api/v1/session" {
		if status == 204 {
			respond(w, 204, nil)
		} else {
			respond(w, status, object{"setup_expires_at": cutoff})
		}
		return nil, time.Time{}
	}
	return v, cutoff
}
func randomKey() []byte { b := make([]byte, 32); _, _ = rand.Read(b); return b }

var fieldName = regexp.MustCompile("^[a-z_]+$")

// Reject duplicate keys, nulls and case aliases before decoding into tagged request types.
func validValue(d *json.Decoder, depth int) bool {
	if depth > 10 {
		return false
	}
	tok, err := d.Token()
	if err != nil || tok == nil {
		return false
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return true
	}
	seen := map[string]bool{}
	for d.More() {
		if delim == '{' {
			k, err := d.Token()
			key, ok := k.(string)
			if err != nil || !ok || seen[key] || !fieldName.MatchString(key) {
				return false
			}
			seen[key] = true
		}
		if !validValue(d, depth+1) {
			return false
		}
	}
	_, err = d.Token()
	return err == nil
}
func decode(r *http.Request, v any) bool { return Decode(r.Body, v) }

// Decode reads a single bounded lower-case JSON document.
func Decode(reader io.Reader, v any) bool {
	const limit = 7 << 20
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil || len(data) > limit || !utf8.Valid(data) || !validValue(json.NewDecoder(bytes.NewReader(data)), 0) {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	return d.Decode(v) == nil && d.Decode(new(any)) == io.EOF
}
func validBody(r *http.Request, route string) bool {
	switch route {
	case "POST /api/v1/projects/inspect", "POST /api/v1/config/validate", "POST /api/v1/assessments":
		values := r.Header.Values("Content-Type")
		if len(values) == 0 {
			return true
		}
		typ, params, err := mime.ParseMediaType(values[0])
		charset := params["charset"]
		return len(values) == 1 && err == nil && typ == "application/json" && (charset == "" || strings.EqualFold(charset, "utf-8"))
	default:
		return r.ContentLength == 0 && len(r.TransferEncoding) == 0
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	origin := r.Header.Values("Origin")
	if "http://"+r.Host != s.o.Origin || len(origin) > 0 && !slices.Equal(origin, []string{s.o.Origin}) ||
		r.Method != "GET" && (len(origin) != 1 || !slices.Equal(r.Header.Values("X-GateProof-Request"), []string{"1"})) {
		denied.send(w)
		return
	}
	route := r.Method + " " + r.URL.Path
	if !validBody(r, route) || strings.Contains(r.URL.EscapedPath(), "%") || r.URL.Path == "/api/v1/session" && !slices.Contains([]string{"POST", "GET", "DELETE"}, r.Method) {
		bad.send(w)
		return
	}
	v, cutoff := s.access(w, r, route)
	if v == nil {
		return
	}
	launching := route == "POST /api/v1/assessments"
	if !launching && !strings.HasPrefix(r.URL.Path, "/api/v1/assessments/") && !time.Now().Before(cutoff) {
		stale.send(w)
		return
	}
	switch route {
	case "GET /api/v1/capabilities":
		respond(w, 200, object{"languages": s.o.Ports.Languages.Supported(), "adapters": s.o.Ports.Adapters.Names(), "limits": limits(config.Limits{}.RepositoryCeilings(), s.o.ScenarioConcurrency)})
	case "GET /api/v1/config/template":
		respond(w, 200, object{"yaml": config.Template()})
	case "GET /api/v1/scenarios":
		respond(w, 200, s.catalog())
	case "POST /api/v1/projects/inspect", "POST /api/v1/config/validate", "POST /api/v1/assessments":
		select {
		case s.acquisitions <- struct{}{}:
			defer func() { <-s.acquisitions }()
		default:
			unavailable.send(w)
			return
		}
		s.mu.Lock()
		if !v.prune(time.Now()) {
			s.mu.Unlock()
			lost.send(w)
			return
		}
		s.wg.Add(1)
		s.mu.Unlock()
		defer s.wg.Done()
		if launching {
			cutoff = time.Now().Add(config.Limits{}.RepositoryCeilings().Timeout)
		}
		ctx, cancel := context.WithDeadline(v.ctx, cutoff)
		defer cancel()
		stop := context.AfterFunc(r.Context(), cancel)
		defer stop()
		s.prepare(ctx, w, r, v)
	default:
		s.operation(w, r, v)
	}
}
func (s *Server) catalog() object {
	cat := s.o.Ports.Catalog
	categories := map[string]bool{}
	scenarios := []object{}
	for _, sc := range cat.All() {
		languages := []domain.LanguageID{}
		conditions := map[string]string{}
		for _, id := range s.o.Ports.Languages.Supported() {
			impl, ok := sc.ImplementationFor(id)
			if !ok {
				continue
			}
			languages = append(languages, id)
			key := "unconditional"
			if applies, reason := impl.Applicability(language.Facts{Language: id}); !applies {
				key = reason
			}
			for _, locale := range []string{"en", "ru"} {
				conditions[locale] += string(id) + ": " + s.o.Translator.Message(locale, "cli.catalog."+key) + " "
			}
		}
		categories[sc.Category.String()] = true
		info := object{"id": sc.ID, "version": sc.Version, "category": sc.Category, "severity": sc.Severity, "description": sc.Description, "recommendations": sc.Recommendations, "optional": sc.Optional, "languages": languages, "applicability": conditions}
		if sc.CWE != "" {
			info["cwe"] = sc.CWE
		}
		scenarios = append(scenarios, info)
	}
	return object{"catalog_version": cat.Version(), "profiles": []string{"standard", "extended", "custom"}, "categories": slices.Sorted(maps.Keys(categories)), "scenarios": scenarios}
}
