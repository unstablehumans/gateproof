package source

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"maps"
	"slices"

	"github.com/unstablehumans/gateproof/internal/domain"
)

// Binding identifies reviewed inputs independently of temporary storage IDs.
// Sealed manifests are already sorted and Borrow verifies their content.
func Binding(ctx context.Context, snap domain.Snapshot, scope domain.Scope, explicit string) ([32]byte, error) {
	h := sha256.New()
	count := func(n uint64) { h.Write(binary.BigEndian.AppendUint64(nil, n)) }
	frame := func(b []byte) { count(uint64(len(b))); h.Write(b) }
	frame([]byte(snap.Revision))
	if explicit != "" {
		frame([]byte("explicit"))
		frame([]byte(explicit))
	} else {
		data, present, err := snap.ReadConfig(ctx)
		if err != nil {
			return [32]byte{}, err
		}
		if !present {
			return [32]byte{}, ErrUnsafe
		}
		frame([]byte("repository"))
		frame(data)
	}
	for _, list := range [][]string{scope.Include, scope.Exclude} {
		count(uint64(len(list)))
		for _, path := range list {
			frame([]byte(path))
		}
	}
	file := func(name string, digest [32]byte) { frame([]byte(name)); frame(digest[:]) }
	switch tree := snap.View.(type) {
	case *stage:
		for _, e := range tree.entries {
			file(e.Name, e.Digest)
		}
	case nil:
		for _, name := range slices.Sorted(maps.Keys(snap.Files)) {
			file(name, sha256.Sum256(snap.Files[name]))
		}
	default:
		return [32]byte{}, ErrUnsafe
	}
	return [32]byte(h.Sum(nil)), ctx.Err()
}
