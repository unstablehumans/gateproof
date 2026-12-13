package config

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/i18n"
)

// Diagnostic contains only schema-owned paths and stable reasons.
type Diagnostic struct {
	Field, Reason string
	Line, Column  int
	cause         error
}

func (d *Diagnostic) Unwrap() error { return d.cause }
func (d *Diagnostic) Error() string {
	return fmt.Sprintf("config %s (%d,%d): %s", d.Field, d.Line, d.Column, d.Reason)
}

func (d *Diagnostic) Message(t *i18n.Translator, locale string) string {
	return fmt.Sprintf("%s (%d,%d): %s", d.Field, d.Line, d.Column, t.Message(locale, "config."+d.Reason))
}

type parser struct{ err *Diagnostic }
type field struct {
	node *yaml.Node
	path string
}

type mapping struct {
	path   string
	fields map[string]*yaml.Node
}

func (m mapping) get(key string) field {
	name := key
	if m.path != "" {
		name = m.path + "." + key
	}
	return field{m.fields[key], name}
}

func (p *parser) fail(f field, reason string) {
	if p.err != nil {
		return
	}
	if f.path == "" {
		f.path = "$"
	}
	p.err = &Diagnostic{Field: f.path, Reason: reason}
	if f.node != nil {
		p.err.Line = f.node.Line
		p.err.Column = f.node.Column
	}
}

func (p *parser) expect(f field, kind yaml.Kind, tag string) bool {
	if f.node == nil || f.node.Kind != kind || f.node.ShortTag() != tag {
		p.fail(f, "type")
		return false
	}
	return true
}

func (p *parser) optional(f field, keys string) mapping {
	if f.node == nil {
		return mapping{path: f.path}
	}
	return p.mapping(f, keys)
}

func (p *parser) mapping(f field, keys string) mapping {
	m := mapping{f.path, map[string]*yaml.Node{}}
	if !p.expect(f, yaml.MappingNode, "!!map") {
		return m
	}
	for i := 0; i < len(f.node.Content); i += 2 {
		k := f.node.Content[i]
		if k.Kind != yaml.ScalarNode || k.ShortTag() != "!!str" || !slices.Contains(strings.Fields(keys), k.Value) {
			p.fail(field{k, f.path}, "unknown")
			break
		}
		if m.fields[k.Value] != nil {
			p.fail(field{k, m.get(k.Value).path}, "duplicate")
			break
		}
		m.fields[k.Value] = f.node.Content[i+1]
	}
	return m
}

func (p *parser) list(f field) []field {
	if f.node == nil || !p.expect(f, yaml.SequenceNode, "!!seq") {
		return nil
	}
	result := make([]field, len(f.node.Content))
	for i, n := range f.node.Content {
		result[i] = field{n, fmt.Sprintf("%s[%d]", f.path, i)}
	}
	return result
}

func (p *parser) str(f field, def string) string {
	if f.node == nil || !p.expect(f, yaml.ScalarNode, "!!str") {
		return def
	}
	if strings.ContainsRune(f.node.Value, 0) {
		p.fail(f, "value")
	}
	return f.node.Value
}

func (p *parser) strings(f field) []string {
	var values []string
	for _, item := range p.list(f) {
		values = append(values, p.str(item, ""))
	}
	return values
}

func (p *parser) integer(f field, def int64) int64 {
	if f.node == nil || !p.expect(f, yaml.ScalarNode, "!!int") {
		return def
	}
	var n int64
	if f.node.Decode(&n) != nil {
		p.fail(f, "value")
	}
	return n
}

func (p *parser) duration(f field, def time.Duration) time.Duration {
	d, err := time.ParseDuration(p.str(f, def.String()))
	if err != nil || d <= 0 {
		p.fail(f, "value")
	}
	return d
}

func (p *parser) path(f field, def string) string {
	v := p.str(f, def)
	if !domain.ValidPath(v) {
		p.fail(f, "path")
	}
	return v
}
