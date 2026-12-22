package source

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/storage"
	"github.com/unstablehumans/gateproof/internal/usage"
)

const configName = ".gateproof.yaml"
const configLimit = 1 << 20
const chunk = 64 << 10

type parentKey struct{}

func WithParent(ctx context.Context, dir string) context.Context {
	return context.WithValue(ctx, parentKey{}, dir)
}

type entry struct {
	Name   string
	Size   int64
	Digest [32]byte
	ID     string
}
type Descriptor struct {
	Parent, Root string
	Revision     string
	Digest       [32]byte
	Length       int64
}
type stage struct {
	unregister       func()
	dir              string
	root             *os.Root
	info             os.FileInfo
	entries          []entry
	descriptor       Descriptor
	mu               sync.RWMutex
	borrowed, closed bool
	closeErr         error
	writeCloseErr    error
	buf              []byte
	budget           *storage.Budget
	charge           *storage.Charge
	workspaceBytes   int64
	dirs             map[string]bool
}

var ErrCleanup = execution.ErrCleanup

func cleanup(err error) error {
	if err != nil {
		return ErrCleanup
	}
	return nil
}

func newStage(ctx context.Context, original string) (*stage, error) {
	parent, fixed := ctx.Value(parentKey{}).(string)
	if !fixed {
		parent = os.TempDir()
	}
	parent, err := filepath.Abs(parent)
	if err != nil {
		return nil, ErrUnsafe
	}
	parent, err = filepath.EvalSymlinks(parent)
	if err != nil {
		return nil, ErrUnsafe
	}
	pi, err := os.Stat(parent)
	if err != nil || !pi.IsDir() {
		return nil, ErrUnsafe
	}
	if original != "" {
		if err := outsideSource(parent, pi, original); err != nil {
			return nil, err
		}
	}
	budget := storage.From(ctx)
	if err := budget.Check(parent); err != nil {
		return nil, err
	}
	charge := budget.NewCharge()
	if err := charge.Entry(0); err != nil {
		return nil, errors.Join(err, charge.Release(nil))
	}
	dir := filepath.Join(parent, "snapshot")
	if fixed {
		err = os.Mkdir(dir, 0700)
	} else {
		dir, err = os.MkdirTemp(parent, "gateproof-source-")
	}
	if err != nil {
		return nil, errors.Join(diskError(budget, err, ErrRead), charge.Release(nil))
	}
	s := &stage{dir: dir, buf: make([]byte, chunk), budget: budget, charge: charge, dirs: make(map[string]bool)}
	s.info, err = os.Lstat(dir)
	if err != nil || !s.info.IsDir() {
		// There is no trustworthy identity with which to remove the directory.
		return nil, errors.Join(ErrUnsafe, charge.Release(ErrCleanup))
	}
	if !fixed {
		s.unregister = usage.From(ctx).Directory(dir, s.info, usage.StageLayout())
	}
	if err := charge.Materialize(s.info); err != nil {
		return nil, errors.Join(err, s.Close())
	}
	s.descriptor.Parent = identity(pi)
	s.descriptor.Root = identity(s.info)
	s.root, err = os.OpenRoot(dir)
	if err != nil {
		return nil, errors.Join(diskError(budget, err, ErrRead), s.Close())
	}
	pinned, err := s.root.Stat(".")
	if err != nil || !os.SameFile(pinned, s.info) {
		return nil, errors.Join(ErrUnsafe, s.Close())
	}
	if err = s.ensureDir("."); err != nil {
		return nil, errors.Join(err, s.Close())
	}
	return s, nil
}

// Compare identities because path spelling can differ for the same directory
// on case-insensitive filesystems, even after resolving symbolic links.
func outsideSource(parent string, info os.FileInfo, original string) error {
	source, err := os.Stat(original)
	if err != nil || !source.IsDir() {
		return ErrUnsafe
	}
	for {
		if os.SameFile(info, source) {
			return ErrUnsafe
		}
		ancestor := filepath.Dir(parent)
		if parent == ancestor {
			return nil
		}
		parent = ancestor
		info, err = os.Stat(parent)
		if err != nil || !info.IsDir() {
			return ErrUnsafe
		}
	}
}

// AbandonOwner releases local handles when a runner lease cannot be
// reacquired. Startup recovery owns removal once that lease drains.
func AbandonOwner(snapshot domain.Snapshot) error {
	if s, ok := snapshot.View.(*stage); ok {
		return s.close(false)
	}
	return snapshot.Close()
}

func (s *stage) Close() error { return s.close(true) }

func (s *stage) close(remove bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return s.closeErr
	}
	s.closed = true
	if s.unregister != nil {
		defer s.unregister()
	}
	if s.root != nil {
		s.closeErr = cleanup(s.root.Close())
	}
	if !s.borrowed && remove {
		info, err := os.Lstat(s.dir)
		if err != nil || !os.SameFile(info, s.info) {
			s.closeErr = ErrCleanup
		} else if os.RemoveAll(s.dir) != nil {
			s.closeErr = ErrCleanup
		}
	}
	s.closeErr = errors.Join(s.closeErr, s.writeCloseErr)
	if !s.borrowed {
		if !remove {
			// A recovery owner still needs to remove the directory.
			_ = s.charge.Release(ErrCleanup)
			return s.closeErr
		}
		s.closeErr = s.charge.Release(s.closeErr)
	}
	return s.closeErr
}

// WorkspaceBytes is the estimated storage for the selected files and their
// directory tree, excluding the snapshot manifest and staging metadata.
func (s *stage) WorkspaceBytes() int64 { return s.workspaceBytes }

func (s *stage) addWorkspaceEntry(size int64) error {
	cost, err := s.budget.Estimate(size)
	if err != nil {
		return err
	}
	if cost > math.MaxInt64-s.workspaceBytes {
		return storage.ErrLimit
	}
	s.workspaceBytes += cost
	return nil
}

func (s *stage) ensureDir(dir string) error {
	if s.dirs[dir] {
		return nil
	}
	if dir != "." {
		if err := s.ensureDir(path.Dir(dir)); err != nil {
			return err
		}
	}
	if err := s.charge.Entry(0); err != nil {
		return err
	}
	name := path.Join("files", dir)
	if err := s.root.Mkdir(name, 0700); err != nil {
		return diskError(s.budget, err, ErrUnsafe)
	}
	info, err := s.root.Lstat(name)
	if err != nil || !info.IsDir() {
		return ErrUnsafe
	}
	if err := s.charge.Materialize(info); err != nil {
		return err
	}
	if err := s.addWorkspaceEntry(0); err != nil {
		return err
	}
	s.dirs[dir] = true
	return nil
}

type checkedReader struct {
	ctx context.Context
	r   io.Reader
}

func (r checkedReader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(b[:min(len(b), chunk)])
}

func (s *stage) Add(ctx context.Context, name string, r io.Reader, size int64) error {
	if size < 0 || !domain.ValidPath(name) || name == "." {
		return ErrUnsafe
	}
	p := "files/" + name
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.ensureDir(path.Dir(name)); err != nil {
		return err
	}
	if err := s.charge.Entry(size); err != nil {
		return err
	}
	f, err := s.root.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return diskError(s.budget, err, ErrRead)
	}
	h := sha256.New()
	n, err := io.CopyBuffer(io.MultiWriter(f, h), checkedReader{ctx, io.LimitReader(r, size)}, s.buf)
	info, e := f.Stat()
	closeErr := f.Close()
	var accountErr error
	if e == nil {
		accountErr = s.charge.Materialize(info)
	}
	if closeErr != nil {
		s.writeCloseErr = s.charge.Release(ErrCleanup)
	}
	if err != nil || e != nil || closeErr != nil || n != size || accountErr != nil {
		return errors.Join(ErrRead, ctx.Err(), diskError(s.budget, err, nil), diskError(s.budget, closeErr, nil), cleanup(closeErr), accountErr)
	}
	var b [1]byte
	if n, e := io.ReadFull(r, b[:]); n != 0 || e != io.EOF {
		return ErrRead
	}
	if err := s.addWorkspaceEntry(size); err != nil {
		return err
	}
	s.entries = append(s.entries, entry{name, size, [32]byte(h.Sum(nil)), identity(info)})
	return ctx.Err()
}

func (s *stage) Seal(ctx context.Context, revision string) (domain.Snapshot, error) {
	slices.SortFunc(s.entries, func(a, b entry) int { return strings.Compare(a.Name, b.Name) })
	if err := s.charge.Entry(0); err != nil {
		return domain.Snapshot{}, err
	}
	f, err := s.root.OpenFile("manifest", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return domain.Snapshot{}, diskError(s.budget, err, ErrRead)
	}
	h := sha256.New()
	out := extentWriter{budget: s.budget, charge: s.charge, file: f}
	enc := json.NewEncoder(io.MultiWriter(&out, h))
	for _, item := range s.entries {
		if err = ctx.Err(); err != nil {
			break
		}
		if err = enc.Encode(item); err != nil {
			break
		}
	}
	closeErr := f.Close()
	if closeErr != nil {
		s.writeCloseErr = s.charge.Release(ErrCleanup)
	}
	if err != nil || closeErr != nil {
		return domain.Snapshot{}, errors.Join(ErrRead, ctx.Err(), diskError(s.budget, err, nil), diskError(s.budget, closeErr, nil), cleanup(closeErr))
	}
	if !s.current() {
		return domain.Snapshot{}, ErrUnsafe
	}
	if err = s.charge.Observe(s.dir); err != nil {
		return domain.Snapshot{}, err
	}
	s.descriptor.Revision = revision
	s.descriptor.Length = out.offset
	s.descriptor.Digest = [32]byte(h.Sum(nil))
	s.buf = nil
	s.dirs = nil
	if err = ctx.Err(); err != nil {
		return domain.Snapshot{}, err
	}
	return domain.Snapshot{Revision: revision, View: s}, nil
}

func Describe(s domain.Snapshot) (Descriptor, error) {
	tree, ok := s.View.(*stage)
	if !ok || s.Revision != tree.descriptor.Revision {
		return Descriptor{}, ErrUnsafe
	}
	return tree.descriptor, nil
}

func Borrow(ctx context.Context, parent string, d Descriptor) (domain.Snapshot, error) {
	pi, err := os.Lstat(parent)
	if err != nil || !pi.IsDir() || identity(pi) != d.Parent {
		return domain.Snapshot{}, ErrUnsafe
	}
	dir := filepath.Join(parent, "snapshot")
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || identity(info) != d.Root {
		return domain.Snapshot{}, ErrUnsafe
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return domain.Snapshot{}, ErrRead
	}
	s := &stage{dir: dir, info: info, root: root, descriptor: d, borrowed: true, budget: storage.From(ctx)}
	pinned, err := root.Stat(".")
	if err != nil || !os.SameFile(pinned, info) {
		return domain.Snapshot{}, errors.Join(ErrUnsafe, s.Close())
	}
	if err = s.readManifest(ctx); err == nil {
		err = s.Walk(ctx, func(_ string, _ int64, r io.Reader) error { _, e := io.Copy(io.Discard, r); return e })
	}
	if err != nil {
		return domain.Snapshot{}, errors.Join(err, s.Close())
	}
	return domain.Snapshot{Revision: d.Revision, View: s}, nil
}

func (s *stage) readManifest(ctx context.Context) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	const name = "manifest"
	f, info, err := s.openRegular(name)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, cleanup(f.Close())) }()
	if info.Size() != s.descriptor.Length {
		return ErrUnsafe
	}
	h := sha256.New()
	r := &io.LimitedReader{R: checkedReader{ctx, f}, N: s.descriptor.Length}
	dec := json.NewDecoder(io.TeeReader(r, h))
	var entries []entry
	last := ""
	for {
		var e entry
		if err = dec.Decode(&e); err == io.EOF {
			break
		}
		if err != nil || e.Name <= last || !domain.ValidPath(e.Name) || e.Name == "." || e.Size < 0 {
			return errors.Join(ErrUnsafe, ctx.Err())
		}
		last = e.Name
		entries = append(entries, e)
	}
	if r.N != 0 || [32]byte(h.Sum(nil)) != s.descriptor.Digest {
		return ErrUnsafe
	}
	var extra [1]byte
	if n, e := (checkedReader{ctx, f}).Read(extra[:]); n != 0 || e != io.EOF {
		return errors.Join(ErrUnsafe, ctx.Err())
	}
	if !s.matchesRegular(name, f, info) {
		return ErrUnsafe
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	// Include each selected file and each distinct workspace directory.
	dirs := map[string]bool{}
	for _, item := range entries {
		if err := s.addWorkspaceEntry(item.Size); err != nil {
			return err
		}
		for dir := path.Dir(item.Name); !dirs[dir]; dir = path.Dir(dir) {
			dirs[dir] = true
			if err := s.addWorkspaceEntry(0); err != nil {
				return err
			}
			if dir == "." {
				break
			}
		}
	}
	if !dirs["."] {
		if err := s.addWorkspaceEntry(0); err != nil {
			return err
		}
	}
	s.entries = entries
	return nil
}

func (s *stage) openRegular(name string) (*os.File, os.FileInfo, error) {
	info, err := s.root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		return nil, nil, ErrUnsafe
	}
	f, err := s.root.OpenFile(name, os.O_RDONLY|nonblock, 0)
	if err != nil {
		return nil, nil, ErrUnsafe
	}
	if !s.matchesRegular(name, f, info) {
		return nil, nil, errors.Join(ErrUnsafe, cleanup(f.Close()))
	}
	return f, info, nil
}

func (s *stage) matchesRegular(name string, f *os.File, before os.FileInfo) bool {
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !singleLink(f, opened) ||
		!os.SameFile(opened, before) || opened.Size() != before.Size() {
		return false
	}
	current, err := s.root.Lstat(name)
	return err == nil && current.Mode().IsRegular() && current.Size() == before.Size() && os.SameFile(current, opened)
}

// A walk pins one parent per stream. Siblings share the checked directory
// handle, while the final component is opened without following links.
func visitFile(ctx context.Context, dir *os.Root, item entry, visit func(string, int64, io.Reader) error) (err error) {
	base := path.Base(item.Name)
	f, err := dir.OpenFile(base, os.O_RDONLY|nonblock, 0)
	if err != nil {
		return ErrUnsafe
	}
	defer func() { err = errors.Join(err, cleanup(f.Close())) }()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || !singleLink(f, info) || identity(info) != item.ID || info.Size() != item.Size {
		return ErrUnsafe
	}
	h := sha256.New()
	limited := &io.LimitedReader{R: checkedReader{ctx, f}, N: item.Size}
	if err = visit(item.Name, item.Size, io.TeeReader(limited, h)); err != nil {
		return err
	}
	current, e := dir.Lstat(base)
	if e != nil || !os.SameFile(info, current) || current.Size() != item.Size || !singleLink(f, current) || limited.N != 0 || [32]byte(h.Sum(nil)) != item.Digest {
		return ErrUnsafe
	}
	return ctx.Err()
}

func (s *stage) stream(ctx context.Context, first, stride int, visit func(string, int64, io.Reader) error) (err error) {
	var dir *os.Root
	var parent string
	defer func() {
		if dir != nil {
			err = errors.Join(err, cleanup(dir.Close()))
		}
	}()
	for i := first; i < len(s.entries); i += stride {
		if err = ctx.Err(); err != nil {
			return err
		}
		item := s.entries[i]
		if next := path.Dir(item.Name); parent != next {
			if dir != nil {
				e := dir.Close()
				dir = nil
				if e != nil {
					return ErrCleanup
				}
			}
			parent = next
			dir, err = s.root.OpenRoot(path.Join("files", parent))
			if err != nil {
				return ErrUnsafe
			}
		}
		if err = visitFile(ctx, dir, item, visit); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func (s *stage) current() bool {
	info, err := os.Lstat(s.dir)
	return err == nil && os.SameFile(info, s.info)
}

// Reject extra files and links without buffering an entire directory.
func (s *stage) countFiles(ctx context.Context, dir string, remaining *int) (err error) {
	f, err := s.root.OpenFile(dir, os.O_RDONLY|nonblock, 0)
	if err != nil {
		return ErrUnsafe
	}
	defer func() { err = errors.Join(err, cleanup(f.Close())) }()
	for {
		if err = ctx.Err(); err != nil {
			return err
		}
		batch, e := f.ReadDir(64)
		if e == io.EOF {
			return nil
		}
		if e != nil {
			return ErrUnsafe
		}
		for _, de := range batch {
			switch {
			case de.IsDir():
				if err = s.countFiles(ctx, path.Join(dir, de.Name()), remaining); err != nil {
					return err
				}
			case de.Type().IsRegular() && *remaining > 0:
				*remaining--
			default:
				return ErrUnsafe
			}
		}
	}
}

func (s *stage) Walk(ctx context.Context, visit func(string, int64, io.Reader) error) error {
	return s.walk(ctx, visit, false)
}

func (s *stage) WalkIndependent(ctx context.Context, visit func(string, int64, io.Reader) error) error {
	return s.walk(ctx, visit, true)
}

func (s *stage) walk(ctx context.Context, visit func(string, int64, io.Reader) error, independent bool) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return ErrUnsafe
	}
	if !s.current() {
		return ErrUnsafe
	}
	remaining := len(s.entries)
	if err := s.countFiles(ctx, "files", &remaining); err != nil || remaining != 0 {
		return errors.Join(err, ErrUnsafe)
	}
	// Use up to four streams for large files and two for small files.
	// A single stream avoids goroutines
	// for small inputs and keeps path order deterministic when requested.
	var total int64
	large := 0
	if independent {
		for _, e := range s.entries {
			total += e.Size
			if e.Size >= 1<<20 {
				large++
			}
		}
	}
	if total < chunk || len(s.entries) < 2 {
		return s.stream(ctx, 0, 1, visit)
	}
	parent := ctx
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	streams := 2
	if large >= 4 {
		streams = 4
	}
	done := make(chan error, streams-1)
	run := func(first int) error {
		err := s.stream(ctx, first, streams, visit)
		if err != nil {
			// Sibling cancellation is internal. Keep the originating failure and
			// any close failure without manufacturing a user interruption.
			if errors.Is(err, context.Canceled) && parent.Err() == nil && ctx.Err() != nil {
				if errors.Is(err, ErrCleanup) {
					return ErrCleanup
				}
				return nil
			}
			stop()
		}
		return err
	}
	for i := 1; i < streams; i++ {
		go func() { done <- run(i) }()
	}
	err := run(0)
	for i := 1; i < streams; i++ {
		err = errors.Join(err, <-done)
	}
	return err
}

func (s *stage) ReadConfig(ctx context.Context) ([]byte, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return nil, false, ErrUnsafe
	}
	for _, item := range s.entries {
		if item.Name == configName {
			if item.Size > configLimit {
				return nil, false, ErrLimit
			}
			var b bytes.Buffer
			dir, err := s.root.OpenRoot("files")
			if err != nil {
				return nil, false, ErrUnsafe
			}
			err = visitFile(ctx, dir, item, func(_ string, _ int64, r io.Reader) error { _, e := b.ReadFrom(r); return e })
			return b.Bytes(), true, errors.Join(err, cleanup(dir.Close()))
		}
	}
	return nil, false, ctx.Err()
}
