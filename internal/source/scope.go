package source

import (
	"github.com/unstablehumans/gateproof/internal/domain"
	selector "github.com/unstablehumans/gateproof/internal/source/selection"
)

type selection struct{ *selector.Matcher }

func selectPaths(scope domain.Scope, checked bool) *selection {
	name := ""
	if checked {
		name = configName
	}
	m := selector.New(scope, name)
	if m == nil {
		return nil
	}
	return &selection{m}
}

func (s *selection) allows(name string, dir bool) bool { return s == nil || s.Allows(name, dir) }
func (s *selection) verify(entries []entry) error {
	if s == nil {
		return nil
	}
	for _, e := range entries {
		s.Record(e.Name)
	}
	return s.Verify()
}
