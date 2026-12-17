package source

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"context"
	"crypto"
	"encoding/binary"
	"errors"
	"hash"
	"io"
	"math"
	"os"
	"strconv"

	"github.com/go-git/go-git/v5/plumbing"
	githash "github.com/go-git/go-git/v5/plumbing/hash"
	"github.com/unstablehumans/gateproof/internal/storage"
)

const packBufferSize = 64 << 10

type packedObject struct {
	kind         plumbing.ObjectType
	offset, size int64
}

type decodedPack struct {
	scratch    *os.File
	objects    map[plumbing.Hash]packedObject
	revision   plumbing.Hash
	root       plumbing.Hash
	maxEntries int
}

func (p *decodedPack) read(obj packedObject) *io.SectionReader {
	return io.NewSectionReader(p.scratch, obj.offset, obj.size)
}

// packInput hashes bytes consumed from the buffered input. Reading the
// trailer directly from in skips hashing it and preserves any read-ahead.
type packInput struct {
	in      *bufio.Reader
	digest  hash.Hash
	offset  int64
	pending [packBufferSize]byte
	used    int
}

func (r *packInput) Read(p []byte) (int, error) {
	n, err := r.in.Read(p)
	r.flush()
	_, _ = r.digest.Write(p[:n])
	r.offset += int64(n)
	return n, err
}

func (r *packInput) ReadByte() (byte, error) {
	b, err := r.in.ReadByte()
	if err == nil {
		r.pending[r.used] = b
		r.used++
		if r.used == len(r.pending) {
			r.flush()
		}
		r.offset++
	}
	return b, err
}

func (r *packInput) flush() {
	if r.used > 0 {
		_, _ = r.digest.Write(r.pending[:r.used])
		r.used = 0
	}
}

type packBase struct {
	id     plumbing.Hash
	offset int64
}

type packDelta struct {
	target int64
	body   packedObject
}

type packDecoder struct {
	capture *capture
	pack    *decodedPack
	input   *packInput
	output  int64
	byOff   map[int64]packedObject
	waiting map[packBase][]packDelta
	buffer  []byte
	inflate io.ReadCloser
}

func (c *capture) decodePack(r io.Reader, want plumbing.Hash, scratch *os.File) (*decodedPack, error) {
	input := &packInput{in: bufio.NewReaderSize(r, packBufferSize), digest: githash.New(crypto.SHA1)}
	var header [12]byte
	if _, err := io.ReadFull(input, header[:]); err != nil {
		return nil, packReadError(err)
	}
	version := binary.BigEndian.Uint32(header[4:8])
	if string(header[:4]) != "PACK" || (version != 2 && version != 3) {
		return nil, ErrRead
	}
	count := binary.BigEndian.Uint32(header[8:])
	if int64(count) > int64(c.MaxEntries) {
		return nil, ErrLimit
	}
	d := packDecoder{
		capture: c,
		pack:    &decodedPack{scratch: scratch, objects: make(map[plumbing.Hash]packedObject), maxEntries: c.MaxEntries},
		input:   input,
		byOff:   make(map[int64]packedObject),
		waiting: make(map[packBase][]packDelta),
		buffer:  make([]byte, packBufferSize),
	}
	if err := d.decode(count); err != nil {
		return nil, err
	}
	if err := d.pack.pin(c.ctx, want); err != nil {
		return nil, err
	}
	return d.pack, nil
}

func (d *packDecoder) decode(count uint32) (err error) {
	defer func() {
		if d.inflate != nil {
			if closeErr := d.inflate.Close(); closeErr != nil {
				err = errors.Join(err, ErrRead)
			}
		}
	}()
	for range count {
		if err := d.capture.ctx.Err(); err != nil {
			return err
		}
		if err := d.next(); err != nil {
			return err
		}
	}
	var checksum plumbing.Hash
	if _, err := io.ReadFull(d.input.in, checksum[:]); err != nil {
		return packReadError(err)
	}
	d.input.flush()
	if !bytes.Equal(checksum[:], d.input.digest.Sum(nil)) {
		return ErrRead
	}
	if _, err := d.input.in.ReadByte(); err != io.EOF {
		return packReadError(err)
	}
	if len(d.waiting) != 0 {
		return ErrRead
	}
	return d.capture.ctx.Err()
}

func packReadError(err error) error {
	if errors.Is(err, storage.ErrLimit) || errors.Is(err, ErrLimit) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return ErrRead
}

func (d *packDecoder) next() error {
	pos := d.input.offset
	kind, size, err := packObjectHeader(d.input)
	if err != nil {
		return err
	}
	key := packBase{}
	switch kind {
	case plumbing.CommitObject, plumbing.TreeObject, plumbing.BlobObject, plumbing.TagObject:
	case plumbing.REFDeltaObject:
		if _, err := io.ReadFull(d.input, key.id[:]); err != nil {
			return packReadError(err)
		}
	case plumbing.OFSDeltaObject:
		dist, err := packOffsetDistance(d.input)
		if err != nil {
			return err
		}
		if dist > pos-12 {
			return ErrRead
		}
		key.offset = pos - dist
	default:
		return ErrRead
	}
	out, err := d.writer(kind, size)
	if err != nil {
		return err
	}
	if d.inflate == nil {
		d.inflate, err = zlib.NewReader(d.input)
	} else {
		err = d.inflate.(zlib.Resetter).Reset(d.input, nil)
	}
	if err != nil {
		return packReadError(err)
	}
	if _, err := io.CopyBuffer(out, d.inflate, d.buffer); err != nil {
		return packReadError(err)
	}
	obj, id, err := out.finish()
	if err != nil {
		return err
	}
	if kind != plumbing.REFDeltaObject && kind != plumbing.OFSDeltaObject {
		return d.resolve(pos, obj, id)
	}
	base, ok := d.pack.objects[key.id]
	if kind == plumbing.OFSDeltaObject {
		base, ok = d.byOff[key.offset]
	}
	if !ok {
		d.waiting[key] = append(d.waiting[key], packDelta{target: pos, body: obj})
		return nil
	}
	obj, id, err = d.patch(base, obj)
	if err != nil {
		return err
	}
	return d.resolve(pos, obj, id)
}

func packObjectHeader(r io.ByteReader) (plumbing.ObjectType, int64, error) {
	b, err := r.ReadByte()
	if err != nil {
		return 0, 0, packReadError(err)
	}
	kind := plumbing.ObjectType((b >> 4) & 7)
	size := int64(b & 15)
	for shift := uint(4); b&128 != 0; shift += 7 {
		b, err = r.ReadByte()
		if err != nil {
			return 0, 0, packReadError(err)
		}
		part := int64(b & 127)
		if shift >= 63 || part > math.MaxInt64>>shift {
			return 0, 0, ErrRead
		}
		size |= part << shift
	}
	return kind, size, nil
}

func packOffsetDistance(r io.ByteReader) (int64, error) {
	b, err := r.ReadByte()
	if err != nil {
		return 0, packReadError(err)
	}
	dist := int64(b & 127)
	for b&128 != 0 {
		b, err = r.ReadByte()
		if err != nil {
			return 0, packReadError(err)
		}
		if dist >= math.MaxInt64>>7 {
			return 0, ErrRead
		}
		dist = ((dist + 1) << 7) | int64(b&127)
	}
	if dist == 0 {
		return 0, ErrRead
	}
	return dist, nil
}

type readyPackDelta struct {
	delta packDelta
	base  packedObject
}

// Resolve each reference once as its base becomes available. The work queue
// holds metadata only and avoids recursion for deep forward chains.
func (d *packDecoder) resolve(pos int64, obj packedObject, id plumbing.Hash) error {
	queue := d.register(nil, pos, obj, id)
	for i := 0; i < len(queue); i++ {
		next := queue[i]
		obj, id, err := d.patch(next.base, next.delta.body)
		if err != nil {
			return err
		}
		queue = d.register(queue, next.delta.target, obj, id)
	}
	return nil
}

func (d *packDecoder) register(queue []readyPackDelta, pos int64, obj packedObject, id plumbing.Hash) []readyPackDelta {
	d.byOff[pos] = obj
	d.pack.objects[id] = obj
	for _, key := range [...]packBase{{offset: pos}, {id: id}} {
		for _, delta := range d.waiting[key] {
			queue = append(queue, readyPackDelta{delta: delta, base: obj})
		}
		delete(d.waiting, key)
	}
	return queue
}

type packWriter struct {
	ctx       context.Context
	file      *os.File
	digest    hash.Hash
	obj       packedObject
	remaining int64
	budget    *storage.Budget
	charge    *storage.Charge
}

func (d *packDecoder) writer(kind plumbing.ObjectType, size int64) (*packWriter, error) {
	if size > d.capture.MaxBytes {
		return nil, ErrLimit
	}
	b := storage.From(d.capture.ctx)
	c := d.capture.scratchCharge
	if err := reserveExtent(b, c, d.output, size); err != nil {
		return nil, err
	}
	d.capture.MaxBytes -= size
	w := &packWriter{
		ctx: d.capture.ctx, file: d.pack.scratch, budget: b, charge: c,
		obj: packedObject{kind: kind, offset: d.output, size: size}, remaining: size,
	}
	d.output += size
	if kind != plumbing.REFDeltaObject && kind != plumbing.OFSDeltaObject {
		w.digest = githash.New(crypto.SHA1)
		_, _ = io.WriteString(w.digest, kind.String()+" "+strconv.FormatInt(size, 10)+"\x00")
	}
	return w, nil
}

func (w *packWriter) Write(data []byte) (int, error) {
	if err := w.ctx.Err(); err != nil {
		return 0, err
	}
	if int64(len(data)) > w.remaining {
		return 0, ErrRead
	}
	n, err := w.file.Write(data)
	if err != nil {
		return n, diskError(w.budget, err, ErrRead)
	}
	w.remaining -= int64(n)
	if w.digest != nil {
		_, _ = w.digest.Write(data[:n])
	}
	return n, nil
}

func (w *packWriter) finish() (packedObject, plumbing.Hash, error) {
	var id plumbing.Hash
	if w.remaining != 0 {
		return packedObject{}, id, ErrRead
	}
	if w.charge != nil {
		info, err := w.file.Stat()
		if err != nil {
			return packedObject{}, id, w.budget.Fail(storage.ErrLimit)
		}
		if err := w.charge.ObserveFile(info); err != nil {
			return packedObject{}, id, err
		}
	}
	if w.digest != nil {
		copy(id[:], w.digest.Sum(nil))
	}
	return w.obj, id, w.ctx.Err()
}
