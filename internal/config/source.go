package config

import (
	"fmt"
	"slices"
	"strings"

	"github.com/unstablehumans/gateproof/internal/domain"
)

// ValidateOrigin checks constraints specific to the active repository document.
func ValidateOrigin(cfg Config, repository bool) error {
	if repository {
		if i := slices.Index(cfg.Source.Exclude, DefaultFile); i >= 0 {
			return &Diagnostic{Field: fmt.Sprintf("source.exclude[%d]", i), Reason: "value"}
		}
	}
	return nil
}

func (p *parser) source(f field) domain.Scope {
	m := p.optional(f, "include exclude")
	include, exclude := m.get("include"), m.get("exclude")
	includes, excludes := p.list(include), p.list(exclude)
	if include.node != nil && len(includes) == 0 {
		p.fail(include, "required")
	}
	s := domain.Scope{
		Include: p.sourcePaths(includes),
		Exclude: p.sourcePaths(excludes),
	}
	if p.err != nil || len(s.Include) == 0 || len(s.Exclude) == 0 {
		return s
	}
	// Search a sorted copy so matching stays bounded and the scope retains
	// declaration order for diagnostics during acquisition.
	sortedIncludes := slices.Clone(s.Include)
	slices.Sort(sortedIncludes)
	for i, path := range s.Exclude {
		_, exact := slices.BinarySearch(sortedIncludes, path)
		prefix := path + "/"
		child, _ := slices.BinarySearch(sortedIncludes, prefix)
		if exact || child < len(sortedIncludes) && strings.HasPrefix(sortedIncludes[child], prefix) {
			p.fail(excludes[i], "value")
			break
		}
	}
	return s
}

func (p *parser) sourcePaths(items []field) []string {
	if len(items) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(items))
	paths := make([]string, len(items))
	for i, item := range items {
		path := p.path(item, "")
		if path == "." || strings.ContainsAny(path, "[]") {
			p.fail(item, "path")
		}
		if seen[path] {
			p.fail(item, "duplicate")
		}
		seen[path] = true
		paths[i] = path
	}
	return paths
}
