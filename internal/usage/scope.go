package usage

import (
	"context"
	"maps"
	"os"
)

// Scope binds trusted ownership records to one observer. Only the dedicated
// CLI process is itself a root. The Web service attaches its runner later.
type Scope struct {
	*Observer
	roots map[string]root
}
type root struct {
	info   os.FileInfo
	layout Layout
}
type key struct{}

func Begin(ctx context.Context, cli bool) (context.Context, *Scope) {
	s := &Scope{Observer: start(nil, nil), roots: map[string]root{}}
	if cli {
		// Before source acquisition the dedicated CLI is the only process.
		// Seed the peak with one native counter read even on sub-tick scans.
		self, err := lookup(os.Getpid())
		if err == nil {
			if n, e := readResident(self); e == nil && safe(n) {
				s.mu.Lock()
				s.record(&s.memory, n, nil)
				s.mu.Unlock()
			}
		}
		s.Attach(os.Getpid())
	} else {
		s.mu.Lock()
		s.miss(&s.memory)
		s.mu.Unlock()
	}
	return s.Context(ctx), s
}

func (s *Scope) Context(ctx context.Context) context.Context {
	if s == nil {
		return ctx
	}
	return context.WithValue(ctx, key{}, s)
}
func From(ctx context.Context) *Scope { s, _ := ctx.Value(key{}).(*Scope); return s }

func (s *Scope) Attach(pid int) func() {
	if s == nil {
		return func() {}
	}
	root, err := identify(pid)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.miss(&s.memory)
		return func() {}
	}
	s.memory.read = func(ctx context.Context) (int64, *Breakdown, error) {
		n, err := resident(ctx, []identity{root})
		return n, nil, err
	}
	s.request(&s.memory, true)
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.memory.read = nil
		s.miss(&s.memory)
	}
}

// Directory registers a disjoint pinned root, never an ambient temp directory.
func (s *Scope) Directory(path string, info os.FileInfo, layout Layout) func() {
	if s == nil {
		return func() {}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	before := s.disk.started
	s.roots[path] = root{info: info, layout: layout}
	s.updateRoots()
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.disk.observed <= before || s.disk.busy {
			s.miss(&s.disk)
		}
		delete(s.roots, path)
		s.updateRoots()
	}
}

func (s *Scope) updateRoots() {
	s.disk.generation++
	if s.disk.value.CurrentBytes != nil {
		s.revision++
	}
	s.disk.value.CurrentBytes = nil
	s.disk.value.CurrentBreakdown = nil
	roots := maps.Clone(s.roots)
	s.disk.read = func(ctx context.Context) (int64, *Breakdown, error) { return occupied(ctx, roots) }
	if len(roots) == 0 {
		s.disk.read = nil
	}
}

// Boundary coalesces short phase notifications without blocking execution.
// The returned end hook records known lifetimes missed by the sampler.
func (s *Scope) Boundary() func() {
	if s == nil {
		return func() {}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	before := s.memory.started
	diskBefore := s.disk.started
	s.request(&s.memory, true)
	s.request(&s.disk, true)
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.ctx.Err() == nil && s.memory.observed <= before {
			s.miss(&s.memory)
		}
		if s.ctx.Err() == nil && s.disk.observed <= diskBefore {
			s.miss(&s.disk)
		}
		s.request(&s.disk, true)
	}
}
