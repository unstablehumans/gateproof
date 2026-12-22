//go:build linux || darwin

package source

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/storage"
	"github.com/unstablehumans/gateproof/internal/usage"
)

func sourceBudget(t *testing.T, limit int64) (context.Context, string, *storage.Budget) {
	t.Helper()
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	b, err := storage.New(parent, 1, limit)
	if err != nil {
		t.Fatal(err)
	}
	return storage.WithBudget(WithParent(t.Context(), parent), b), parent, b
}

func TestBudgetedLocalPublication(t *testing.T) {
	ctx, parent, b := sourceBudget(t, 0)
	original := t.TempDir()
	data := "mode: test\n"
	if err := os.WriteFile(filepath.Join(original, configName), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := (Local{Dir: original}).Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	body, ok, err := s.ReadConfig(ctx)
	if err != nil || !ok || string(body) != data {
		t.Fatalf("config = %q, present = %t, error = %v", body, ok, err)
	}
	snap, err := s.Capture(ctx, domain.Scope{})
	if err != nil {
		t.Fatal(err)
	}
	tree := snap.View.(*stage)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	file, err := b.Estimate(int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	dir, err := b.Estimate(0)
	if err != nil {
		t.Fatal(err)
	}
	if tree.charge.Size() <= file+dir || tree.WorkspaceBytes() != file+dir {
		t.Fatalf("stage reserved %d, workspace estimate %d", tree.charge.Size(), tree.WorkspaceBytes())
	}
	if err := snap.Close(); err != nil {
		t.Fatal(err)
	}
	if tree.charge.Size() != 0 {
		t.Fatalf("released stage reserved %d", tree.charge.Size())
	}
	if _, err := os.Lstat(filepath.Join(parent, "snapshot")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("snapshot remains: %v", err)
	}
}

func TestBudgetedStageRetainsPartialWriteUntilCleanup(t *testing.T) {
	ctx, _, _ := sourceBudget(t, 0)
	tree, err := newStage(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	before := tree.charge.Size()
	ctx, cancel := context.WithCancel(ctx)
	reader := cancelReader{cancel: cancel, data: strings.NewReader("incomplete")}
	err = tree.Add(ctx, "nested/file", reader, 1024)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want cancellation", err)
	}
	if tree.charge.Size() <= before {
		t.Fatalf("partially written data lost its reservation: %d", tree.charge.Size())
	}
	if err := tree.Close(); err != nil {
		t.Fatal(err)
	}
	if tree.charge.Size() != 0 {
		t.Fatalf("released stage reserved %d", tree.charge.Size())
	}
}

type cancelReader struct {
	cancel context.CancelFunc
	data   io.Reader
}

func (r cancelReader) Read(p []byte) (int, error) {
	defer r.cancel()
	return r.data.Read(p)
}

func TestBudgetedStageRetiresOnFailedCleanup(t *testing.T) {
	ctx, _, b := sourceBudget(t, 0)
	tree, err := newStage(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tree.dir, tree.dir+".moved"); err != nil {
		t.Fatal(err)
	}
	if err := tree.Close(); !errors.Is(err, ErrCleanup) {
		t.Fatalf("got %v, want failed cleanup", err)
	}
	if tree.charge.Size() == 0 {
		t.Fatal("released bytes after losing staging identity")
	}
	if err := b.NewCharge().Entry(1); err == nil {
		t.Fatal("allowed new reservations after failed cleanup")
	}
}

func TestBudgetedGitConfigAndScopedCapture(t *testing.T) {
	_, _, b := sourceBudget(t, 0)
	block, err := b.Estimate(0)
	if err != nil {
		t.Fatal(err)
	}
	for _, overlap := range []bool{false, true} {
		name, limit := "reject overlap", storage.Margin+5*block
		if overlap {
			name, limit = "allow overlap", storage.Margin+8*block
		}
		t.Run(name, func(t *testing.T) {
			ctx, parent, _ := sourceBudget(t, limit)
			g, wantRevision, refs, result := remoteFixture(t, configName)
			s, err := g.Open(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := s.Close(); err != nil {
					t.Error(err)
				}
			}()
			owner := s.(*session)
			if !refs.closed || !result.closed || owner.scratchCharge.Size() != 2*block {
				t.Fatalf("Git responses or scratch accounted incorrectly: %t %t %d", refs.closed, result.closed, owner.scratchCharge.Size())
			}
			data, present, err := s.ReadConfig(ctx)
			if err != nil || !present || string(data) != "module example.org/project\n" {
				t.Fatalf("config = %q, present = %t, error = %v", data, present, err)
			}
			snap, err := s.Capture(ctx, domain.Scope{Include: []string{configName}})
			if !overlap {
				if !errors.Is(err, storage.ErrLimit) {
					t.Fatalf("got %v, want insufficient room for scratch and scoped staging", err)
				}
				if err := s.Close(); err != nil {
					t.Fatal(err)
				}
				if _, err := os.Lstat(filepath.Join(parent, "snapshot")); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("snapshot remains: %v", err)
				}
				return
			}
			if err != nil || snap.Revision != wantRevision {
				t.Fatalf("revision = %q, error = %v", snap.Revision, err)
			}
			if _, err := os.Lstat(filepath.Join(parent, "snapshot", "objects")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("scratch remains: %v", err)
			}
			if err := snap.Close(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCorruptFetchObservesScratchBeforeRemoval(t *testing.T) {
	ctx, dir, _ := sourceBudget(t, 0)
	ctx, scope := usage.Begin(ctx, false)
	defer scope.Stop()
	info, err := os.Lstat(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer scope.Directory(dir, info, usage.JobLayout(usage.Caches{}))()
	initial := scope.Snapshot().Revision
	g, _, _, response := remoteFixture(t, "go.mod")
	data, err := io.ReadAll(response)
	if err != nil {
		t.Fatal(err)
	}
	data[len(data)-1] ^= 1
	response.Reader = bytes.NewReader(data)
	if _, err := g.Open(ctx); err == nil {
		t.Fatal("corrupt pack accepted")
	}
	if scope.Snapshot().Revision == initial {
		t.Fatal("no observation or gap for failed fetch")
	}
	if _, err := os.Lstat(filepath.Join(dir, "snapshot")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("stage retained", err)
	}
}
