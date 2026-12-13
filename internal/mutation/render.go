package mutation

import (
	"bytes"
	"fmt"
	"text/template"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
)

// Data is the data available to file templates, derived only from the
// scenario, the implementation and the target. It contains no timestamps,
// no random values and no real secret material; secret-like values come
// from the synthetic-secrets helper as fixed per-scenario values.
type Data struct {
	// ScenarioID is the scenario identifier, for example CRYPTO-001.
	ScenarioID string
	// Language is the implementation's language.
	Language domain.LanguageID
	// TargetPath is the assessed target's path relative to the workspace
	// root.
	TargetPath string
	// Secrets holds synthetic secret values keyed by name, with fixed
	// per-scenario values.
	Secrets map[string]string
}

// Render renders the implementation's file templates with data into
// ordered add-only operations, preserving the implementation's file
// order. Both paths and contents are templates; rendering is
// deterministic because the data is.
func Render(files []catalog.FileSpec, data Data) ([]AddFile, error) {
	operations := make([]AddFile, 0, len(files))
	for _, file := range files {
		path, err := renderTemplate(file.Path, data)
		if err != nil {
			return nil, fmt.Errorf("mutation: render path %q: %w", file.Path, err)
		}
		content, err := renderTemplate(file.Content, data)
		if err != nil {
			return nil, fmt.Errorf("mutation: render content of %q: %w", file.Path, err)
		}
		operations = append(operations, AddFile{Path: path, Content: content})
	}
	return operations, nil
}

// renderTemplate executes one template with the deterministic data.
func renderTemplate(text string, data Data) (string, error) {
	tmpl, err := template.New("mutation").Parse(text)
	if err != nil {
		return "", err
	}
	var rendered bytes.Buffer
	if err := tmpl.Execute(&rendered, data); err != nil {
		return "", err
	}
	return rendered.String(), nil
}
