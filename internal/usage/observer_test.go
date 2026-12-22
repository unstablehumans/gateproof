package usage

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestSamples(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var disk atomic.Int64
		disk.Store(90)
		stall := make(chan struct{})
		o := start(func(context.Context) (int64, *Breakdown, error) { return 21, nil, nil }, func(context.Context) (int64, *Breakdown, error) {
			if disk.Load() < 0 {
				<-stall
			}
			return disk.Load(), nil, nil
		})
		defer o.Stop()
		synctest.Wait()
		first := o.Snapshot()
		if *first.Disk.PeakBytes != 90 || first.Disk.Coverage != "sampled" {
			t.Fatal(first)
		}
		disk.Store(-1)
		time.Sleep(2 * time.Second)
		synctest.Wait()
		gap := o.Snapshot()
		if gap.Disk.CurrentBytes != nil || gap.Disk.Coverage != "partial" || *gap.Memory.CurrentBytes != 21 || gap.Revision <= first.Revision {
			t.Fatal(gap)
		}
		close(stall)
		synctest.Wait()
		for _, n := range []int64{0, 90, 150, 100} {
			disk.Store(n)
			time.Sleep(time.Second)
			synctest.Wait()
			if got := o.Snapshot(); got.Disk.CurrentBytes == nil || *got.Disk.CurrentBytes != n {
				t.Fatal(got)
			}
		}
		o.Stop()
		end := o.Snapshot()
		if end.Disk.CurrentBytes != nil || *end.Disk.PeakBytes != 150 || end.Disk.Coverage != "partial" || *first.Disk.PeakBytes != 90 {
			t.Fatal(end)
		}
	})
}

func TestValid(t *testing.T) {
	for _, n := range []int64{-1, 0, 1<<53 - 1, 1 << 53} {
		p := Peaks{Memory: Peak{Coverage: "sampled", PeakBytes: &n}, Disk: Peak{Coverage: "unavailable"}}
		if p.Valid() != (n >= 0 && n < 1<<53) {
			t.Fatal(n)
		}
		p.Disk.PeakBytes = &n
		if p.Valid() {
			t.Fatal("contradiction accepted")
		}
	}
}

func TestShortPhaseInvalidatesBothReadings(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		read := func(context.Context) (int64, *Breakdown, error) { return 9, nil, nil }
		s := &Scope{Observer: start(read, read)}
		defer s.Stop()
		synctest.Wait()
		s.mu.Lock()
		s.memory.lastExtra = time.Now()
		s.disk.lastExtra = time.Now()
		s.mu.Unlock()
		end := s.Boundary()
		end()
		synctest.Wait()
		for _, r := range []Reading{s.Snapshot().Disk, s.Snapshot().Memory} {
			if r.Coverage != "partial" || r.CurrentBytes != nil || *r.PeakBytes != 9 {
				t.Fatal(r)
			}
		}
	})
}

func TestPassStartingBeforePhaseCannotCoverIt(t *testing.T) {
	for _, slow := range []string{"memory", "disk"} {
		t.Run(slow, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				resume := make(chan struct{})
				late := func(context.Context) (int64, *Breakdown, error) { <-resume; return 7, nil, nil }
				fresh := func(context.Context) (int64, *Breakdown, error) { return 12, nil, nil }
				memory, disk := late, fresh
				if slow == "disk" {
					memory, disk = disk, memory
				}
				s := &Scope{Observer: start(memory, disk)}
				defer s.Stop()
				synctest.Wait()
				end := s.Boundary()
				close(resume)
				synctest.Wait()
				end()
				got := s.Snapshot()
				stale, current := got.Memory, got.Disk
				if slow == "disk" {
					stale, current = current, stale
				}
				if stale.Coverage != "partial" || stale.CurrentBytes != nil || *stale.PeakBytes != 7 || current.Coverage != "sampled" || *current.CurrentBytes != 12 {
					t.Fatalf("old pass %+v, fresh pass %+v", stale, current)
				}
			})
		})
	}
}

func TestFirstMaximum(t *testing.T) {
	o := &Observer{}
	m := &o.disk
	first := &Breakdown{WorkspaceBytes: 80, BuildCacheBytes: 10}
	tied := &Breakdown{WorkspaceBytes: 20, BuildCacheBytes: 70}
	o.record(m, 0, &Breakdown{})
	o.miss(m)
	if o.Snapshot().Disk.CurrentBreakdown != nil || o.Peaks().Disk.PeakBreakdown == nil {
		t.Fatal("gap erased measured zero")
	}
	o.record(m, 90, first)
	o.record(m, 90, tied)
	if o.Snapshot().Disk.PeakBreakdown != nil || o.Snapshot().Disk.CurrentBreakdown != tied || o.Peaks().Disk.PeakBreakdown != first {
		t.Fatal("tie changed peak or leaked into status")
	}
	o.record(m, 65, &Breakdown{WorkspaceBytes: 5, BuildCacheBytes: 60})
	if o.Peaks().Disk.PeakBreakdown != first {
		t.Fatal("mixed observations")
	}
	o.record(m, 91, &Breakdown{OtherBytes: 90})
	if o.Snapshot().Disk.CurrentBreakdown != nil || *m.value.CurrentBytes != 91 || o.Peaks().Disk.PeakBreakdown != nil {
		t.Fatal("invalid sum leaked or invalidated aggregate")
	}
	o.record(m, 91, &Breakdown{OtherBytes: 91})
	if o.Peaks().Disk.PeakBreakdown != nil {
		t.Fatal("backfilled tie")
	}
}

func TestDetailFailureAndGeneration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		resume := make(chan struct{})
		s := &Scope{Observer: start(nil, func(context.Context) (int64, *Breakdown, error) {
			<-resume
			return 100, &Breakdown{SnapshotBytes: 100}, nil
		})}
		defer s.Stop()
		synctest.Wait()
		s.mu.Lock()
		s.updateRoots()
		s.mu.Unlock()
		close(resume)
		synctest.Wait()
		if got := s.Snapshot().Disk; got.CurrentBytes != nil || got.CurrentBreakdown != nil || got.PeakBytes != nil {
			t.Fatal(got)
		}
		s.mu.Lock()
		s.disk.read = func(context.Context) (int64, *Breakdown, error) {
			return 9, &Breakdown{OtherBytes: -1, BuildCacheBytes: 10}, nil
		}
		s.mu.Unlock()
		time.Sleep(time.Second)
		synctest.Wait()
		if got := s.Snapshot().Disk; got.Coverage != "sampled" || *got.CurrentBytes != 9 || got.CurrentBreakdown != nil || s.Peaks().Disk.PeakBreakdown != nil {
			t.Fatal(got)
		}
	})
}
