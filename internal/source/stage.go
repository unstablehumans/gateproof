package source

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/execution"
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
	dir              string
	root             *os.Root
	info             os.FileInfo
	entries          []entry
	descriptor       Descriptor
	mu               sync.RWMutex
	borrowed, closed bool
	closeErr         error
	buf              []byte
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
	dir := filepath.Join(parent, "snapshot")
	if fixed {
		err = os.Mkdir(dir, 0700)
	} else {
		dir, err = os.MkdirTemp(parent, "gateproof-source-")
	}
	if err != nil {
		return nil, ErrRead
	}
	s := &stage{dir: dir, buf: make([]byte, chunk)}
	s.info, err = os.Lstat(dir)
	if err != nil || !s.info.IsDir() {
		// There is no trustworthy identity with which to remove the directory.
		return nil, errors.Join(ErrUnsafe, ErrCleanup)
	}
	s.descriptor.Parent = identity(pi)
	s.descriptor.Root = identity(s.info)
	s.root, err = os.OpenRoot(dir)
	if err == nil {
		var pinned os.FileInfo
		pinned, err = s.root.Stat(".")
		if err == nil && !os.SameFile(pinned, s.info) {
			err = ErrUnsafe
		}
	}
	if err == nil {
		err = s.root.Mkdir("files", 0700)
	}
	if err != nil {
		return nil, errors.Join(ErrRead, s.Close())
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
	if s.root != nil {
		s.closeErr = cleanup(s.root.Close())
	}
	if remove && !s.borrowed {
		info, err := os.Lstat(s.dir)
		if err != nil || !os.SameFile(info, s.info) {
			s.closeErr = ErrCleanup
		} else if os.RemoveAll(s.dir) != nil {
			s.closeErr = ErrCleanup
		}
	}
	return s.closeErr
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
	if err := s.root.MkdirAll(path.Dir(p), 0700); err != nil {
		return ErrUnsafe
	}
	f, err := s.root.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return ErrRead
	}
	h := sha256.New()
	n, err := io.CopyBuffer(io.MultiWriter(f, h), checkedReader{ctx, io.LimitReader(r, size)}, s.buf)
	info, e := f.Stat()
	closeErr := f.Close()
	if err != nil || e != nil || closeErr != nil || n != size {
		return errors.Join(ErrRead, ctx.Err())
	}
	var b [1]byte
	if n, e := io.ReadFull(r, b[:]); n != 0 || e != io.EOF {
		return ErrRead
	}
	s.entries = append(s.entries, entry{name, size, [32]byte(h.Sum(nil)), identity(info)})
	return ctx.Err()
}

func (s *stage) Seal(ctx context.Context, revision string) (domain.Snapshot, error) {
	slices.SortFunc(s.entries, func(a, b entry) int { return strings.Compare(a.Name, b.Name) })
	f, err := s.root.OpenFile("manifest", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return domain.Snapshot{}, ErrRead
	}
	h := sha256.New()
	enc := json.NewEncoder(io.MultiWriter(f, h))
	for _, item := range s.entries {
		if err = ctx.Err(); err != nil {
			break
		}
		if err = enc.Encode(item); err != nil {
			break
		}
	}
	n, e := f.Seek(0, io.SeekCurrent)
	if errors.Join(err, e, f.Close()) != nil {
		return domain.Snapshot{}, errors.Join(ErrRead, ctx.Err())
	}
	if !s.current() {
		return domain.Snapshot{}, ErrUnsafe
	}
	s.descriptor.Revision = revision
	s.descriptor.Length = n
	s.descriptor.Digest = [32]byte(h.Sum(nil))
	s.buf = nil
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
	s := &stage{dir: dir, info: info, root: root, descriptor: d, borrowed: true}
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

func (s *stage) visit(ctx context.Context, item entry, visit func(string, int64, io.Reader) error) (err error) {
	p := "files/" + item.Name
	f, info, err := s.openRegular(p)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, cleanup(f.Close())) }()
	if identity(info) != item.ID || info.Size() != item.Size {
		return ErrUnsafe
	}
	h := sha256.New()
	limited := &io.LimitedReader{R: checkedReader{ctx, f}, N: item.Size}
	r := io.TeeReader(limited, h)
	if err = visit(item.Name, item.Size, r); err != nil {
		return err
	}
	var b [1]byte
	if n, e := (checkedReader{ctx, f}).Read(b[:]); limited.N != 0 || n != 0 || e != io.EOF ||
		[32]byte(h.Sum(nil)) != item.Digest || !s.matchesRegular(p, f, info) {
		return errors.Join(ErrUnsafe, ctx.Err())
	}
	return nil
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
	for _, item := range s.entries {
		if err := s.visit(ctx, item, visit); err != nil {
			return err
		}
	}
	return ctx.Err()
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
			err := s.visit(ctx, item, func(_ string, _ int64, r io.Reader) error { _, e := b.ReadFrom(r); return e })
			return b.Bytes(), true, err
		}
	}
	return nil, false, ctx.Err()
}
