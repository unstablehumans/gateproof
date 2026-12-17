package mutation

import (
	"testing"
	"testing/fstest"
)

func TestDefectCheckMismatchDoesNotExposeContent(t *testing.T) {
	check := (&Plan{operations: []AddFile{{Path: "pkg/file.go", Content: "expected-synthetic-token"}}}).checkDefect
	err := check(fstest.MapFS{"pkg/file.go": {Data: []byte("actual-synthetic-token")}})
	if err == nil || err.Error() != "mutation: defect file \"pkg/file.go\" content mismatch" {
		t.Fatal("expected a path-only mismatch error")
	}
	if check(fstest.MapFS{}) == nil {
		t.Fatal("missing file accepted")
	}
}
