package source

import (
	"bytes"
	"context"
	"errors"
	"os"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/usage"
)

type session struct {
	*capture
	cancel                         context.CancelFunc
	read                           func(context.Context) ([]byte, bool, error)
	extract                        func() (string, error)
	release                        func() error
	checked, present, used, closed bool
	config                         []byte
	closeErr                       error
}

func (s *session) ReadConfig(ctx context.Context) ([]byte, bool, error) {
	if s.used || s.closed {
		return nil, false, ErrUnsafe
	}
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	var readCtx context.Context
	var cancel context.CancelFunc
	if deadline, ok := ctx.Deadline(); ok {
		readCtx, cancel = context.WithDeadline(s.ctx, deadline)
	} else {
		readCtx, cancel = context.WithCancel(s.ctx)
	}
	defer cancel()
	stop := context.AfterFunc(ctx, cancel)
	defer stop()
	data, ok, err := s.read(readCtx)
	if canceled := errors.Join(ctx.Err(), readCtx.Err()); canceled != nil {
		if errors.Is(err, ErrCleanup) {
			canceled = errors.Join(canceled, ErrCleanup)
		}
		return nil, false, canceled
	}
	if err != nil {
		return nil, false, s.failure(err)
	}
	if s.checked && (ok != s.present || !bytes.Equal(data, s.config)) {
		return nil, false, ErrUnsafe
	}
	s.checked, s.present, s.config = true, ok, bytes.Clone(data)
	return data, ok, nil
}

func (s *session) Capture(ctx context.Context, scope domain.Scope) (domain.Snapshot, error) {
	if s.used || s.closed {
		return domain.Snapshot{}, ErrUnsafe
	}
	s.used = true
	if err := ctx.Err(); err != nil {
		return domain.Snapshot{}, err
	}
	stop := context.AfterFunc(ctx, s.cancel)
	defer stop()
	s.selection = selectPaths(scope, s.checked)
	revision, err := s.extract()
	if err == nil && s.checked {
		var b []byte
		var ok bool
		b, ok, err = s.stage.ReadConfig(s.ctx)
		if err == nil && (ok != s.present || !bytes.Equal(b, s.config)) {
			err = ErrUnsafe
		}
	}
	if err != nil {
		return domain.Snapshot{}, errors.Join(s.failure(err), ctx.Err())
	}
	if err := s.selection.verify(s.stage.entries); err != nil {
		return domain.Snapshot{}, err
	}
	snap, err := s.stage.Seal(s.ctx, revision)
	if err = errors.Join(err, ctx.Err(), s.ctx.Err()); err != nil {
		return domain.Snapshot{}, err
	}
	usage.From(s.ctx).Boundary()
	s.stage = nil
	return snap, nil
}

func (s *session) Close() error {
	if !s.closed {
		s.closed = true
		s.cancel()
		s.closeErr = s.release()
		if s.stage != nil {
			s.closeErr = errors.Join(s.closeErr, s.stage.Close())
		}
	}
	return s.closeErr
}

func captureOnce(ctx context.Context, s domain.Session, err error) (domain.Snapshot, error) {
	if err != nil {
		return domain.Snapshot{}, err
	}
	snap, err := s.Capture(ctx, domain.Scope{})
	if err = errors.Join(err, s.Close(), ctx.Err()); err != nil {
		return domain.Snapshot{}, errors.Join(err, snap.Close())
	}
	return snap, nil
}

func (c *capture) createScratch() (*os.File, error) {
	b := c.stage.budget
	c.scratchCharge = b.NewCharge()
	if err := c.scratchCharge.Entry(0); err != nil {
		return nil, errors.Join(err, c.scratchCharge.Release(nil))
	}
	f, err := c.stage.root.OpenFile("objects", os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		return nil, errors.Join(diskError(b, err, ErrRead), c.scratchCharge.Release(nil))
	}
	return f, nil
}
