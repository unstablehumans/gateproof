package source

import (
	"io"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
)

func CloseFixture(t *testing.T, s domain.Snapshot) {
	t.Helper()
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
}

func FixtureFiles(t *testing.T, s domain.Snapshot) map[string][]byte {
	t.Helper()
	if s.View == nil {
		return nil
	}
	files := map[string][]byte{}
	if err := s.Walk(t.Context(), func(name string, _ int64, r io.Reader) error {
		data, err := io.ReadAll(r)
		files[name] = data
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return files
}
