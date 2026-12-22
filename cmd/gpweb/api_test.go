//go:build darwin || linux

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/backend"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/source"
)

const origin = "http://127.0.0.1:8800"
const remote = "https://git.example.test/team/sample.git"
const revision = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
const document = `version: 1
gates:
  - name: tests
    executable: go
    args: [test, -json, ./...]
    adapter: go-test
    findings: stdout
    timeout: 1m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
selection: {profile: custom, include: {ids: [CRYPTO-001]}}
`

type object = map[string]any
type browser struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
	root   string
}

func (b *browser) call(method, path string, data any, want int) object {
	b.t.Helper()
	var body bytes.Buffer
	if data != nil {
		if raw, ok := data.(string); ok {
			body.WriteString(raw)
		} else if err := json.NewEncoder(&body).Encode(data); err != nil {
			b.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, origin+"/api/v1/"+path, &body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", origin)
	req.Header.Set("X-GateProof-Request", "1")
	if b.cookie != nil {
		req.AddCookie(b.cookie)
	}
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, req)
	if w.Code != want || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), "synthetic-private") {
		b.t.Fatalf("%s %s: %d want %d %.240s", method, path, w.Code, want, w.Body.String())
	}
	if want == 201 {
		b.cookie = w.Result().Cookies()[0]
		if !b.cookie.HttpOnly || b.cookie.Domain != "" || b.cookie.SameSite != http.SameSiteStrictMode {
			b.t.Fatal("unsafe cookie")
		}
	}
	var out object
	if want != 204 {
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			b.t.Fatal(err)
		}
	}
	return out
}
func (b *browser) storageCount(want int) {
	b.t.Helper()
	entries, err := os.ReadDir(b.root)
	if err != nil || len(entries) != want {
		b.t.Fatalf("private launch storage count = %d, want %d (error %v)", len(entries), want, err)
	}
}

func fixture(t *testing.T, run backend.Runner) (*browser, *atomic.Int32) {
	t.Helper()
	return customFixture(t, run, time.Minute)
}
func customFixture(t *testing.T, run backend.Runner, ttl time.Duration) (*browser, *atomic.Int32) {
	t.Helper()
	return repositoryFixture(t, run, ttl, remote)
}
func repositoryFixture(t *testing.T, run backend.Runner, ttl time.Duration, approved string) (*browser, *atomic.Int32) {
	t.Helper()
	return captureFixture(t, run, ttl, approved, nil)
}
func captureFixture(t *testing.T, run backend.Runner, ttl time.Duration, approved string, beforeCapture func(context.Context, int32)) (*browser, *atomic.Int32) {
	t.Helper()
	return workerFixture(t, run, ttl, approved, beforeCapture, 1)
}
func workerFixture(t *testing.T, run backend.Runner, ttl time.Duration, approved string, beforeCapture func(context.Context, int32), workers int) (*browser, *atomic.Int32) {
	t.Helper()
	a, err := app.New()
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	open := func(ctx context.Context, repo source.Repository, _ string) (domain.Session, error) {
		call := calls.Add(1)
		if beforeCapture != nil {
			beforeCapture(ctx, call)
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
		}
		if repo.URL != approved {
			t.Fatal("unapproved source")
		}
		return domain.Prepared{Snapshot: domain.Snapshot{Revision: revision, Files: map[string][]byte{"go.mod": []byte("module example.test/sample\n\ngo 1.24\n"), "sample.go": []byte("package sample\n"), "service1/cmd/api.go": []byte("package api\n"), ".gateproof.yaml": []byte(document)}}}, nil
	}
	root := t.TempDir()
	s := backend.New(backend.Options{PrivateCaches: app.PrivateCaches(), Origin: origin, Root: root, TTL: ttl, Workers: workers, Pending: 1, ScenarioConcurrency: 4, Repositories: []source.Repository{{URL: approved}}, Commands: []backend.Command{{Program: "go", Path: "/trusted/go", Arguments: []string{"test", "-json", "./..."}}}, Translator: a.Translator(), Ports: a.EnginePorts(nil, nil, nil, engine.Publisher{}), Open: open, Run: run})
	t.Cleanup(s.Close)
	return &browser{t: t, h: s, root: root}, &calls
}
func TestSession(t *testing.T) {
	b, _ := fixture(t, nil)
	b.call("GET", "session", nil, 401)
	for _, header := range []string{"Origin", "X-GateProof-Request", "Host", "cross-origin"} {
		r := httptest.NewRequest("POST", origin+"/api/v1/session", nil)
		r.Header.Set("Origin", origin)
		r.Header.Set("X-GateProof-Request", "1")
		switch header {
		case "Host":
			r.Host = "invalid.test"
		case "cross-origin":
			r.Header.Set("Origin", "http://127.0.0.1:8801")
		default:
			r.Header.Del(header)
		}
		w := httptest.NewRecorder()
		b.h.ServeHTTP(w, r)
		if w.Code != 403 || w.Header().Get("Set-Cookie") != "" {
			t.Fatal(header, w.Code)
		}
	}
	first := b.call("POST", "session", nil, 201)
	if first["setup_expires_at"] == nil || b.call("GET", "session", nil, 200)["setup_expires_at"] != first["setup_expires_at"] {
		t.Fatal("session read must preserve setup cutoff")
	}
	if b.call("POST", "session", nil, 200)["setup_expires_at"] == first["setup_expires_at"] {
		t.Fatal("explicit inspection must renew setup")
	}

	if len(b.call("GET", "scenarios", nil, 200)["scenarios"].([]any)) != 24 {
		t.Fatal("catalog")
	}
	if !strings.Contains(fmt.Sprint(b.call("GET", "capabilities", nil, 200)), "go-test") {
		t.Fatal("adapters")
	}
	b.call("GET", "config/template", nil, 200)
	b.call("DELETE", "session", nil, 204)
	b.call("GET", "capabilities", nil, 401)
}

func setup() object {
	return object{"url": remote, "revision": revision, "target_id": "go:.", "config": object{"source": "repository"}}
}

func TestReview(t *testing.T) {
	b, calls := fixture(t, nil)
	b.call("POST", "session", nil, 201)
	for _, bad := range []string{`{"url":"x","url":"y"}`, `{"url":null}`, `{"url":"x","extra":1}`, `{"URL":"x"}`, `{}{}`} {
		b.call("POST", "projects/inspect", bad, 400)
	}
	b.call("POST", "projects/inspect", object{"url": remote + "/other"}, 403)
	input := setup()
	input["config"] = object{"source": "explicit", "yaml": "version: synthetic-private"}
	if b.call("POST", "config/validate", input, 422)["code"] != "INVALID_CONFIG" || calls.Load() != 0 {
		t.Fatal("fetch before validation")
	}
	inspection := b.call("POST", "projects/inspect", object{"url": remote}, 200)
	if inspection["revision"] != revision || inspection["has_repository_config"] != true {
		t.Fatal(inspection)
	}
	review := b.call("POST", "config/validate", setup(), 200)
	if review["assessment_id"] == nil || fmt.Sprint(review["scenario_ids"]) != "[CRYPTO-001]" || fmt.Sprint(review["gate_names"]) != "[tests]" {
		t.Fatal(review)
	}
	input["config"] = object{"source": "explicit", "yaml": strings.Replace(document, "-json", "synthetic-private", 1)}
	b.call("POST", "config/validate", input, 403)
	input["config"] = object{"source": "explicit", "yaml": document + "limits: {timeout: 1h, output_bytes: 123}\n"}
	input["selection"] = object{"profile": "custom", "include": object{"ids": []string{"REL-001"}}}
	v := b.call("POST", "config/validate", input, 200)
	if fmt.Sprint(v["scenario_ids"]) != "[REL-001]" || v["limits"].(object)["output_bytes"] != float64(123) || v["limits"].(object)["timeout_ns"] != float64(15*time.Minute) {
		t.Fatal(v)
	}
	// The effective scenario concurrency is a server policy decision: the
	// reviewed configuration cannot change it.
	if v["limits"].(object)["scenario_concurrency"] != float64(4) {
		t.Fatalf("review limits = %v, want scenario_concurrency 4", v["limits"])
	}
}

func (b *browser) launchInput() object {
	review := b.call("POST", "config/validate", setup(), 200)
	return object{"assessment_id": review["assessment_id"], "catalog_version": review["catalog_version"], "native_acknowledged": true, "setup": setup()}
}
func (b *browser) wait(path, want string) object {
	b.t.Helper()
	end := time.Now().Add(5 * time.Second)
	for {
		data := b.call("GET", path, nil, 200)
		if data["state"] == want {
			return data
		}
		if time.Now().After(end) {
			b.t.Fatalf("wait for %s: %v", want, data)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
func TestQueue(t *testing.T) {
	var starts atomic.Int32
	b, _ := fixture(t, func(ctx context.Context, j backend.Job, publish func(backend.Update)) (*backend.Result, error) {
		starts.Add(1)
		<-ctx.Done()
		return nil, ctx.Err()
	})
	b.call("POST", "session", nil, 201)
	other := &browser{t: t, h: b.h}
	other.call("POST", "session", nil, 201)
	a := b.launchInput()
	path := "assessments/" + a["assessment_id"].(string)
	a["native_acknowledged"] = false
	b.call("POST", "assessments", a, 422)
	a["native_acknowledged"] = true
	a["catalog_version"] = "stale"
	b.call("POST", "assessments", a, 409)
	a["catalog_version"] = domain.CatalogVersion
	other.call("POST", "assessments", a, 404)
	b.call("POST", "assessments", a, 202)
	b.call("POST", "assessments", a, 200)
	b.wait(path, "PREPARING")
	for _, suffix := range []string{"", "/events?after=0", "/report"} {
		other.call("GET", path+suffix, nil, 404)
	}
	other.call("POST", path+"/cancel", nil, 404)
	if b.call("GET", path+"/report", nil, 409)["code"] != "REPORT_PENDING" {
		t.Fatal("missing pending")
	}
	second := b.launchInput()
	b.call("POST", "assessments", second, 202)
	b.call("POST", "assessments", b.launchInput(), 429)
	b.storageCount(2)
	pending := "assessments/" + second["assessment_id"].(string)
	b.call("POST", pending+"/cancel", nil, 202)
	b.wait(pending, "CANCELLED")
	b.storageCount(1)
	b.call("POST", path+"/cancel", nil, 202)
	b.wait(path, "CANCELLED")
	b.storageCount(0)
	b.call("POST", path+"/cancel", nil, 200)
	if starts.Load() != 1 || b.call("GET", path+"/report", nil, 409)["code"] != "REPORT_UNAVAILABLE" {
		t.Fatal("replay or cancellation")
	}
}
func TestConcurrentLaunch(t *testing.T) {
	var starts atomic.Int32
	b, _ := fixture(t, func(ctx context.Context, j backend.Job, publish func(backend.Update)) (*backend.Result, error) {
		starts.Add(1)
		return nil, fmt.Errorf("synthetic-private")
	})
	b.call("POST", "session", nil, 201)
	a := b.launchInput()
	data, _ := json.Marshal(a)
	results := make(chan int, 2)
	for range 2 {
		go func() {
			req := httptest.NewRequest("POST", origin+"/api/v1/assessments", bytes.NewReader(data))
			req.Header.Set("Origin", origin)
			req.Header.Set("X-GateProof-Request", "1")
			req.AddCookie(b.cookie)
			w := httptest.NewRecorder()
			b.h.ServeHTTP(w, req)
			results <- w.Code
		}()
	}
	if x, y := <-results, <-results; x+y != 402 {
		t.Fatal(x, y)
	}
	path := "assessments/" + a["assessment_id"].(string)
	b.wait(path, "FAILED")
	b.storageCount(0)
	if starts.Load() != 1 {
		t.Fatal(starts.Load())
	}
	for _, cursor := range []string{"0", "9999"} {
		req := httptest.NewRequest("GET", origin+"/api/v1/"+path+"/events?after=0", nil)
		req.AddCookie(b.cookie)
		req.Header.Set("Last-Event-ID", cursor)
		w := httptest.NewRecorder()
		b.h.ServeHTTP(w, req)
		want := "FAILED"
		if cursor != "0" {
			want = "reset"
		}
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) || strings.Contains(w.Body.String(), "synthetic-private") {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}

func TestOperator(t *testing.T) {
	valid := `{"address":"127.0.0.1:8800","go":"/bin/sh","repositories":[{"url":"` + remote + `"}],"commands":[{"program":"go","path":"/bin/sh","arguments":["version"]}]}`
	for _, bad := range []string{strings.Replace(valid, "127.0.0.1", "0.0.0.0", 1), strings.Replace(valid, "/bin/sh", "relative", 1), strings.Replace(valid, remote, "https://127.0.0.1/private", 1), strings.Replace(valid, "version", "version", 1) + "{}", strings.Replace(valid, `"address"`, `"workers":-1,"address"`, 1), strings.Replace(valid, `"address"`, `"scenario_workers":0,"address"`, 1), strings.Replace(valid, `"address"`, `"scenario_workers":9,"address"`, 1)} {
		if _, err := readPolicy(strings.NewReader(bad)); err == nil {
			t.Fatal("invalid configuration accepted")
		}
	}
	if _, err := readPolicy(strings.NewReader(valid)); err != nil {
		t.Fatal(err)
	}
	for _, seconds := range []int{0, 1, 86400, 86401} {
		raw := strings.Replace(valid, `"address"`, fmt.Sprintf(`"report_retention_seconds":%d,"address"`, seconds), 1)
		_, err := readPolicy(strings.NewReader(raw))
		if (err == nil) != (seconds == 1 || seconds == 86400) {
			t.Errorf("retention %d: %v", seconds, err)
		}
	}
	parallel := strings.Replace(valid, `"address"`, `"scenario_workers":4,"address"`, 1)
	p, err := readPolicy(strings.NewReader(parallel))
	if err != nil || p.ScenarioWorkers != 4 {
		t.Fatal("scenario worker policy not accepted", err, p.ScenarioWorkers)
	}
	if p, err := readPolicy(strings.NewReader(valid)); err != nil || p.ScenarioWorkers != 1 {
		t.Fatal("default scenario concurrency must be sequential", err, p.ScenarioWorkers)
	}
}

func TestRevokedReplay(t *testing.T) {
	b, _ := fixture(t, func(ctx context.Context, _ backend.Job, _ func(backend.Update)) (*backend.Result, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})
	b.call("POST", "session", nil, 201)
	a := b.launchInput()
	b.call("POST", "assessments", a, 202)
	r, w := io.Pipe()
	req := httptest.NewRequest("POST", origin+"/api/v1/assessments", r)
	req.Header.Set("Origin", origin)
	req.Header.Set("X-GateProof-Request", "1")
	req.AddCookie(b.cookie)
	recorder := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { defer close(done); b.h.ServeHTTP(recorder, req) }()
	if err := json.NewEncoder(w).Encode(a); err != nil {
		t.Fatal(err)
	}
	b.call("DELETE", "session", nil, 204)
	_ = w.Close()
	<-done
	if recorder.Code != 401 {
		t.Fatal(recorder.Code)
	}
}

func TestReviewBoundaries(t *testing.T) {
	b, _ := fixture(t, nil)
	b.call("POST", "session", nil, 201)
	for _, entry := range b.call("GET", "scenarios", nil, 200)["scenarios"].([]any) {
		sc := entry.(object)
		if sc["id"] == "LEAK-002" {
			for _, locale := range []string{"en", "ru"} {
				if !strings.Contains(fmt.Sprint(sc["applicability"].(object)[locale]), "trace") {
					t.Errorf("missing condition %s", locale)
				}
			}
		}
	}
	b.call("POST", "projects/inspect", `{"url":"`+remote+`","ref":"main","reſ":"other"}`, 400)
	input := setup()
	input["config"] = object{"source": "explicit", "yaml": strings.Replace(document, "1m", "3000h", 1)}
	b.call("POST", "config/validate", input, 422)
}

func TestInputAlias(t *testing.T) {
	b, _ := fixture(t, nil)
	b.call("POST", "session", nil, 201)
	b.call("POST", "config/validate", `{"url":"`+remote+`","revision":"`+revision+`","config":{"source":"repository","ſource":"repository"}}`, 400)
}
func TestShutdownWaitsForCapture(t *testing.T) {
	a, err := app.New()
	if err != nil {
		t.Fatal(err)
	}
	started, cleanup := make(chan struct{}), make(chan struct{})
	api := backend.New(backend.Options{PrivateCaches: app.PrivateCaches(), Origin: origin, Root: t.TempDir(), TTL: time.Minute, Repositories: []source.Repository{{URL: remote}}, Translator: a.Translator(), Ports: a.EnginePorts(nil, nil, nil, engine.Publisher{}), Open: func(ctx context.Context, _ source.Repository, _ string) (domain.Session, error) {
		close(started)
		<-ctx.Done()
		<-cleanup
		return nil, ctx.Err()
	}})
	b := &browser{t: t, h: api}
	b.call("POST", "session", nil, 201)
	sent := make(chan struct{})
	go func() {
		defer close(sent)
		req := httptest.NewRequest("POST", origin+"/api/v1/projects/inspect", strings.NewReader(`{"url":"`+remote+`"}`))
		req.Header.Set("Origin", origin)
		req.Header.Set("X-GateProof-Request", "1")
		req.AddCookie(b.cookie)
		w := httptest.NewRecorder()
		api.ServeHTTP(w, req)
		if w.Code != 401 {
			t.Errorf("status %d", w.Code)
		}
	}()
	<-started
	done := make(chan struct{})
	go func() { api.Close(); close(done) }()
	select {
	case <-done:
		t.Error("close returned before cleanup")
	case <-time.After(100 * time.Millisecond):
	}
	close(cleanup)
	<-sent
	<-done
}

func TestSetupAndResultLifetimes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b, _ := customFixture(t, func(ctx context.Context, _ backend.Job, _ func(backend.Update)) (*backend.Result, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}, time.Second)
		b.call("POST", "session", nil, 201)
		first, second, unused := b.launchInput(), b.launchInput(), b.launchInput()
		path := "assessments/" + first["assessment_id"].(string)
		queued := "assessments/" + second["assessment_id"].(string)
		if _, ok := b.call("POST", "assessments", first, 202)["expires_at"]; ok {
			t.Error("active deadline")
		}
		b.call("POST", "assessments", second, 202)
		time.Sleep(time.Second)
		synctest.Wait()
		b.call("GET", "capabilities", nil, 409)
		b.call("POST", "assessments", unused, 404)
		b.call("POST", "assessments", first, 200)
		b.call("GET", path, nil, 200)
		b.call("POST", queued+"/cancel", nil, 202)
		synctest.Wait()
		expiry := time.Now().Add(24 * time.Hour)
		if got := b.call("GET", queued, nil, 200)["expires_at"]; got != expiry.UTC().Format(time.RFC3339Nano) {
			t.Fatalf("deadline %v", got)
		}
		time.Sleep(time.Second)
		b.call("POST", path+"/cancel", nil, 202)
		synctest.Wait()
		b.call("GET", path, nil, 200)
		time.Sleep(time.Until(expiry) - time.Nanosecond)
		b.call("GET", queued, nil, 200)
		time.Sleep(time.Nanosecond)
		for _, suffix := range []string{"", "/report", "/events?after=0"} {
			b.call("GET", queued+suffix, nil, 404)
		}
		b.call("POST", queued+"/cancel", nil, 404)
		b.call("POST", "assessments", second, 404)
		b.call("GET", path, nil, 200)
		time.Sleep(time.Second)
		b.call("GET", path, nil, 401)
		b.call("GET", path+"/report", nil, 401)
	})
}

func TestExpiredResultsReleaseCapacity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b, _ := customFixture(t, func(context.Context, backend.Job, func(backend.Update)) (*backend.Result, error) {
			return nil, errors.New("synthetic failure")
		}, 24*time.Hour)
		b.call("POST", "session", nil, 201)
		for range 16 {
			b.call("POST", "assessments", b.launchInput(), 202)
			synctest.Wait()
		}
		time.Sleep(time.Second)
		b.call("POST", "session", nil, 200)
		next := b.launchInput()
		b.call("POST", "assessments", next, 429)
		time.Sleep(24*time.Hour - time.Second)
		b.call("POST", "assessments", next, 202)
	})
}

func TestReviewIdentityAndReplay(t *testing.T) {
	b, calls := fixture(t, func(ctx context.Context, _ backend.Job, _ func(backend.Update)) (*backend.Result, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})
	b.call("POST", "session", nil, 201)
	input := b.launchInput()
	update := setup()
	input["setup"] = update
	update["config"] = object{"source": "explicit", "yaml": document}
	b.call("POST", "assessments", input, 409)
	b.storageCount(0)
	update["config"] = object{"source": "explicit", "yaml": strings.Replace(document, "-json", "synthetic-private", 1)}
	b.call("POST", "assessments", input, 403)
	b.storageCount(0)
	input["setup"] = setup()
	b.call("POST", "assessments", input, 202)
	before := calls.Load()
	b.call("POST", "assessments", input, 200)
	update["url"] = "https://unapproved.example.test/repo"
	input["setup"] = update
	b.call("POST", "assessments", input, 403)
	if calls.Load() != before {
		t.Fatal("replay refetched Git")
	}
}

func TestRequestBoundaries(t *testing.T) {
	b, _ := fixture(t, func(ctx context.Context, _ backend.Job, _ func(backend.Update)) (*backend.Result, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})
	b.call("POST", "session", nil, 201)
	a := b.launchInput()
	data, _ := json.Marshal(a)
	build := func(path string, data []byte) *http.Request {
		req := httptest.NewRequest("POST", origin+"/api/v1/"+path, bytes.NewReader(data))
		req.Header.Set("Origin", origin)
		req.Header.Set("X-GateProof-Request", "1")
		req.AddCookie(b.cookie)
		return req
	}
	check := func(req *http.Request, status int) {
		w := httptest.NewRecorder()
		b.h.ServeHTTP(w, req)
		if w.Code != status {
			t.Errorf("%s status %d want %d", req.URL.Path, w.Code, status)
		}
	}
	for _, values := range [][]string{{"text/plain"}, {"application/json", "application/json"}} {
		r := build("assessments", data)
		r.Header["Content-Type"] = values
		check(r, 400)
	}
	r := build("assessments", data)
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	check(r, 202)
	path := "assessments/" + a["assessment_id"].(string)
	b.wait(path, "PREPARING")
	for _, length := range []int64{2, -1} {
		r := build(path+"/cancel", []byte("{}"))
		r.ContentLength = length
		check(r, 400)
	}
	if b.call("GET", path, nil, 200)["state"] != "PREPARING" {
		t.Fatal("malformed request changed job")
	}
	b.call("POST", path+"/cancel", nil, 202)
}

func TestGitHubPageLaunch(t *testing.T) {
	const page = "https://github.com/owner/project"
	b, calls := repositoryFixture(t, func(ctx context.Context, _ backend.Job, _ func(backend.Update)) (*backend.Result, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}, time.Minute, page+".git")
	b.call("POST", "session", nil, 201)
	b.call("POST", "projects/inspect", object{"url": page}, 200)
	input := setup()
	input["url"] = page
	review := b.call("POST", "config/validate", input, 200)
	request := object{"assessment_id": review["assessment_id"], "catalog_version": review["catalog_version"], "native_acknowledged": true, "setup": input}
	input["url"] = page + ".git"
	b.call("POST", "assessments", request, 409)
	input["url"] = page
	b.call("POST", "assessments", request, 202)
	if calls.Load() != 4 {
		t.Error("unexpected number of acquisitions")
	}
	b.call("DELETE", "session", nil, 204)
}

func TestSetupCutoffDuringCapture(t *testing.T) {
	for _, mode := range []string{"launch", "disconnect", "revoke", "validation", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				started, release := make(chan struct{}), make(chan struct{})
				b, calls := captureFixture(t, func(ctx context.Context, _ backend.Job, _ func(backend.Update)) (*backend.Result, error) {
					if mode == "timeout" {
						t.Error("dispatched after acquisition timeout")
					}
					<-ctx.Done()
					return nil, ctx.Err()
				}, time.Second, remote, func(ctx context.Context, n int32) {
					if n == 2 {
						close(started)
						select {
						case <-release:
						case <-ctx.Done():
						}
					}
				})
				b.call("POST", "session", nil, 201)
				input := b.launchInput()
				path := "assessments/" + input["assessment_id"].(string)
				next, _ := fixture(t, nil)
				next.cookie = b.cookie
				next.call("GET", path, nil, 401)
				delivery, disconnect := context.WithCancel(t.Context())
				defer disconnect()
				post := func(route string, data object) <-chan int {
					result := make(chan int, 1)
					raw, err := json.Marshal(data)
					if err != nil {
						t.Fatal(err)
					}
					req := httptest.NewRequestWithContext(delivery, "POST", origin+"/api/v1/"+route, bytes.NewReader(raw))
					req.Header.Set("Origin", origin)
					req.Header.Set("X-GateProof-Request", "1")
					req.AddCookie(b.cookie)
					go func() {
						w := httptest.NewRecorder()
						b.h.ServeHTTP(w, req)
						result <- w.Code
					}()
					return result
				}
				if mode == "validation" {
					result := post("config/validate", setup())
					<-started
					time.Sleep(500 * time.Millisecond)
					b.call("POST", "session", nil, 200)
					time.Sleep(500 * time.Millisecond)
					close(release)
					if code := <-result; code != 409 {
						t.Errorf("stale review returned %d", code)
					}
					return
				}
				first := post("assessments", input)
				<-started
				if mode == "disconnect" {
					disconnect()
					synctest.Wait()
					b.call("GET", path, nil, 404)
					close(release)
					if code := <-first; code != 202 {
						t.Fatalf("disconnected launch returned %d", code)
					}
					b.call("GET", path, nil, 200)
					b.call("POST", "assessments", input, 200)
					if calls.Load() != 2 {
						t.Error("duplicate capture after disconnect")
					}
					return
				}
				if mode == "timeout" {
					if code := <-first; code != 202 {
						t.Fatalf("timeout returned %d", code)
					}
					b.wait(path, "TIMEOUT")
					b.storageCount(0)
					return
				}
				duplicate := post("assessments", input)
				synctest.Wait()
				time.Sleep(time.Second)
				if mode == "revoke" {
					b.call("DELETE", "session", nil, 204)
					close(release)
					if a, b := <-first, <-duplicate; a != 401 || b != 401 {
						t.Errorf("revoked %d %d", a, b)
					}
					return
				}
				b.call("POST", "session", nil, 200)
				for range 33 {
					b.launchInput()
				}
				close(release)
				if a, b := <-first, <-duplicate; a != 202 || b != 200 {
					t.Errorf("admission %d %d", a, b)
				}
				if calls.Load() != 35 {
					t.Error("duplicate capture")
				}
				b.call("GET", path, nil, 200)
			})
		})
	}
}

// Hold the revision constant to exercise the content check independently
// of the provider's revision check.
type pinnedSession struct{ domain.Session }

func (s pinnedSession) Capture(ctx context.Context, scope domain.Scope) (domain.Snapshot, error) {
	snap, err := s.Session.Capture(ctx, scope)
	snap.Revision = revision
	return snap, err
}

func TestScopedReviewBinding(t *testing.T) {
	a, err := app.New()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write := func(name, value string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.test/api\n")
	write(".gateproof.yaml", "invalid")
	root := t.TempDir()
	api := backend.New(backend.Options{PrivateCaches: app.PrivateCaches(), Origin: origin, Root: root, TTL: time.Minute, Workers: 1, Pending: 1, Repositories: []source.Repository{{URL: remote}}, Commands: []backend.Command{{Program: "go", Path: "/trusted/go", Arguments: []string{"test", "-json", "./..."}}}, Translator: a.Translator(), Ports: a.EnginePorts(nil, nil, nil, engine.Publisher{}), Open: func(ctx context.Context, _ source.Repository, ref string) (domain.Session, error) {
		if ref != "" && ref != revision {
			t.Fatal("not pinned")
		}
		s, err := (source.Local{Dir: dir, Policy: source.Policy{Include: func(string) bool { return true }}}).Open(ctx)
		return pinnedSession{s}, err
	}})
	defer api.Close()
	b := &browser{t: t, h: api, root: root}
	b.call("POST", "session", nil, 201)
	b.call("POST", "projects/inspect", object{"url": remote}, 200)
	input := setup()
	b.call("POST", "config/validate", input, 422)
	input["config"] = object{"source": "explicit", "yaml": document + "source: {include: [synthetic-private]}\n"}
	failure := b.call("POST", "config/validate", input, 422)
	if !strings.Contains(fmt.Sprint(failure), "INVALID_CONFIG") || strings.Contains(fmt.Sprint(failure), "synthetic-private") {
		t.Fatal(failure)
	}
	scoped := document + "source: {include: [go.mod]}\n"
	input["config"] = object{"source": "explicit", "yaml": scoped}
	input["target_id"] = "missing"
	b.call("POST", "config/validate", input, 422)
	delete(input, "target_id")
	if b.call("POST", "config/validate", input, 200)["assessment_id"] != nil {
		t.Fatal("review without target")
	}
	input["target_id"] = "go:."
	for _, repo := range []bool{false, true} {
		if repo {
			write(".gateproof.yaml", scoped)
			input = setup()
		}
		review := b.call("POST", "config/validate", input, 200)
		if repo {
			write(".gateproof.yaml", scoped+"# edited\n")
		} else {
			write("go.mod", "module example.test/api\n// edited\n")
		}
		b.call("POST", "assessments", object{"assessment_id": review["assessment_id"], "setup": input, "native_acknowledged": true, "catalog_version": review["catalog_version"]}, 409)
		b.storageCount(0)
	}
}
