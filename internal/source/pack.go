package source

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"strings"

	"github.com/go-git/go-git/v5/plumbing"

	"github.com/unstablehumans/gateproof/internal/domain"
)

func (p *decodedPack) pin(ctx context.Context, want plumbing.Hash) error {
	for range len(p.objects) {
		if err := ctx.Err(); err != nil {
			return err
		}
		obj := p.objects[want]
		switch obj.kind {
		case plumbing.TagObject:
			want = firstPackHash(p.read(obj), "object ")
		case plumbing.CommitObject:
			root := firstPackHash(p.read(obj), "tree ")
			if p.objects[root].kind != plumbing.TreeObject {
				return ErrRead
			}
			p.revision, p.root = want, root
			return nil
		default:
			return ErrRead
		}
	}
	return ErrRead
}

func firstPackHash(r io.Reader, prefix string) plumbing.Hash {
	var buf [48]byte // "object ", 40 hex digits and LF
	line := buf[:len(prefix)+41]
	if _, err := io.ReadFull(r, line); err != nil || line[len(line)-1] != '\n' || !bytes.HasPrefix(line, []byte(prefix)) {
		return plumbing.ZeroHash
	}
	id := string(line[len(prefix) : len(line)-1])
	if !plumbing.IsHash(id) {
		return plumbing.ZeroHash
	}
	return plumbing.NewHash(id)
}

func (p *decodedPack) ReadConfig(ctx context.Context) ([]byte, bool, error) {
	var config packedObject
	remaining := p.maxEntries
	seen := false
	err := p.walkTree(ctx, p.root, "", func(mode, name string, child plumbing.Hash) error {
		if remaining <= 0 {
			return ErrLimit
		}
		remaining--
		if !strings.EqualFold(name, configName) {
			return nil
		}
		if seen {
			return ErrUnsafe
		}
		seen = true
		// A case variant is not the default configuration path.
		if name != configName {
			return nil
		}
		switch mode {
		case "100644", "100755":
			config = p.objects[child]
			if config.kind != plumbing.BlobObject {
				return ErrRead
			}
		case "40000", "120000", "160000":
		default:
			return ErrUnsafe
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	if config.kind != plumbing.BlobObject {
		return nil, false, nil
	}
	if config.size > configLimit {
		return nil, false, ErrLimit
	}
	data := make([]byte, int(config.size))
	if _, err := io.ReadFull(p.read(config), data); err != nil {
		return nil, false, ErrRead
	}
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	return data, true, nil
}

func (c *capture) extractPack(p *decodedPack) error {
	return c.extractTree(p, p.root, "")
}

func (c *capture) extractTree(p *decodedPack, id plumbing.Hash, dir string) error {
	return p.walkTree(c.ctx, id, dir, func(mode, name string, child plumbing.Hash) error {
		include, err := c.entry(name, mode == "40000")
		if err != nil {
			return err
		}
		if !include {
			switch mode {
			case "40000", "100644", "100755", "120000", "160000":
				return nil
			default:
				return ErrUnsafe
			}
		}
		switch mode {
		case "40000":
			return c.extractTree(p, child, name+"/")
		case "100644", "100755":
			blob := p.objects[child]
			if blob.kind != plumbing.BlobObject {
				return ErrRead
			}
			if blob.size > c.MaxBytes {
				return ErrLimit
			}
			c.MaxBytes -= blob.size
			return c.stage.Add(c.ctx, name, p.read(blob), blob.size)
		case "120000", "160000":
			// A link or submodule supplies no content to the snapshot.
			return nil
		default:
			return ErrUnsafe
		}
	})
}

// walkTree keeps only one bounded entry in memory and never decodes the
// bodies of filtered subtrees or links.
func (p *decodedPack) walkTree(ctx context.Context, id plumbing.Hash, dir string, visit func(string, string, plumbing.Hash) error) error {
	obj := p.objects[id]
	if obj.kind != plumbing.TreeObject {
		return ErrRead
	}
	r := bufio.NewReaderSize(p.read(obj), 4097)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		entry, err := r.ReadSlice(0)
		if err == io.EOF && len(entry) == 0 {
			return nil
		}
		if err != nil || len(dir)+len(entry)-1 > 4096 {
			return ErrUnsafe
		}
		mode, base, ok := strings.Cut(string(entry[:len(entry)-1]), " ")
		if !ok || strings.Contains(base, "/") || base == "." || base == ".." || !domain.ValidPath(dir+base) {
			return ErrUnsafe
		}
		var child plumbing.Hash
		if _, err := io.ReadFull(r, child[:]); err != nil {
			return ErrUnsafe
		}
		if err := visit(mode, dir+base, child); err != nil {
			return err
		}
	}
}
