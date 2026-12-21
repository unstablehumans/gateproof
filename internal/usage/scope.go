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
	roots map[string]os.FileInfo
}
type key struct{}

func Begin(ctx context.Context, cli bool) (context.Context, *Scope) {
	s := &Scope{Observer: start(nil, nil), roots: map[string]os.FileInfo{}}
	if cli {
		// Before source acquisition the dedicated CLI is the only process.
		// Seed the peak with one native counter read even on sub-tick scans.
		self, err := lookup(os.Getpid())
		if err == nil {
			if n, e := readResident(self); e == nil && safe(n) {
				s.mu.Lock()
				s.record(&s.memory, n)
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
	s.memory.read = func(ctx context.Context) (int64, error) { return resident(ctx, []identity{root}) }
	s.request(&s.memory, true)
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.memory.read = nil
		s.miss(&s.memory)
	}
}

// Directory registers a disjoint pinned root, never an ambient temp directory.
func (s *Scope) Directory(path string, info os.FileInfo) func() {
	if s == nil {
		return func() {}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	before := s.disk.validCount
	s.roots[path] = info
	s.updateRoots()
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.disk.validCount == before || s.disk.busy {
			s.miss(&s.disk)
		}
		delete(s.roots, path)
		s.updateRoots()
	}
}

func (s *Scope) updateRoots() {
	s.disk.generation++
	s.disk.value.CurrentBytes = nil
	roots := maps.Clone(s.roots)
	s.disk.read = func(ctx context.Context) (int64, error) { return occupied(ctx, roots) }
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
	before := s.memory.validCount
	diskBefore := s.disk.validCount
	s.request(&s.memory, true)
	s.request(&s.disk, true)
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.ctx.Err() == nil && s.memory.validCount == before {
			s.miss(&s.memory)
		}
		if s.ctx.Err() == nil && s.disk.validCount == diskBefore {
			s.miss(&s.disk)
		}
		s.request(&s.disk, true)
	}
}
