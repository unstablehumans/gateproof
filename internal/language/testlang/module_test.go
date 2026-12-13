package testlang_test

import (
	"testing"
	"testing/fstest"

	"github.com/unstablehumans/gateproof/internal/language/contract"
	"github.com/unstablehumans/gateproof/internal/language/testlang"
)

func TestModuleSatisfiesContract(t *testing.T) {
	fixture := fstest.MapFS{
		"project/testlang.project": &fstest.MapFile{Data: []byte("demo\n")},
		"project/main.tl":          &fstest.MapFile{Data: []byte("fn main {}\n")},
	}

	contract.Run(t, testlang.Module{}, fixture)
}
