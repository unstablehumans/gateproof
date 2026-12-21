//go:build linux || darwin

package usage

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"syscall"
	"testing"
)

func TestResidentTree(t *testing.T) {
	child := exec.CommandContext(t.Context(), "/bin/cat")
	child.Env = []string{}
	input, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	child.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = child.Process.Kill(); _ = child.Wait() }()
	// Block the child on its next read so both samples observe it after exec.
	if _, err := input.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	var ready [1]byte
	if _, err := io.ReadFull(output, ready[:]); err != nil {
		t.Fatal(err)
	}
	self, err := identify(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	sub, err := identify(child.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	n, err := resident(t.Context(), []identity{self, sub})
	if err != nil || n <= 0 {
		t.Fatalf("RSS %d, %v", n, err)
	}
	t.Logf("RSS with child: %d bytes", n)
	rss, err := resident(t.Context(), []identity{sub})
	if err != nil {
		t.Fatal(err)
	}
	if rss < 0 || rss > n {
		t.Fatalf("invalid child RSS: %d of %d", rss, n)
	}
	sub.start++
	if _, err := resident(t.Context(), []identity{sub}); err == nil {
		t.Fatal("charged reused PID")
	}
	cancelled, stop := context.WithCancel(t.Context())
	stop()
	if _, err := resident(cancelled, []identity{self}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}

func TestResidentOwnership(t *testing.T) {
	root := identity{1, 1}
	tree := map[int]processRecord{1: {root, 0}, 2: {identity{2, 2}, 1}, 3: {identity{3, 3}, 2}, 4: {identity{4, 4}, 0}}
	read := func(p processRecord) (int64, error) { return int64(p.pid), nil }
	enumerate := func(context.Context) (map[int]processRecord, error) { return tree, nil }
	n, err := sampleTree(t.Context(), []identity{root, tree[2].identity}, enumerate, read)
	if err != nil || n != 6 {
		t.Fatalf("RSS=%d err=%v", n, err)
	}
	_, err = sampleTree(t.Context(), []identity{root}, enumerate, func(processRecord) (int64, error) { return 0, os.ErrPermission })
	if !errors.Is(err, os.ErrPermission) {
		t.Fatalf("denied: %v", err)
	}
	_, err = sampleTree(t.Context(), []identity{root}, enumerate, func(processRecord) (int64, error) { return 1 << 52, nil })
	if err == nil {
		t.Fatal("accepted unsafe total")
	}
	tree[2] = processRecord{identity{2, 0}, 1}
	if _, err := sampleTree(t.Context(), []identity{root}, enumerate, read); err == nil {
		t.Fatal("unknown child identity accepted")
	}
	tree[2] = processRecord{identity{2, 2}, 1}
	_, err = sampleTree(t.Context(), []identity{root}, enumerate, func(processRecord) (int64, error) { delete(tree, 3); return 1, nil })
	if err == nil {
		t.Fatal("accepted child exit during sample")
	}
}

func BenchmarkResident(b *testing.B) {
	root, err := identify(os.Getpid())
	if err != nil {
		b.Fatal(err)
	}
	roots := []identity{root}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := resident(b.Context(), roots); err != nil {
			b.Fatal(err)
		}
	}
}
