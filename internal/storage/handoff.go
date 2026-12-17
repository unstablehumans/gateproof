package storage

// Handoff crosses only the private, supervised runner pipe. All parent
// allocations are fixed once discovery has drained.
type Handoff struct {
	Ceiling, Margin, Reserved, Device int64
	Slots                             int
}

func (b *Budget) Freeze() (Handoff, error) {
	if b == nil {
		return Handoff{}, ErrLimit
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.check(); err != nil {
		return Handoff{}, err
	}
	h := Handoff{Ceiling: b.ceiling, Margin: Margin, Device: b.device, Slots: b.slots}
	for c, active := range b.owners {
		if active {
			return Handoff{}, ErrLimit
		}
		h.Reserved += max(c.used, c.reserved)
	}
	_ = b.stop()
	return h, nil
}
func Resume(dir string, slots int, h Handoff) (*Budget, error) {
	if h.Slots != slots || h.Margin != Margin || h.Ceiling > Maximum || h.Ceiling <= Margin || h.Reserved <= 0 || h.Reserved > h.Ceiling-Margin {
		return nil, ErrLimit
	}
	b, err := New(dir, slots, h.Ceiling)
	if err != nil || b.device != h.Device {
		return nil, ErrLimit
	}
	// The initial ceiling already included the borrowed snapshot. Current
	// free space is checked separately against outstanding commitments.
	b.ceiling = h.Ceiling
	c := b.NewCharge()
	if err = c.Observe(dir); err != nil {
		return nil, err
	}
	if err = c.Add(h.Reserved); err != nil {
		return nil, err
	}
	return b, nil
}

// Reconcile checks residual storage after the runner has been reaped.
func (b *Budget) Reconcile(dir string) error {
	total, err := measure(dir, b.device)
	if err != nil || total > b.ceiling-Margin || b.free() < Margin {
		return ErrLimit
	}
	return nil
}
