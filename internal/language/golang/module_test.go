package golang_test

import (
	"context"
	"errors"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/golang"
)

func TestLanguageReturnsGo(t *testing.T) {
	module := golang.Module{}

	if got := module.Language(); got != domain.LanguageID("go") {
		t.Errorf("Language() = %q, want %q", string(got), "go")
	}
}

func TestOperationsReturnNotImplemented(t *testing.T) {
	module := golang.Module{}
	ctx := context.Background()

	workspace, err := language.OpenWorkspace(t.TempDir())
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}
	target := language.Target{ID: "target", Language: domain.LanguageID("go")}

	_, err = module.DetectProjects(ctx, workspace)
	if !errors.Is(err, golang.ErrNotImplemented) {
		t.Errorf("DetectProjects error = %v, want ErrNotImplemented", err)
	}

	_, err = module.PrepareToolchain(ctx, workspace, target)
	if !errors.Is(err, golang.ErrNotImplemented) {
		t.Errorf("PrepareToolchain error = %v, want ErrNotImplemented", err)
	}

	_, err = module.EvaluateApplicability(ctx, workspace, target, nil)
	if !errors.Is(err, golang.ErrNotImplemented) {
		t.Errorf("EvaluateApplicability error = %v, want ErrNotImplemented", err)
	}

	_, err = module.ValidateMutation(ctx, workspace, target, language.Mutation{})
	if !errors.Is(err, golang.ErrNotImplemented) {
		t.Errorf("ValidateMutation error = %v, want ErrNotImplemented", err)
	}
}
