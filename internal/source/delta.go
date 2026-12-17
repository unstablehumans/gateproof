package source

import (
	"bufio"
	"encoding/binary"
	"io"
	"math"

	"github.com/go-git/go-git/v5/plumbing"
)

// Patch one disk-backed representation using the Git copy/literal format.
func (d *packDecoder) patch(base, instructions packedObject) (packedObject, plumbing.Hash, error) {
	zero := plumbing.ZeroHash
	r := bufio.NewReader(d.pack.read(instructions))
	baseSize, err := binary.ReadUvarint(r)
	if err != nil || baseSize > math.MaxInt64 || int64(baseSize) != base.size {
		return packedObject{}, zero, ErrRead
	}
	resultSize, err := binary.ReadUvarint(r)
	if err != nil {
		return packedObject{}, zero, ErrRead
	}
	if resultSize > math.MaxInt64 || int64(resultSize) > d.capture.MaxBytes {
		return packedObject{}, zero, ErrLimit
	}
	out, err := d.writer(base.kind, int64(resultSize))
	if err != nil {
		return packedObject{}, zero, err
	}
	for {
		if err := d.capture.ctx.Err(); err != nil {
			return packedObject{}, zero, err
		}
		op, err := r.ReadByte()
		if err == io.EOF {
			return out.finish()
		}
		if err != nil || op == 0 {
			return packedObject{}, zero, ErrRead
		}
		src, n, err := deltaInput(op, r, d.pack, base)
		if err != nil || n > out.remaining {
			return packedObject{}, zero, ErrRead
		}
		if written, err := io.CopyBuffer(out, src, d.buffer); err != nil || written != n {
			return packedObject{}, zero, packReadError(err)
		}
	}
}

func deltaInput(op byte, r *bufio.Reader, pack *decodedPack, base packedObject) (io.Reader, int64, error) {
	if op&128 == 0 {
		return io.LimitReader(r, int64(op)), int64(op), nil
	}
	offset, err := deltaArgument(r, op&15)
	if err != nil {
		return nil, 0, err
	}
	size, err := deltaArgument(r, (op>>4)&7)
	if err != nil {
		return nil, 0, err
	}
	if size == 0 {
		size = 64 << 10
	}
	if offset > base.size || size > base.size-offset {
		return nil, 0, ErrRead
	}
	return io.NewSectionReader(pack.scratch, base.offset+offset, size), size, nil
}

func deltaArgument(r io.ByteReader, flags byte) (int64, error) {
	var value int64
	for shift := uint(0); flags != 0; flags, shift = flags>>1, shift+8 {
		if flags&1 == 0 {
			continue
		}
		b, err := r.ReadByte()
		if err != nil {
			return 0, ErrRead
		}
		value |= int64(b) << shift
	}
	return value, nil
}
