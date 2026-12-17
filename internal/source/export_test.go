package source

import (
	"github.com/unstablehumans/gateproof/internal/domain"
	"io"
	"testing"
)

func FixtureFiles(t *testing.T, s domain.Snapshot) map[string][]byte {
	t.Helper()
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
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
