// Package usage observes the resources of a single assessment independently of admission.
package usage

import (
	"context"
	"sync"
	"time"
)

type Peak struct {
	PeakBreakdown *Breakdown `json:"peak_breakdown,omitempty"`
	PeakBytes     *int64     `json:"peak_bytes,omitempty"`
	Coverage      string     `json:"coverage"`
}

type Peaks struct {
	Memory Peak `json:"memory"`
	Disk   Peak `json:"disk"`
}

func (p Peaks) Valid() bool {
	if p.Memory.PeakBreakdown != nil || !p.Disk.PeakBreakdown.matches(p.Disk.PeakBytes) {
		return false
	}
	for _, m := range []Peak{p.Memory, p.Disk} {
		switch m.Coverage {
		case "unavailable":
			if m.PeakBytes != nil {
				return false
			}
		case "sampled", "partial":
			if m.PeakBytes == nil || !safe(*m.PeakBytes) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func safe(n int64) bool { return n >= 0 && n < 1<<53 }

type Reading struct {
	CurrentBreakdown *Breakdown `json:"current_breakdown,omitempty"`
	Peak
	CurrentBytes *int64 `json:"current_bytes,omitempty"`
}
type Snapshot struct {
	Revision uint64  `json:"revision"`
	Memory   Reading `json:"memory"`
	Disk     Reading `json:"disk"`
}

type sample func(context.Context) (int64, *Breakdown, error)
type metric struct {
	read       sample
	value      Reading
	gap, busy  bool
	generation uint64
	lastExtra  time.Time
	// Only a pass started and published within a phase can cover it.
	started, observed uint64
}

// Observer owns one independent, bounded sampler for each metric.
// All published byte pointers are immutable, including across snapshots.
type Observer struct {
	mu           sync.Mutex
	ctx          context.Context
	cancel       context.CancelFunc
	memory, disk metric
	revision     uint64
}

func start(memory, disk sample) *Observer {
	ctx, cancel := context.WithCancel(context.Background())
	o := &Observer{ctx: ctx, cancel: cancel}
	o.memory.read = memory
	o.disk.read = disk
	o.memory.value.Coverage = "unavailable"
	o.disk.value.Coverage = "unavailable"
	tick := func() {
		o.mu.Lock()
		defer o.mu.Unlock()
		o.request(&o.memory, false)
		o.request(&o.disk, false)
	}
	tick()
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				tick()
			}
		}
	}()
	return o
}

func (o *Observer) miss(m *metric) {
	m.generation++
	m.gap = true
	m.value.CurrentBytes = nil
	m.value.CurrentBreakdown = nil
	if m.value.PeakBytes != nil {
		m.value.Coverage = "partial"
	}
	o.revision++
}

// request runs with mu held. A stuck syscall expires without spawning
// replacement workers, delaying cleanup, or publishing a late result.
func (o *Observer) request(m *metric, extra bool) {
	if m.read == nil {
		return
	}
	if o.ctx.Err() != nil {
		return
	}
	if extra {
		if m.busy || time.Since(m.lastExtra) < time.Second {
			return
		}
		m.lastExtra = time.Now()
	}
	if m.busy {
		o.miss(m)
		return
	}
	m.busy = true
	m.started++
	read := m.read
	version := m.generation
	ctx, cancel := context.WithTimeout(o.ctx, time.Second)
	go func() {
		defer cancel()
		n, details, err := read(ctx)
		o.mu.Lock()
		defer o.mu.Unlock()
		m.busy = false
		if version != m.generation || o.ctx.Err() != nil {
			return
		}
		if err != nil || ctx.Err() != nil || !safe(n) {
			o.miss(m)
			return
		}
		o.record(m, n, details)
	}()
}

func (o *Observer) Stop() {
	if o == nil {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.ctx.Err() != nil {
		return
	}
	o.cancel()
	for _, m := range []*metric{&o.memory, &o.disk} {
		if m.busy {
			o.miss(m)
		}
		m.value.CurrentBytes = nil
		m.value.CurrentBreakdown = nil
		m.read = nil
	}
	o.revision++
}

func (o *Observer) Snapshot() Snapshot {
	if o == nil {
		return Snapshot{Memory: Reading{Peak: Peak{Coverage: "unavailable"}}, Disk: Reading{Peak: Peak{Coverage: "unavailable"}}}
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	disk := o.disk.value
	disk.PeakBreakdown = nil
	return Snapshot{Revision: o.revision, Memory: o.memory.value, Disk: disk}
}

func (o *Observer) Peaks() *Peaks {
	if o == nil {
		s := o.Snapshot()
		return &Peaks{Memory: s.Memory.Peak, Disk: s.Disk.Peak}
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	return &Peaks{Memory: o.memory.value.Peak, Disk: o.disk.value.Peak}
}

func (o *Observer) record(m *metric, n int64, details *Breakdown) {
	if !details.matches(&n) {
		details = nil
	}
	m.value.CurrentBreakdown = details
	m.observed = m.started
	m.value.CurrentBytes = &n
	if m.value.PeakBytes == nil || *m.value.PeakBytes < n {
		m.value.PeakBytes = &n
		m.value.PeakBreakdown = details
	}
	m.value.Coverage = "sampled"
	if m.gap {
		m.value.Coverage = "partial"
	}
	o.revision++
}
