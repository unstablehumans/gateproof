// Package storage accounts for disjoint owners of temporary assessment data.
package storage

import (
	"context"
	"errors"
	"math"
	"os"
	"sync"
	"syscall"
)

const (
	Margin  int64 = 64 << 20
	Growth  int64 = 64 << 20
	Maximum int64 = 4 << 30
)

var ErrLimit = errors.New("assessment storage unavailable or exhausted")

type key struct{}

func WithBudget(ctx context.Context, b *Budget) context.Context {
	return context.WithValue(ctx, key{}, b)
}

func From(ctx context.Context) *Budget { b, _ := ctx.Value(key{}).(*Budget); return b }

type Budget struct {
	cache                  *Charge
	cacheMu                sync.Mutex
	pinning                sync.Mutex
	paths                  []string
	mu                     sync.Mutex
	ceiling, block, device int64
	slots                  int
	free                   func() int64
	observe                observation
	owners                 map[*Charge]bool
	queue                  []*Charge
	changed                chan struct{}
	stopped                bool
	done                   chan struct{}
}
type Charge struct {
	b              *Budget
	reserved, used int64
	retired        bool
	roots          []pinnedDirectory
}

func New(parent string, slots int, limit int64) (*Budget, error) {
	return newBudget(parent, slots, limit, volume)
}

type observation func(string) (int64, int64, int64)

func newBudget(parent string, slots int, limit int64, observe observation) (*Budget, error) {
	free, block, device := observe(parent)
	if limit == 0 {
		limit = Maximum
	}
	limit = min(limit, Maximum, free)
	if slots < 1 || limit <= Margin || block <= 0 || device < 0 {
		return nil, ErrLimit
	}
	available := func() int64 {
		n, k, d := observe(parent)
		if k != block || d != device {
			return -1
		}
		return n
	}
	return &Budget{
		observe: observe, ceiling: limit, block: block, device: device, slots: slots,
		free: available, owners: make(map[*Charge]bool),
		changed: make(chan struct{}), done: make(chan struct{}),
	}, nil
}

func (b *Budget) Ceiling() int64 { return b.ceiling }

func (b *Budget) Check(path string) error {
	if b == nil {
		return nil
	}
	_, k, d := b.observe(path)
	if k != b.block || d != b.device {
		return b.Fail(ErrLimit)
	}
	return nil
}

func (b *Budget) Estimate(size int64) (int64, error) {
	block := int64(4096)
	if b != nil {
		block = b.block
	}
	if size < 0 || block > math.MaxInt64/2 || size > math.MaxInt64-2*block {
		return 0, ErrLimit
	}
	return (1 + (size+block-1)/block) * block, nil
}

func (b *Budget) NewCharge() *Charge {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	c := &Charge{b: b}
	b.owners[c] = false
	return c
}

func (c *Charge) Size() int64 {
	if c == nil {
		return 0
	}
	c.b.mu.Lock()
	defer c.b.mu.Unlock()
	return c.reserved
}

func (c *Charge) Entry(size int64) error {
	if c == nil {
		return nil
	}
	n, e := c.b.Estimate(size)
	if e != nil {
		return c.b.Fail(e)
	}
	return c.Add(n)
}

func (b *Budget) wake() { close(b.changed); b.changed = make(chan struct{}) }

func (b *Budget) stop() error {
	if !b.stopped {
		b.stopped = true
		close(b.done)
		b.wake()
	}
	return ErrLimit
}

// Done broadcasts admission failure to every active command supervisor.
func (b *Budget) Done() <-chan struct{} {
	if b == nil {
		return nil
	}
	return b.done
}

func (b *Budget) Fail(err error) error {
	if b == nil || (!errors.Is(err, ErrLimit) && !errors.Is(err, syscall.ENOSPC) && !errors.Is(err, syscall.EDQUOT)) {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return errors.Join(err, b.stop())
}

func (b *Budget) Close() {
	if b != nil {
		b.mu.Lock()
		defer b.mu.Unlock()
		_ = b.stop()
	}
}

// room returns capacity now and after all active leases drain. Current
// availability already excludes the blocks that owners have materialized.
func (b *Budget) room(admission bool) (int64, int64, int) {
	b.pinning.Lock()
	defer b.pinning.Unlock()
	available := b.free()
	now, later, slots := b.capacityAt(available)
	// Another owner may have written reserved bytes since its last sample.
	// Measure from the same free-space observation before denying an extension,
	// and always reconcile live roots when admitting a new tree.
	if available >= Margin && (admission || now < 0) {
		for c := range b.owners {
			if len(c.roots) == 0 {
				continue
			}
			n, err := c.measureRoots()
			if err != nil {
				return -1, -1, 0
			}
			c.used = n
		}
		return b.capacityAt(available)
	}
	return now, later, slots
}

func (b *Budget) capacityAt(available int64) (int64, int64, int) {
	if available < Margin {
		return -1, -1, 0
	}
	fixed, after := b.ceiling-Margin, available-Margin
	var active, remaining int64
	slots := b.slots
	for c, lease := range b.owners {
		cost := max(c.reserved, c.used)
		if lease {
			slots--
			active += cost
			remaining += cost - c.used
		} else {
			fixed -= cost
			after -= cost - c.used
		}
	}
	now := min(fixed-active, after-remaining)
	return now, min(fixed, after+min(active-remaining, math.MaxInt64-available)), slots
}

func (c *Charge) Add(n int64) error {
	if c == nil {
		return nil
	}
	b := c.b
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.owners[c]; !ok || b.stopped || n < 0 || n > b.ceiling-c.reserved {
		return b.stop()
	}
	c.reserved += n
	return b.check()
}

func (b *Budget) check() error {
	if now, _, _ := b.room(false); now < 0 || b.stopped {
		return b.stop()
	}
	b.wake()
	return nil
}

func (c *Charge) update(n int64) error {
	b := c.b
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.owners[c]; !ok || n < 0 || n > b.ceiling {
		return b.stop()
	}
	c.used = n
	return b.check()
}

func (c *Charge) Materialize(info os.FileInfo) error {
	if c == nil {
		return nil
	}
	b := c.b
	b.mu.Lock()
	defer b.mu.Unlock()
	n := allocated(info, b.device)
	if n < 0 || n > b.ceiling-c.used {
		return b.stop()
	}
	c.used += n
	return b.check()
}

func (c *Charge) Observe(paths ...string) error {
	if c == nil {
		return nil
	}
	var total int64
	for _, path := range paths {
		n, err := measure(path, c.b.device)
		if err != nil || n > Maximum-total {
			return c.b.Fail(ErrLimit)
		}
		total += n
	}
	return c.update(total)
}

func (c *Charge) Release(err error) error {
	if c == nil {
		return err
	}
	b := c.b
	b.mu.Lock()
	defer b.mu.Unlock()
	if err != nil {
		c.retired = true
		_ = b.stop()
		return err
	}
	if c.retired {
		return nil
	}
	delete(b.owners, c)
	c.reserved, c.used = 0, 0
	b.wake()
	return nil
}

func (b *Budget) Acquire(ctx context.Context, size int64) (*Charge, error) {
	if b == nil {
		return nil, nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	c := &Charge{b: b, reserved: size}
	b.queue = append(b.queue, c)
	defer func() {
		for i, q := range b.queue {
			if q == c {
				b.queue = append(b.queue[:i], b.queue[i+1:]...)
				break
			}
		}
		b.wake()
	}()
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		now, later, slots := b.room(true)
		if b.stopped || size <= 0 || now < 0 || size > later {
			return nil, b.stop()
		}
		if b.queue[0] == c && slots > 0 && size <= now {
			b.owners[c] = true
			return c, nil
		}
		changed := b.changed
		b.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-changed:
		}
		b.mu.Lock()
	}
}

func (c *Charge) ObserveFile(info os.FileInfo) error {
	if c == nil {
		return nil
	}
	return c.update(allocated(info, c.b.device))
}

func (b *Budget) Capacity(cost int64) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	now, _, slots := b.room(true)
	if cost <= 0 || b.stopped || now < cost {
		return 0
	}
	return min(slots, int(now/cost))
}

func (b *Budget) ReserveCaches(paths ...string) error {
	b.cache = b.NewCharge()
	b.paths = paths
	return b.cache.Add(256 << 20)
}

func (b *Budget) ObserveCaches() error {
	if b.cache == nil {
		return nil
	}
	b.cacheMu.Lock()
	defer b.cacheMu.Unlock()
	b.pinning.Lock()
	if len(b.cache.roots) == 0 {
		for _, path := range b.paths {
			id, err := os.Lstat(path)
			if err != nil || !id.IsDir() {
				b.pinning.Unlock()
				return b.Fail(ErrLimit)
			}
			b.cache.roots = append(b.cache.roots, pinnedDirectory{path, id})
		}
	}
	b.pinning.Unlock()
	n, err := b.cache.measureRoots()
	if err != nil {
		return b.Fail(err)
	}
	return b.cache.update(n)
}
