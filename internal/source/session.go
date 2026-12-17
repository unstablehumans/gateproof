package source

import (
	"bytes"
	"context"
	"errors"
	"os"

	"github.com/unstablehumans/gateproof/internal/domain"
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
	data, ok, err := s.read(s.ctx)
	if err != nil {
		return nil, false, s.failure(err)
	}
	if s.checked && (ok != s.present || !bytes.Equal(data, s.config)) {
		return nil, false, ErrUnsafe
	}
	s.checked, s.present, s.config = true, ok, bytes.Clone(data)
	return data, ok, s.ctx.Err()
}
func (s *session) Capture(ctx context.Context) (domain.Snapshot, error) {
	if s.used || s.closed {
		return domain.Snapshot{}, ErrUnsafe
	}
	s.used = true
	if err := ctx.Err(); err != nil {
		return domain.Snapshot{}, err
	}
	stop := context.AfterFunc(ctx, s.cancel)
	defer stop()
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
	snap, err := s.stage.Seal(s.ctx, revision)
	if err != nil {
		return domain.Snapshot{}, err
	}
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
	snap, err := s.Capture(ctx)
	if err = errors.Join(err, s.Close(), ctx.Err()); err != nil {
		return domain.Snapshot{}, errors.Join(err, snap.Close())
	}
	return snap, nil
}
func (c *capture) createScratch() (*os.File, error) {
	return c.stage.root.OpenFile("objects", os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
}
