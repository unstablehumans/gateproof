package source

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/unstablehumans/gateproof/internal/domain"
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

var ErrCleanup = errors.New("source: cleanup failed")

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
	if original != "" {
		rel, e := filepath.Rel(original, parent)
		if e != nil || rel == "." || filepath.IsLocal(rel) {
			return nil, ErrUnsafe
		}
	}
	pi, err := os.Stat(parent)
	if err != nil {
		return nil, ErrUnsafe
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
		return nil, ErrUnsafe
	}
	s.descriptor.Parent = identity(pi)
	s.descriptor.Root = identity(s.info)
	s.root, err = os.OpenRoot(dir)
	if err == nil {
		err = s.root.Mkdir("files", 0700)
	}
	if err != nil {
		return nil, errors.Join(ErrRead, s.Close())
	}
	return s, nil
}
func (s *stage) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return s.closeErr
	}
	s.closed = true
	if s.root != nil {
		s.closeErr = cleanup(s.root.Close())
	}
	if !s.borrowed {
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
		if err = enc.Encode(item); err != nil {
			break
		}
	}
	n, e := f.Seek(0, io.SeekCurrent)
	if errors.Join(err, e, f.Close()) != nil {
		return domain.Snapshot{}, ErrRead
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
	if err = s.readManifest(ctx); err == nil {
		err = s.Walk(ctx, func(_ string, _ int64, r io.Reader) error { _, e := io.Copy(io.Discard, r); return e })
	}
	if err != nil {
		return domain.Snapshot{}, errors.Join(err, s.Close())
	}
	return domain.Snapshot{Revision: d.Revision, View: s}, nil
}
func (s *stage) readManifest(ctx context.Context) (err error) {
	f, err := s.root.OpenFile("manifest", os.O_RDONLY|nonblock, 0)
	if err != nil {
		return ErrUnsafe
	}
	defer func() { err = errors.Join(err, cleanup(f.Close())) }()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() != s.descriptor.Length {
		return ErrUnsafe
	}
	h := sha256.New()
	if _, err = io.Copy(h, checkedReader{ctx, f}); err != nil || [32]byte(h.Sum(nil)) != s.descriptor.Digest {
		return ErrUnsafe
	}
	dec := json.NewDecoder(io.NewSectionReader(f, 0, info.Size()))
	last := ""
	for {
		var e entry
		if err = dec.Decode(&e); err == io.EOF {
			return nil
		}
		if err != nil || e.Name <= last || !domain.ValidPath(e.Name) || e.Name == "." || e.Size < 0 {
			return ErrUnsafe
		}
		last = e.Name
		s.entries = append(s.entries, e)
	}
}
func (s *stage) visit(ctx context.Context, item entry, visit func(string, int64, io.Reader) error) (err error) {
	p := "files/" + item.Name
	f, err := s.root.OpenFile(p, os.O_RDONLY|nonblock, 0)
	if err != nil {
		return ErrUnsafe
	}
	defer func() { err = errors.Join(err, cleanup(f.Close())) }()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || !singleLink(f, info) || identity(info) != item.ID || info.Size() != item.Size {
		return ErrUnsafe
	}
	h := sha256.New()
	r := io.TeeReader(checkedReader{ctx, f}, h)
	if err = visit(item.Name, item.Size, r); err != nil {
		return err
	}
	var b [1]byte
	if n, e := r.Read(b[:]); n != 0 || e != io.EOF || [32]byte(h.Sum(nil)) != item.Digest {
		return errors.Join(ErrUnsafe, ctx.Err())
	}
	return nil
}
func (s *stage) Walk(ctx context.Context, visit func(string, int64, io.Reader) error) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return ErrUnsafe
	}
	info, err := os.Lstat(s.dir)
	if err != nil || !os.SameFile(info, s.info) {
		return ErrUnsafe
	}
	count := 0
	err = fs.WalkDir(s.root.FS(), "files", func(_ string, de fs.DirEntry, e error) error {
		if e != nil || !de.IsDir() && !de.Type().IsRegular() {
			return ErrUnsafe
		}
		if !de.IsDir() {
			count++
		}
		return ctx.Err()
	})
	if err != nil || count != len(s.entries) {
		return errors.Join(err, ErrUnsafe)
	}
	for _, item := range s.entries {
		if err = s.visit(ctx, item, visit); err != nil {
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
