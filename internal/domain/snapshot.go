package domain

import (
	"bytes"
	"context"
	"errors"
	"io"
	"maps"
	"slices"
)

// Session resolves one source. Close releases acquisition resources even when
// Capture fails. The caller owns a successful snapshot independently.
type Session interface {
	ReadConfig(context.Context) ([]byte, bool, error)
	Capture(context.Context, Scope) (Snapshot, error)
	Close() error
}

// View lends a checked stream for the duration of each callback.
type View interface {
	Walk(context.Context, func(string, int64, io.Reader) error) error
	ReadConfig(context.Context) ([]byte, bool, error)
	Close() error
}

type Snapshot struct {
	Revision string
	View     View              `json:"-"`
	Files    map[string][]byte // small, synthetic fixtures only
}

func (s Snapshot) Walk(ctx context.Context, visit func(string, int64, io.Reader) error) error {
	if s.View != nil {
		return s.View.Walk(ctx, visit)
	}
	for _, name := range slices.Sorted(maps.Keys(s.Files)) {
		if err := ctx.Err(); err != nil {
			return err
		}
		b := s.Files[name]
		if err := visit(name, int64(len(b)), bytes.NewReader(b)); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func (s Snapshot) ReadConfig(ctx context.Context) ([]byte, bool, error) {
	if s.View != nil {
		return s.View.ReadConfig(ctx)
	}
	b, ok := s.Files[".gateproof.yaml"]
	return bytes.Clone(b), ok, ctx.Err()
}

func (s Snapshot) Close() error {
	if s.View != nil {
		return s.View.Close()
	}
	return nil
}

// Prepared lends a previously checked snapshot whose owner remains outside the session.
type Prepared struct {
	Snapshot
	Accepted Scope
}

func (p Prepared) Capture(ctx context.Context, scope Scope) (Snapshot, error) {
	if !slices.Equal(scope.Include, p.Accepted.Include) || !slices.Equal(scope.Exclude, p.Accepted.Exclude) {
		return Snapshot{}, errors.New("source: scope mismatch")
	}
	return p.Snapshot, ctx.Err()
}

type MissingInput struct{ Index int }

func (*MissingInput) Error() string { return "source: required input missing" }

func (Prepared) Close() error { return nil }

// WalkIndependent allows bounded parallel reads when visit can handle
// independent files concurrently. Walk remains ordered for revision hashing.
func (s Snapshot) WalkIndependent(ctx context.Context, visit func(string, int64, io.Reader) error) error {
	if files, ok := s.View.(interface {
		WalkIndependent(context.Context, func(string, int64, io.Reader) error) error
	}); ok {
		return files.WalkIndependent(ctx, visit)
	}
	return s.Walk(ctx, visit)
}
