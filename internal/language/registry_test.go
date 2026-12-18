package language_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/testlang"
)

// fakeModule is a minimal language.Module fake keyed by its identifier.
type fakeModule struct {
	id domain.LanguageID
}

func newFakeModule(id string) fakeModule {
	return fakeModule{id: domain.LanguageID(id)}
}

func (m fakeModule) Language() domain.LanguageID { return m.id }

func (m fakeModule) DetectProjects(context.Context, *language.Workspace) ([]language.Target, error) {
	return nil, nil
}

func (m fakeModule) PrepareToolchain(
	context.Context,
	*language.Workspace,
	language.Target,
) (language.Toolchain, error) {
	return language.Toolchain{}, nil
}

func (m fakeModule) PrepareDependencies(context.Context, *language.Workspace, language.Target) error {
	return nil
}

func (m fakeModule) EvaluateApplicability(
	context.Context,
	*language.Workspace,
	language.Target,
	language.ApplicabilityFunc,
) (language.Applicability, error) {
	return language.Applicability{}, nil
}

func (m fakeModule) ValidateMutation(
	context.Context,
	*language.Workspace,
	language.Target,
	language.Mutation,
) (language.ValidationResult, error) {
	return language.ValidationResult{}, nil
}

func TestRegistrySupportedIsSortedAndDeterministic(t *testing.T) {
	registry, err := language.NewRegistry(
		newFakeModule("zig"),
		newFakeModule("go"),
		newFakeModule("javascript"),
	)
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}

	expected := []domain.LanguageID{"go", "javascript", "zig"}

	got := registry.Supported()
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("Supported() = %v, want %v", got, expected)
	}

	again := registry.Supported()
	if !reflect.DeepEqual(again, expected) {
		t.Errorf("second Supported() = %v, want %v", again, expected)
	}
}

func TestRegistrySupportedEmpty(t *testing.T) {
	registry, err := language.NewRegistry()
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}

	got := registry.Supported()
	if len(got) != 0 {
		t.Errorf("Supported() = %v, want empty", got)
	}
}

func TestRegistryRejectsDuplicateLanguage(t *testing.T) {
	_, err := language.NewRegistry(
		newFakeModule("go"),
		newFakeModule("go"),
	)
	if !errors.Is(err, language.ErrDuplicateLanguage) {
		t.Fatalf("NewRegistry duplicate error = %v, want ErrDuplicateLanguage", err)
	}
}

func TestRegistryGetUnsupportedLanguage(t *testing.T) {
	registry, err := language.NewRegistry(newFakeModule("go"))
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}

	_, err = registry.Get(domain.LanguageID("python"))
	if !errors.Is(err, language.ErrUnsupportedLanguage) {
		t.Fatalf("Get unknown error = %v, want ErrUnsupportedLanguage", err)
	}
}

func TestRegistryGetReturnsRegisteredModule(t *testing.T) {
	module := newFakeModule("go")
	registry, err := language.NewRegistry(module)
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}

	got, err := registry.Get(domain.LanguageID("go"))
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got != language.Module(module) {
		t.Errorf("Get returned a different module: %v", got)
	}
}

func TestRegistryRejectsInvalidIdentifier(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		expectErr bool
	}{
		{name: "uppercase identifier", id: "Golang", expectErr: true},
		{name: "empty identifier", id: "", expectErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := language.NewRegistry(newFakeModule(tt.id))
			if err == nil {
				t.Fatalf("NewRegistry with %q succeeded, want error", tt.id)
			}
		})
	}
}

func TestRegistryRejectsAgnosticIdentifier(t *testing.T) {
	_, err := language.NewRegistry(newFakeModule("agnostic"))
	if err == nil {
		t.Fatal("NewRegistry with reserved agnostic identifier succeeded, want error")
	}
}

func TestOptionalDirectoryResolver(t *testing.T) {
	r, err := language.NewRegistry(testlang.Module{})
	if err != nil {
		t.Fatal(err)
	}
	m, err := r.Get("testlang")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := m.(language.DirectoryResolver); ok {
		t.Fatal("unexpected directory support")
	}
}
