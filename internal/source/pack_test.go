package source

import (
	"bytes"
	"compress/zlib"
	"crypto"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/hash"
	"github.com/unstablehumans/gateproof/internal/domain"
)

type testPack struct {
	bytes.Buffer
}

func newTestPack(count uint32) *testPack {
	p := &testPack{}
	_, _ = p.WriteString("PACK")
	_, _ = p.Write(binary.BigEndian.AppendUint32(nil, 2))
	_, _ = p.Write(binary.BigEndian.AppendUint32(nil, count))
	return p
}

func (p *testPack) entry(t *testing.T, kind plumbing.ObjectType, data []byte, size int, reference []byte) plumbing.Hash {
	t.Helper()
	v := byte(kind&7)<<4 | byte(size&15)
	for size >>= 4; size > 0; size >>= 7 {
		_ = p.WriteByte(v | 128)
		v = byte(size & 127)
	}
	_ = p.WriteByte(v)
	_, _ = p.Write(reference)
	w := zlib.NewWriter(&p.Buffer)
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return plumbing.ComputeHash(kind, data)
}

func (p *testPack) finish(t *testing.T) []byte {
	t.Helper()
	h := hash.New(crypto.SHA1)
	if _, err := h.Write(p.Bytes()); err != nil {
		t.Fatal(err)
	}
	return append(bytes.Clone(p.Bytes()), h.Sum(nil)...)
}

func decodeTestPack(t *testing.T, c *capture, data []byte, id plumbing.Hash) (*decodedPack, *os.File, error) {
	t.Helper()
	f, err := os.OpenFile(filepath.Join(t.TempDir(), "pack"), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	p, err := c.decodePack(bytes.NewReader(data), id, f)
	return p, f, err
}

func TestDiskPackIntegrity(t *testing.T) {
	id, _, wire := gitFixture(t, "go.mod")
	run := func(t *testing.T, data []byte, policy Policy, want error) {
		t.Helper()
		c, cancel := policy.start(t.Context())
		defer cancel()
		_, _, err := decodeTestPack(t, c, data, plumbing.NewHash(id))
		if !errors.Is(err, want) {
			t.Fatalf("decode: got %v, want %v", err, want)
		}
	}
	t.Run("valid", func(t *testing.T) { run(t, wire, Policy{}, nil) })
	t.Run("truncated", func(t *testing.T) { run(t, wire[:len(wire)-1], Policy{}, ErrRead) })
	t.Run("trailing", func(t *testing.T) { run(t, append(bytes.Clone(wire), 0), Policy{}, ErrRead) })
	t.Run("checksum", func(t *testing.T) {
		bad := bytes.Clone(wire)
		bad[len(bad)-1] ^= 1
		run(t, bad, Policy{}, ErrRead)
	})
	t.Run("object count", func(t *testing.T) { run(t, wire, Policy{MaxEntries: 4}, ErrLimit) })
	t.Run("short output", func(t *testing.T) {
		p := newTestPack(1)
		p.entry(t, plumbing.BlobObject, []byte("a"), 2, nil)
		run(t, p.finish(t), Policy{}, ErrRead)
	})
	t.Run("bounded write", func(t *testing.T) {
		p := newTestPack(1)
		p.entry(t, plumbing.BlobObject, bytes.Repeat([]byte("a"), 1<<20), 1, nil)
		c, cancel := (Policy{}).start(t.Context())
		defer cancel()
		_, scratch, err := decodeTestPack(t, c, p.finish(t), plumbing.NewHash(id))
		pos, seekErr := scratch.Seek(0, io.SeekCurrent)
		if !errors.Is(err, ErrRead) || seekErr != nil || pos > 1 {
			t.Fatalf("decode = %v, scratch offset = %d, seek = %v", err, pos, seekErr)
		}
	})
}

func TestDiskPackForwardRefAndOffsetChain(t *testing.T) {
	p := newTestPack(5)
	base := []byte("abc")
	baseID := plumbing.ComputeHash(plumbing.BlobObject, base)
	ref := []byte{3, 4, 0x90, 3, 1, 'd'}
	refOffset := p.Len()
	p.entry(t, plumbing.REFDeltaObject, ref, len(ref), baseID[:])
	ofs := []byte{4, 5, 0x90, 4, 1, 'e'}
	offset := p.Len() - refOffset
	if offset >= 128 {
		t.Fatal("fixture exceeds one-byte OFS distance")
	}
	p.entry(t, plumbing.OFSDeltaObject, ofs, len(ofs), []byte{byte(offset & 127)})
	p.entry(t, plumbing.BlobObject, base, len(base), nil)
	result := plumbing.ComputeHash(plumbing.BlobObject, []byte("abcde"))
	tree := append([]byte("100644 .gateproof.yaml\x00"), result[:]...)
	tree = append(tree, []byte("100644 base\x00")...)
	tree = append(tree, baseID[:]...)
	treeID := p.entry(t, plumbing.TreeObject, tree, len(tree), nil)
	commit := []byte("tree " + treeID.String() + "\n")
	id := p.entry(t, plumbing.CommitObject, commit, len(commit), nil)
	wire := p.finish(t)

	expanded := int64(len(ref) + len(ofs) + len(base) + len(tree) + len(commit) + 4 + 5)
	c, cancel := (Policy{MaxBytes: expanded}).start(t.Context())
	defer cancel()
	pack, _, err := decodeTestPack(t, c, wire, id)
	if err != nil {
		t.Fatal(err)
	}
	config, present, err := pack.ReadConfig(t.Context())
	if err != nil || !present || string(config) != "abcde" || c.MaxBytes != 0 {
		t.Fatalf("config = %q, present = %t, bytes left = %d, read = %v", config, present, c.MaxBytes, err)
	}
	c.stage, err = newStage(WithParent(c.ctx, t.TempDir()), "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := c.stage.Close(); err != nil {
			t.Error(err)
		}
	}()
	c.MaxBytes = 5
	c.Include = func(string) bool { return true }
	c.selection = selectPaths(domain.Scope{Include: []string{configName}}, false)
	if err := c.extractPack(pack); err != nil || len(c.stage.entries) != 1 || c.stage.entries[0].Name != configName {
		t.Fatal(err, c.stage.entries)
	}
	limited, stop := (Policy{MaxBytes: expanded - 1}).start(t.Context())
	defer stop()
	if _, _, err := decodeTestPack(t, limited, wire, id); !errors.Is(err, ErrLimit) {
		t.Fatalf("expansion budget: %v", err)
	}
}

func TestDiskPackExtractModesAndBudget(t *testing.T) {
	blob := []byte("settings")
	blobID := plumbing.ComputeHash(plumbing.BlobObject, blob)
	for _, test := range []struct {
		name, entries    string
		want             error
		selected, budget int
	}{
		{name: "links and credentials", entries: "120000 link\n160000 submodule\n100644 .env\n100644 .gateproof.yaml\n", selected: 1, budget: len(blob)},
		{name: "unsafe mode", entries: "100644 .gateproof.yaml\n120001 invalid\n", budget: len(blob), want: ErrUnsafe},
		{name: "duplicate path", entries: "100644 file\n100755 FILE\n", budget: len(blob) * 2, want: ErrUnsafe},
		{name: "reused blob charged twice", entries: "100644 first\n100644 second\n", budget: len(blob), want: ErrLimit},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := newTestPack(3)
			p.entry(t, plumbing.BlobObject, blob, len(blob), nil)
			var tree []byte
			for line := range strings.SplitSeq(strings.TrimSuffix(test.entries, "\n"), "\n") {
				tree = append(tree, line...)
				tree = append(tree, 0)
				ref := blobID
				if strings.HasPrefix(line, "120000 ") || strings.HasPrefix(line, "160000 ") {
					ref = plumbing.ZeroHash
				}
				tree = append(tree, ref[:]...)
			}
			root := p.entry(t, plumbing.TreeObject, tree, len(tree), nil)
			commit := []byte("tree " + root.String() + "\n")
			id := p.entry(t, plumbing.CommitObject, commit, len(commit), nil)
			c, cancel := (Policy{
				Include:  func(string) bool { return true },
				MaxBytes: int64(len(blob) + len(tree) + len(commit) + test.budget),
			}).start(t.Context())
			defer cancel()
			var err error
			c.stage, err = newStage(WithParent(c.ctx, t.TempDir()), "")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := c.stage.Close(); err != nil {
					t.Error(err)
				}
			})
			pack, _, err := decodeTestPack(t, c, p.finish(t), id)
			if err != nil {
				t.Fatal(err)
			}
			if test.name == "unsafe mode" {
				c.selection = selectPaths(domain.Scope{Include: []string{configName}}, false)
			}
			if err := c.extractPack(pack); !errors.Is(err, test.want) {
				t.Fatalf("capture = %v, want %v", err, test.want)
			}
			if test.want == nil && len(c.stage.entries) != test.selected {
				t.Fatalf("selected entries = %v; want %d", c.stage.entries, test.selected)
			}
		})
	}
}

func TestDiskPackInvalidDeltas(t *testing.T) {
	tests := []struct {
		name         string
		instructions []byte
	}{
		{name: "missing delta base size", instructions: []byte{128}},
		{name: "wrong base size", instructions: []byte{2, 1, 1, 'a'}},
		{name: "result size overflow", instructions: append([]byte{3}, bytes.Repeat([]byte{255}, 10)...)},
		{name: "zero instruction", instructions: []byte{3, 0, 0}},
		{name: "missing copy operand", instructions: []byte{3, 1, 0x91}},
		{name: "copy exceeds base", instructions: []byte{3, 1, 0x91, 3, 1}},
		{name: "copy exceeds result", instructions: []byte{3, 1, 0x90, 2}},
		{name: "literal exceeds result", instructions: []byte{3, 1, 2, 'a', 'b'}},
		{name: "short literal", instructions: []byte{3, 2, 2, 'a'}},
		{name: "short result", instructions: []byte{3, 3, 2, 'a', 'b'}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := newTestPack(2)
			base := p.entry(t, plumbing.BlobObject, []byte("abc"), 3, nil)
			p.entry(t, plumbing.REFDeltaObject, test.instructions, len(test.instructions), base[:])
			c, cancel := (Policy{}).start(t.Context())
			defer cancel()
			_, scratch, err := decodeTestPack(t, c, p.finish(t), plumbing.ZeroHash)
			pos, seekErr := scratch.Seek(0, io.SeekCurrent)
			if !errors.Is(err, ErrRead) || seekErr != nil || pos > int64(3+len(test.instructions)+3) {
				t.Fatalf("decode = %v, scratch offset = %d, seek = %v", err, pos, seekErr)
			}
		})
	}
}

func TestDiskPackRejectsUnresolvedDelta(t *testing.T) {
	p := newTestPack(1)
	missing := plumbing.ComputeHash(plumbing.BlobObject, []byte("missing"))
	delta := []byte{7, 7, 0x90, 7}
	p.entry(t, plumbing.REFDeltaObject, delta, len(delta), missing[:])
	c, cancel := (Policy{}).start(t.Context())
	defer cancel()
	if _, _, err := decodeTestPack(t, c, p.finish(t), plumbing.ZeroHash); !errors.Is(err, ErrRead) {
		t.Fatalf("decode unresolved delta = %v", err)
	}
}
