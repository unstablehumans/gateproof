package app

import (
	"testing"
	"testing/fstest"

	"github.com/unstablehumans/gateproof/internal/mutation"
)

func TestDefectCheckMismatchDoesNotExposeContent(t *testing.T) {
	check := defectCheck([]mutation.AddFile{{Path: "pkg/file.go", Content: "expected-synthetic-token"}})
	err := check(fstest.MapFS{"pkg/file.go": {Data: []byte("actual-synthetic-token")}})
	if err == nil || err.Error() != "app: defect file \"pkg/file.go\" content mismatch" {
		t.Fatal("expected a path-only mismatch error")
	}
	if check(fstest.MapFS{}) == nil {
		t.Fatal("missing file accepted")
	}
}
