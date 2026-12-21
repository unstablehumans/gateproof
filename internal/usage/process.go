package usage

import (
	"context"
	"errors"
	"maps"
)

const maxProcesses = 65536

var errObservation = errors.New("resource observation incomplete")

type identity struct {
	pid   int
	start int64
}

type processRecord struct {
	identity
	parent int
}

func identify(pid int) (identity, error) {
	if pid <= 0 {
		return identity{}, errObservation
	}
	p, err := lookup(pid)
	if err != nil {
		return identity{}, err
	}
	if p.pid != pid || p.start == 0 {
		return identity{}, errObservation
	}
	return p.identity, nil
}

func resident(ctx context.Context, roots []identity) (int64, error) {
	return sampleTree(ctx, roots, processTable, readResident)
}

// Snapshot the tree on both sides of RSS reads. Only compare owned members,
// so an unrelated process starting or exiting cannot perturb the reading.
func sampleTree(ctx context.Context, roots []identity, enumerate func(context.Context) (map[int]processRecord, error), read func(processRecord) (int64, error)) (int64, error) {
	if len(roots) == 0 || len(roots) > maxProcesses {
		return 0, errObservation
	}
	snapshot := func() (map[int]processRecord, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		table, err := enumerate(ctx)
		if err != nil {
			return nil, err
		}
		children := make(map[int][]identity)
		for _, p := range table {
			children[p.parent] = append(children[p.parent], p.identity)
		}
		owned := make(map[int]processRecord)
		queue := append([]identity(nil), roots...)
		for len(queue) > 0 {
			id := queue[0]
			queue = queue[1:]
			p, ok := table[id.pid]
			if !ok || p.identity != id || id.pid <= 0 || id.start == 0 {
				return nil, errObservation
			}
			if _, seen := owned[id.pid]; seen {
				continue
			}
			owned[id.pid] = p
			queue = append(queue, children[id.pid]...)
		}
		return owned, nil
	}
	owned, err := snapshot()
	if err != nil {
		return 0, err
	}
	var total int64
	for _, p := range owned {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		n, err := read(p)
		if err != nil {
			return 0, err
		}
		if n < 0 || n > 1<<53-1-total {
			return 0, errObservation
		}
		total += n
	}
	after, err := snapshot()
	if err != nil {
		return 0, err
	}
	if !maps.Equal(owned, after) {
		return 0, errObservation
	}
	return total, nil
}
