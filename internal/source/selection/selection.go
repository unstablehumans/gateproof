// Package selection matches source paths for capture and target binding.
package selection

import (
	"strings"

	"github.com/unstablehumans/gateproof/internal/domain"
)

type component struct {
	children                        map[string]*component
	include, exclude, found, prefix bool
}

type Matcher struct {
	root     component
	required []*component
}

func (n *component) insert(name string, inclusion bool) *component {
	for part := range strings.SplitSeq(name, "/") {
		if inclusion {
			n.prefix = true
		}
		if n.children == nil {
			n.children = make(map[string]*component)
		}
		if n.children[part] == nil {
			n.children[part] = &component{}
		}
		n = n.children[part]
	}
	return n
}

func New(scope domain.Scope, configName string) *Matcher {
	if len(scope.Include)+len(scope.Exclude) == 0 {
		return nil
	}
	s := new(Matcher)
	s.root.include = len(scope.Include) == 0
	for _, name := range scope.Include {
		n := s.root.insert(name, true)
		n.include = true
		s.required = append(s.required, n)
	}
	if configName != "" {
		s.root.insert(configName, true).include = true
	}
	for _, name := range scope.Exclude {
		s.root.insert(name, false).exclude = true
	}
	return s
}

func (s *Matcher) Allows(name string, dir bool) bool {
	if s == nil {
		return true
	}
	n := &s.root
	selected := n.include
	for part := range strings.SplitSeq(name, "/") {
		n = n.children[part]
		if n == nil {
			return selected
		}
		if n.exclude {
			return false
		}
		selected = selected || n.include
	}
	return selected || dir && n.prefix
}

// Only files successfully staged after all host checks can satisfy a root.
func (s *Matcher) Record(name string) {
	if s == nil || len(s.required) == 0 {
		return
	}
	n := &s.root
	for part := range strings.SplitSeq(name, "/") {
		n = n.children[part]
		if n == nil {
			return
		}
		n.found = true
	}
}

func (s *Matcher) Verify() error {
	if s == nil {
		return nil
	}
	for i, n := range s.required {
		if !n.found {
			return &domain.MissingInput{Index: i}
		}
	}
	return nil
}

// CoversFile tests possible regular files without satisfying required includes.
func CoversFile(scope domain.Scope) func(string) bool {
	s := New(scope, "")
	return func(name string) bool { return s.Allows(name, false) }
}
