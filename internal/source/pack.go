package source

import (
	"bytes"
	"encoding/binary"
	"io"
	"strings"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/format/packfile"

	"github.com/unstablehumans/gateproof/internal/domain"
)

type object struct {
	kind plumbing.ObjectType
	data []byte
}

type objects map[plumbing.Hash]object

// Decode a non-thin pack. Charge compressed responses separately from
// inflated objects, delta instructions, reconstructed bases and selected files.
func (c *capture) unpack(r io.Reader, want plumbing.Hash) (domain.Snapshot, error) {
	sc := packfile.NewScanner(r)
	_, count, err := sc.Header()
	if err != nil {
		return domain.Snapshot{}, ErrRead
	}
	if int64(count) > int64(c.MaxEntries) {
		return domain.Snapshot{}, ErrLimit
	}
	store := objects{}
	offsets := map[int64]plumbing.Hash{}
	type delta struct {
		header packfile.ObjectHeader
		data   []byte
	}
	var pending []delta
	save := func(off int64, obj object) {
		h := plumbing.ComputeHash(obj.kind, obj.data)
		offsets[off] = h
		store[h] = obj
	}
	for range count {
		if err := c.ctx.Err(); err != nil {
			return domain.Snapshot{}, err
		}
		h, err := sc.NextObjectHeader()
		if err != nil {
			return domain.Snapshot{}, ErrRead
		}
		if h.Length < 0 || h.Length > c.MaxBytes {
			return domain.Snapshot{}, ErrLimit
		}
		c.MaxBytes -= h.Length
		var b bytes.Buffer
		n, _, err := sc.NextObject(&b)
		if err != nil || n != h.Length {
			return domain.Snapshot{}, ErrRead
		}
		switch h.Type {
		case plumbing.REFDeltaObject, plumbing.OFSDeltaObject:
			pending = append(pending, delta{*h, b.Bytes()})
		case plumbing.CommitObject, plumbing.TreeObject, plumbing.BlobObject, plumbing.TagObject:
			save(h.Offset, object{h.Type, b.Bytes()})
		default:
			return domain.Snapshot{}, ErrRead
		}
	}
	if _, err := sc.Checksum(); err != nil {
		return domain.Snapshot{}, ErrRead
	}
	// A ref delta can precede its base in the pack.
	for len(pending) > 0 {
		remaining := pending[:0]
		for _, d := range pending {
			if err := c.ctx.Err(); err != nil {
				return domain.Snapshot{}, err
			}
			ref := d.header.Reference
			if d.header.Type == plumbing.OFSDeltaObject {
				ref = offsets[d.header.OffsetReference]
			}
			base, ok := store[ref]
			if !ok {
				remaining = append(remaining, d)
				continue
			}
			size, n := binary.Uvarint(d.data)
			if n <= 0 || size != uint64(len(base.data)) {
				return domain.Snapshot{}, ErrRead
			}
			output, n := binary.Uvarint(d.data[n:])
			if n <= 0 || c.MaxBytes < 0 || output > uint64(c.MaxBytes) {
				return domain.Snapshot{}, ErrLimit
			}
			patched, err := packfile.PatchDelta(base.data, d.data)
			if err != nil || uint64(len(patched)) != output {
				return domain.Snapshot{}, ErrRead
			}
			c.MaxBytes -= int64(len(patched))
			save(d.header.Offset, object{base.kind, patched})
		}
		if len(remaining) == len(pending) {
			return domain.Snapshot{}, ErrRead
		}
		pending = remaining
	}
	for depth := 0; depth <= len(store); depth++ {
		obj := store[want]
		if obj.kind == plumbing.TagObject {
			want = firstHash(obj.data, "object ")
			continue
		}
		if obj.kind != plumbing.CommitObject {
			return domain.Snapshot{}, ErrRead
		}
		tree := firstHash(obj.data, "tree ")
		if err := c.tree(store, tree, ""); err != nil {
			return domain.Snapshot{}, err
		}
		if err := c.ctx.Err(); err != nil {
			return domain.Snapshot{}, err
		}
		return domain.Snapshot{Revision: want.String(), Files: c.files}, nil
	}
	return domain.Snapshot{}, ErrRead
}

func firstHash(data []byte, prefix string) plumbing.Hash {
	line, _, ok := bytes.Cut(data, []byte{'\n'})
	if !ok || len(line) != len(prefix)+40 || !bytes.HasPrefix(line, []byte(prefix)) {
		return plumbing.ZeroHash
	}
	id := string(line[len(prefix):])
	if !plumbing.IsHash(id) {
		return plumbing.ZeroHash
	}
	return plumbing.NewHash(id)
}

// Parse a tree entry at a time. Never materialize repository-controlled
// symlinks, submodules or repository administration data.
func (c *capture) tree(store objects, id plumbing.Hash, dir string) error {
	obj := store[id]
	if obj.kind != plumbing.TreeObject {
		return ErrRead
	}
	data := obj.data
	for len(data) > 0 {
		entry, rest, ok := bytes.Cut(data, []byte{0})
		var child plumbing.Hash
		if !ok || len(rest) < len(child) || len(dir)+len(entry) > 4096 {
			return ErrUnsafe
		}
		copy(child[:], rest)
		data = rest[len(child):]
		mode, base, ok := strings.Cut(string(entry), " ")
		if !ok || strings.Contains(base, "/") || base == "." || base == ".." || base == "" {
			return ErrUnsafe
		}
		name := dir + base
		include, err := c.entry(name, mode == "40000")
		if err != nil {
			return err
		}
		if !include {
			continue
		}
		switch mode {
		case "40000":
			if err := c.tree(store, child, name+"/"); err != nil {
				return err
			}
		case "100644", "100755":
			blob := store[child]
			if blob.kind != plumbing.BlobObject {
				return ErrRead
			}
			if err := c.add(name, blob.data); err != nil {
				return err
			}
		case "120000", "160000":
			continue
		default:
			return ErrUnsafe
		}
	}
	return nil
}
