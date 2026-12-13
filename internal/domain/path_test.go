package domain_test

import (
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
)

func TestPortablePaths(t *testing.T) {
	for _, name := range []string{
		"CON",
		"dir/aux.txt",
		"a/COM1.ext",
		"NUL",
		"folder/file:*",
		"x|y",
		"x\ny",
		"a/../b",
		"./path",
		"/root",
		"..\\src",
	} {
		if domain.ValidPath(name) {
			t.Errorf("accepted nonportable path %q", name)
		}
	}
	for _, name := range []string{".", "src", "src/api.go", "nested/данные.txt", "auxiliary"} {
		if !domain.ValidPath(name) {
			t.Errorf("rejected %q", name)
		}
	}
}
