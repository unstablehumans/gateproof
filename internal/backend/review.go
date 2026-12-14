package backend

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/report"
	"github.com/unstablehumans/gateproof/internal/source"
	"github.com/unstablehumans/gateproof/internal/workspace"
)

type document struct {
	Source string  `json:"source"`
	YAML   *string `json:"yaml,omitempty"`
}
type filter struct {
	IDs        []string `json:"ids,omitempty"`
	Categories []string `json:"categories,omitempty"`
}
type selection struct {
	Profile string `json:"profile"`
	Include filter `json:"include"`
	Exclude filter `json:"exclude"`
}
type setup struct {
	URL       string     `json:"url"`
	Revision  string     `json:"revision"`
	Target    string     `json:"target_id,omitempty"`
	Config    document   `json:"config"`
	Selection *selection `json:"selection,omitempty"`
}
type launch struct {
	ID      string `json:"assessment_id"`
	Setup   setup  `json:"setup"`
	Catalog string `json:"catalog_version"`
	Ack     bool   `json:"native_acknowledged"`
}
type Job struct {
	ID, Target, Name, Explicit string
	Snapshot                   domain.Snapshot
	Selection                  *config.Selection
	Started, Deadline          time.Time
	Commands                   []Command
	// ScenarioConcurrency is the operator limit the runner child plumbs
	// into the engine; zero runs scenarios sequentially.
	ScenarioConcurrency int
}

func limits(l config.Limits, concurrency int) object {
	return object{"timeout_ns": l.Timeout, "output_bytes": l.OutputBytes, "scenario_concurrency": concurrency}
}
func digest(data any) [32]byte { b, _ := json.Marshal(data); return sha256.Sum256(b) }
func targets(tt []language.Target) []object {
	out := []object{}
	for _, t := range tt {
		out = append(out, object{"id": t.ID, "path": path.Clean(t.Path), "language": t.Language})
	}
	return out
}
func invalid(err error) *failure {
	f := &failure{422, "INVALID_CONFIG", object{"field": "config", "reason": "INVALID"}}
	var d *config.Diagnostic
	if errors.Is(err, language.ErrUnsupportedLanguage) {
		f.code = "UNSUPPORTED_LANGUAGE"
	}
	if errors.As(err, &d) {
		if strings.HasPrefix(d.Field, "selection") {
			f.code = "INVALID_SELECTION"
			f.diagnostic["field"] = "selection"
		}
		if d.Line > 0 && d.Column > 0 {
			f.diagnostic["line"] = d.Line
			f.diagnostic["column"] = d.Column
		}
	}
	return f
}
func (s *Server) configuration(input setup, files map[string][]byte) (config.Config, []string, *failure) {
	p := s.o.Ports
	var cfg config.Config
	var err error
	if input.Config.YAML != nil {
		cfg, err = config.Read(strings.NewReader(*input.Config.YAML))
	} else {
		cfg, err = config.Load("", files)
	}
	if err != nil {
		return cfg, nil, invalid(err)
	}
	list, err := cfg.Validate(p.Languages, p.Catalog, p.Adapters)
	if err != nil {
		return cfg, nil, invalid(err)
	}
	if input.Selection != nil {
		b, _ := json.Marshal(input.Selection)
		cfg.Selection = config.Selection{}
		if json.Unmarshal(b, &cfg.Selection) != nil {
			return cfg, nil, &failure{422, "INVALID_SELECTION", nil}
		}
		list, err = cfg.Validate(p.Languages, p.Catalog, p.Adapters)
		if err != nil {
			return cfg, nil, invalid(err)
		}
	}
	ids := []string{}
	for _, sc := range list {
		ids = append(ids, sc.ID)
	}
	return cfg.Effective(config.Limits{}.RepositoryCeilings(), ""), ids, nil
}
func (s *Server) approve(defs []gates.Gate, job *Job) ([]string, *failure) {
	names := []string{}
	for _, g := range defs {
		if g.Timeout > 1<<53-1 {
			return nil, &failure{422, "INVALID_CONFIG", object{"field": "gates", "reason": "OUT_OF_RANGE"}}
		}
		i := slices.IndexFunc(s.o.Commands, func(c Command) bool { return c.Program == g.Executable && slices.Equal(c.Arguments, g.Arguments) })
		if i < 0 {
			return nil, denied
		}
		job.Commands = append(job.Commands, s.o.Commands[i])
		names = append(names, g.Name)
	}
	return names, nil
}

var sha = regexp.MustCompile("^[0-9a-f]{40}$")

var githubPage = regexp.MustCompile(`^https://github\.com/([a-zA-Z0-9][a-zA-Z0-9-]{0,38})/([a-zA-Z0-9._-]{1,100})$`)

func (s *Server) repositoryIndex(url string) int {
	find := func(candidate string) int {
		return slices.IndexFunc(s.o.Repositories, func(a source.Repository) bool { return a.URL == candidate })
	}
	if i := find(url); i >= 0 {
		return i
	}
	// Match a literal page spelling only. Never fetch the submitted alias.
	page := strings.TrimSuffix(url, "/")
	parts := githubPage.FindStringSubmatch(page)
	if parts == nil || strings.HasSuffix(parts[1], "-") || strings.Contains(parts[1], "--") ||
		parts[2] == "." || parts[2] == ".." || strings.HasSuffix(strings.ToLower(parts[2]), ".git") {
		return -1
	}
	return find(page + ".git")
}

func (s *Server) review(ctx context.Context, input setup, ref string, inspect bool, job *Job) (result object, fail *failure) {
	i := s.repositoryIndex(input.URL)
	if i < 0 {
		return nil, denied
	}
	var cfg config.Config
	var ids []string
	started := job.Started
	if started.IsZero() {
		started = time.Now()
	}
	ceiling := config.Limits{}.RepositoryCeilings().Timeout
	if !inspect {
		if !sha.MatchString(input.Revision) {
			return nil, stale
		}
		switch input.Config.Source {
		case "explicit":
			if input.Config.YAML == nil {
				return nil, bad
			}
			job.Explicit = *input.Config.YAML
			cfg, ids, fail = s.configuration(input, nil)
			if fail != nil {
				return nil, fail
			}
			ceiling = cfg.Limits.Timeout
		case "repository":
			if input.Config.YAML != nil {
				return nil, bad
			}
		default:
			return nil, bad
		}
		ref = input.Revision
	}
	capture, cancel := context.WithTimeout(ctx, ceiling)
	defer cancel()
	snap, err := s.o.Capture(capture, s.o.Repositories[i], ref)
	if err != nil {
		if errors.Is(err, source.ErrUnsafe) {
			return nil, denied
		}
		if !inspect {
			return nil, stale
		}
		return nil, bad
	}
	if !inspect {
		if snap.Revision != input.Revision {
			return nil, stale
		}
		if input.Config.YAML == nil {
			cfg, ids, fail = s.configuration(input, snap.Files)
			if fail != nil {
				return nil, fail
			}
		}
	}
	m, _, err := workspace.NewAssessment(s.o.Root, "")
	if err != nil {
		return nil, unavailable
	}
	defer func() {
		if m.Close() != nil {
			result = nil
			fail = unavailable
		}
	}()
	w, err := m.Create(ctx, snap.Files)
	if err != nil {
		return nil, unavailable
	}
	detected, err := s.o.Ports.Detector.Detect(ctx, w)
	if err != nil || len(detected) == 0 {
		return nil, &failure{422, "UNSUPPORTED_LANGUAGE", nil}
	}
	if inspect {
		_, has := snap.Files[config.DefaultFile]
		return object{"revision": snap.Revision, "targets": targets(detected), "has_repository_config": has}, nil
	}
	tt, err := engine.Eligible(cfg.Targets, detected)
	if err != nil {
		return nil, invalid(err)
	}
	filters := func(f config.Filter) object {
		return object{"categories": append([]domain.Category{}, f.Categories...), "ids": append([]string{}, f.IDs...)}
	}
	result = object{"targets": targets(tt), "gate_names": []string{}, "scenario_ids": ids, "catalog_version": s.o.Ports.Catalog.Version(), "limits": limits(cfg.Limits, s.o.ScenarioConcurrency), "selection": object{"profile": cfg.Selection.Profile, "include": filters(cfg.Selection.Include), "exclude": filters(cfg.Selection.Exclude)}}
	if input.Target == "" {
		return result, nil
	}
	index := slices.IndexFunc(tt, func(t language.Target) bool { return t.ID == input.Target })
	if index < 0 {
		return nil, &failure{422, "AMBIGUOUS_TARGET", object{"field": "target_id", "reason": "UNKNOWN"}}
	}
	defs, err := engine.BindGates(&cfg, tt[index], w, s.o.Ports.Adapters)
	if err != nil {
		return nil, invalid(err)
	}
	names, f := s.approve(defs, job)
	if f != nil {
		return nil, f
	}
	result["gate_names"] = names
	result["target_id"] = input.Target
	job.Snapshot = snap
	job.Target = input.Target
	job.Name = strings.TrimSuffix(path.Base(input.URL), ".git")
	job.Started = started
	job.Deadline = started.Add(cfg.Limits.Timeout)
	job.Selection = &cfg.Selection
	return result, nil
}
func (s *Server) prepare(ctx context.Context, w http.ResponseWriter, r *http.Request, v *session) {
	var in launch
	var query struct {
		URL string `json:"url"`
		Ref string `json:"ref"`
	}
	inspect := r.URL.Path == "/api/v1/projects/inspect"
	launching := r.URL.Path == "/api/v1/assessments"
	switch {
	case inspect:
		if !decode(r, &query) {
			bad.send(w)
			return
		}
		in.Setup.URL = query.URL
	case launching:
		if !decode(r, &in) {
			bad.send(w)
			return
		}
		if !in.Ack {
			(&failure{422, "ACK_REQUIRED", nil}).send(w)
			return
		}
		if in.Setup.Target == "" {
			(&failure{422, "AMBIGUOUS_TARGET", nil}).send(w)
			return
		}
	default:
		if !decode(r, &in.Setup) {
			bad.send(w)
			return
		}
	}
	if in.Setup.URL == "" {
		bad.send(w)
		return
	}
	if launching {
		code, data, f := s.launch(ctx, v, in)
		if f != nil {
			f.send(w)
		} else {
			respond(w, code, data)
		}
		return
	}
	var job Job
	review, f := s.review(ctx, in.Setup, query.Ref, inspect, &job)
	cutoff, _ := ctx.Deadline()
	s.mu.Lock()
	now := time.Now()
	switch {
	case !v.prune(now):
		f = lost
	case !now.Before(cutoff):
		f = stale
	case f == nil && !inspect && in.Setup.Target != "":
		if len(v.reviews) >= 32 {
			for key, b := range v.reviews {
				if b.pending == nil {
					delete(v.reviews, key)
					break
				}
			}
		}
		id, err := report.NewAssessmentID()
		if err != nil || len(v.reviews) >= 32 {
			f = unavailable
		} else {
			v.reviews[id] = binding{input: digest(in.Setup), effective: digest(review), until: cutoff, budget: job.Deadline.Sub(job.Started), total: len(review["scenario_ids"].([]string))}
			review["assessment_id"] = id
		}
	}
	s.mu.Unlock()
	if f != nil {
		f.send(w)
		return
	}
	respond(w, 200, review)
}

// launch protects a valid binding across slow source acquisition. Only the
// holder performs review. Identical submissions wait without holding the lock.
func (s *Server) launch(ctx context.Context, v *session, in launch) (int, object, *failure) {
	key, input := digest(in), digest(in.Setup)
	s.mu.Lock()
	if !v.prune(time.Now()) {
		s.mu.Unlock()
		return 0, nil, lost
	}
	if previous := v.runs[in.ID]; previous != nil {
		if previous.request != key {
			s.mu.Unlock()
			return s.changedLaunch(ctx, v, in)
		}
		snapshot := previous.snapshot()
		s.mu.Unlock()
		return 200, snapshot, nil
	}
	b, ok := v.reviews[in.ID]
	if !ok {
		s.mu.Unlock()
		return 0, nil, missing
	}
	if pending := b.pending; pending != nil {
		s.mu.Unlock()
		if pending.request != key {
			return s.changedLaunch(ctx, v, in)
		}
		select {
		case <-ctx.Done():
			if v.ctx.Err() != nil {
				return 0, nil, lost
			}
			return 0, nil, unavailable
		case <-pending.done:
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if v.ctx.Err() != nil {
			return 0, nil, lost
		}
		if pending.failure != nil {
			return 0, nil, pending.failure
		}
		if !v.prune(time.Now()) {
			return 0, nil, lost
		}
		if j := v.runs[in.ID]; j != nil {
			return 200, j.snapshot(), nil
		}
		return 0, nil, missing
	}
	if b.input != input || in.Catalog != s.o.Ports.Catalog.Version() {
		s.mu.Unlock()
		return s.changedLaunch(ctx, v, in)
	}
	pending := &reservation{request: key, done: make(chan struct{})}
	b.pending = pending
	v.reviews[in.ID] = b
	s.mu.Unlock()

	// After reservation, losing the HTTP connection cannot revoke a launch.
	// Review and execution share one deadline and the owner's cancellation.
	started := time.Now()
	job := Job{ID: in.ID, ScenarioConcurrency: s.o.ScenarioConcurrency, Started: started, Deadline: started.Add(b.budget)}
	budget, cancel := context.WithDeadline(v.ctx, job.Deadline)
	defer cancel()
	review, f := s.review(budget, in.Setup, "", false, &job)
	// Use the pinned review budget even when repository YAML is unavailable
	// until acquisition finishes. A source-specific failure is not a timeout.
	if f != nil && f != denied && !time.Now().Before(job.Deadline) {
		review, f = nil, nil
	}
	var code int
	var data object
	if f == nil {
		code, data, f = s.admit(v, in, job, review)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if v.ctx.Err() != nil {
		f = lost
	}
	if f != nil && v.reviews[in.ID].pending == pending {
		if time.Now().Before(b.until) && (f == unavailable || f.status == 429) {
			b.pending = nil
			v.reviews[in.ID] = b
		} else {
			delete(v.reviews, in.ID)
		}
	}
	pending.failure = f
	close(pending.done)
	return code, data, f
}

// Preserve policy denial precedence for changed input without reserving it.
func (s *Server) changedLaunch(ctx context.Context, v *session, in launch) (int, object, *failure) {
	_, f := s.review(ctx, in.Setup, "", false, &Job{})
	s.mu.Lock()
	defer s.mu.Unlock()
	if !v.prune(time.Now()) {
		return 0, nil, lost
	}
	if v.runs[in.ID] == nil {
		if _, ok := v.reviews[in.ID]; !ok {
			return 0, nil, missing
		}
	}
	if f != nil {
		return 0, nil, f
	}
	return 0, nil, stale
}
