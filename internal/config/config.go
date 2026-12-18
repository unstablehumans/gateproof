// Package config decodes GateProof configuration without executing project code.
package config

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/language"
)

const (
	DefaultFile        = ".gateproof.yaml"
	defaultTimeout     = 15 * time.Minute
	defaultOutputBytes = 1 << 20
)

//go:embed template.yaml
var template string

func Template() string { return template }

type Config struct {
	Source             domain.Scope
	Targets            []Target
	TargetGates        []gates.Gate
	AllowCustomTargets *bool
	Gates              []gates.Gate
	Selection          Selection
	Limits             Limits
	Locale, Format     string
}

type Limits struct {
	Timeout     time.Duration
	OutputBytes int64
}

// RepositoryCeilings fills each unspecified caller ceiling independently.
// Only the trusted caller can grant a repository more than the defaults.
func (l Limits) RepositoryCeilings() Limits {
	if l.Timeout <= 0 {
		l.Timeout = defaultTimeout
	}
	if l.OutputBytes <= 0 {
		l.OutputBytes = defaultOutputBytes
	}
	return l
}

type Target struct {
	ID       string
	Language domain.LanguageID
	Path     string
	Gates    []gates.Gate
}

type Selection struct {
	Profile          string
	Include, Exclude Filter
}

type Filter struct {
	IDs        []string
	Categories []domain.Category
}

func (c Config) Effective(max Limits, locale string) Config {
	if max.Timeout > 0 {
		c.Limits.Timeout = min(c.Limits.Timeout, max.Timeout)
	}
	if max.OutputBytes > 0 {
		c.Limits.OutputBytes = min(c.Limits.OutputBytes, max.OutputBytes)
	}
	c.Locale = i18n.ResolveLocale(locale, c.Locale)
	return c
}

// Load reads an explicit caller path or the captured root document, never both.
func Load(explicit string, files map[string][]byte) (Config, error) {
	if explicit != "" {
		dir, base := filepath.Split(filepath.Clean(explicit))
		root, err := os.OpenRoot(filepath.Clean(dir))
		if err != nil {
			return Config{}, &Diagnostic{Field: "$", Reason: "file"}
		}
		defer func() { _ = root.Close() }()
		info, err := root.Stat(base)
		if err != nil || !info.Mode().IsRegular() {
			return Config{}, &Diagnostic{Field: "$", Reason: "file"}
		}
		f, err := root.Open(base)
		if err != nil {
			return Config{}, &Diagnostic{Field: "$", Reason: "file"}
		}
		defer func() { _ = f.Close() }()
		return Read(f)
	}
	data, ok := files[DefaultFile]
	if !ok {
		return Config{}, &Diagnostic{Field: DefaultFile, Reason: "file"}
	}
	cfg, err := Read(bytes.NewReader(data))
	if err != nil {
		return Config{}, err
	}
	if err := ValidateOrigin(cfg, true); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func Read(r io.Reader) (Config, error) {
	const maxBytes = 1 << 20
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return Config{}, &Diagnostic{Field: "$", Reason: "file"}
	}
	if len(data) > maxBytes {
		return Config{}, &Diagnostic{Field: "$", Reason: "size"}
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc, extra yaml.Node
	if dec.Decode(&doc) != nil || len(doc.Content) != 1 || dec.Decode(&extra) != io.EOF {
		return Config{}, &Diagnostic{Field: "$", Reason: "syntax"}
	}
	p := parser{}
	root := field{doc.Content[0], ""}
	m := p.mapping(root, "version locale limits report selection gates targets source target_gates allow_custom_targets")
	if p.integer(m.get("version"), 0) != 1 {
		p.fail(m.get("version"), "version")
	}
	limits := p.optional(m.get("limits"), "timeout output_bytes")
	report := p.optional(m.get("report"), "format")
	sel := p.optional(m.get("selection"), "profile include exclude")
	c := Config{
		Source: p.source(m.get("source")),
		Locale: p.str(m.get("locale"), "en"),
		Format: p.str(report.get("format"), "terminal"),
		Limits: Limits{
			Timeout:     p.duration(limits.get("timeout"), defaultTimeout),
			OutputBytes: p.integer(limits.get("output_bytes"), defaultOutputBytes),
		},
		Selection: Selection{
			Profile: p.str(sel.get("profile"), "standard"),
			Include: p.filter(sel.get("include")),
			Exclude: p.filter(sel.get("exclude")),
		},
		Gates:       p.gates(m.get("gates")),
		TargetGates: p.gates(m.get("target_gates")),
	}
	if c.Limits.OutputBytes <= 0 {
		p.fail(limits.get("output_bytes"), "value")
	}
	if c.Format != "terminal" && c.Format != "json" {
		p.fail(report.get("format"), "value")
	}
	if !slices.Contains([]string{"standard", "extended", "custom"}, c.Selection.Profile) ||
		c.Selection.Profile == "custom" && c.Selection.Include.empty() {
		p.fail(sel.get("profile"), "value")
	}
	if flag := m.get("allow_custom_targets"); flag.node != nil && p.expect(flag, yaml.ScalarNode, "!!bool") {
		var allowed bool
		if flag.node.Decode(&allowed) != nil {
			p.fail(flag, "value")
		}
		c.AllowCustomTargets = &allowed
	}
	shared := slices.Concat(c.Gates, c.TargetGates)
	if gates.Validate(shared) != nil {
		p.fail(m.get("target_gates"), "duplicate")
	}
	ids := map[string]bool{}
	pairs := map[[2]string]bool{}
	for _, f := range p.list(m.get("targets")) {
		tm := p.mapping(f, "id language path gates")
		target := Target{
			ID:       p.required(tm.get("id")),
			Language: domain.LanguageID(p.required(tm.get("language"))),
			Path:     p.path(tm.get("path"), ""),
			Gates:    p.gates(tm.get("gates")),
		}
		if target.Language.Validate() != nil || target.Language.IsAgnostic() {
			p.fail(tm.get("language"), "language")
		}
		pair := [2]string{string(target.Language), target.Path}
		if ids[target.ID] || pairs[pair] {
			p.fail(f, "duplicate")
		}
		ids[target.ID], pairs[pair] = true, true
		if gates.Validate(slices.Concat(shared, target.Gates)) != nil {
			p.fail(tm.get("gates"), "duplicate")
		}
		c.Targets = append(c.Targets, target)
	}
	if p.err != nil {
		return Config{}, p.err
	}
	return c, nil
}

func (f Filter) empty() bool { return len(f.IDs)+len(f.Categories) == 0 }
func (f Filter) match(s catalog.Scenario) bool {
	return slices.Contains(f.IDs, s.ID) || slices.Contains(f.Categories, s.Category)
}

// Resolve validates every reference, including exclusions, before filtering.
func (c Config) Resolve(reg *language.Registry, cat *catalog.Catalog) ([]catalog.Scenario, error) {
	for i, t := range c.Targets {
		if _, err := reg.Get(t.Language); err != nil {
			return nil, &Diagnostic{Field: fmt.Sprintf("targets[%d].language", i), Reason: "language", cause: language.ErrUnsupportedLanguage}
		}
	}
	sel := c.Selection
	for _, id := range slices.Concat(sel.Include.IDs, sel.Exclude.IDs) {
		if _, err := cat.ByID(id); err != nil {
			return nil, &Diagnostic{Field: "selection", Reason: "reference", cause: catalog.ErrScenarioNotFound}
		}
	}
	profile := catalog.ProfileStandard
	if sel.Profile == "extended" || sel.Profile == "custom" {
		profile = catalog.ProfileExtended
	}
	all, err := cat.ByProfile(profile)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(all, func(s catalog.Scenario) bool {
		return !sel.Include.empty() && !sel.Include.match(s) || sel.Exclude.match(s)
	}), nil
}

func (p *parser) filter(f field) Filter {
	m := p.optional(f, "categories ids")
	result := Filter{IDs: p.strings(m.get("ids"))}
	for _, item := range p.list(m.get("categories")) {
		cat, err := domain.ParseCategory(p.required(item))
		if err != nil {
			p.fail(item, "value")
		}
		result.Categories = append(result.Categories, cat)
	}
	return result
}

func (p *parser) gates(f field) []gates.Gate {
	var out []gates.Gate
	for _, item := range p.list(f) {
		m := p.mapping(item, "name executable args scope adapter findings pattern timeout success blocking")
		g := gates.Gate{
			Name:       p.required(m.get("name")),
			Executable: p.required(m.get("executable")),
			Arguments:  p.strings(m.get("args")),
			Scope:      p.path(m.get("scope"), "."),
			Adapter:    p.required(m.get("adapter")),
			Timeout:    p.duration(m.get("timeout"), 0),
			Success:    p.criteria(m.get("success")),
			Blocking:   p.criteria(m.get("blocking")),
		}
		g.Pattern = p.pattern(m.get("pattern"), g.Adapter)
		src := m.get("findings")
		if src.node != nil && src.node.Kind == yaml.MappingNode {
			g.Findings.File = p.path(p.mapping(src, "file").get("file"), "")
			if g.Findings.File == "." {
				p.fail(src, "value")
			}
		} else {
			g.Findings.Stream = p.required(src)
			if !slices.Contains([]string{"stdout", "stderr", "both"}, g.Findings.Stream) {
				p.fail(src, "value")
			}
		}
		out = append(out, g)
	}
	if gates.Validate(out) != nil {
		p.fail(f, "duplicate")
	}
	return out
}

// pattern validates a gate's declared pattern expression: it is accepted
// only for the pattern adapter, must compile, and must capture the file
// and message groups. Violations fail with stable diagnostic reasons.
func (p *parser) pattern(f field, adapter string) string {
	value := p.str(f, "")
	if value == "" {
		return ""
	}
	if adapter != "pattern" {
		p.fail(f, "pattern_adapter")
		return value
	}
	compiled, err := regexp.Compile(value)
	if err != nil {
		p.fail(f, "pattern_compile")
		return value
	}
	groups := map[string]bool{}
	for _, name := range compiled.SubexpNames() {
		groups[name] = true
	}
	if !groups["file"] || !groups["message"] {
		p.fail(f, "pattern_groups")
	}
	return value
}

func (p *parser) criteria(f field) gates.Criteria {
	codes := p.mapping(f, "exit_codes").get("exit_codes")
	var c gates.Criteria
	for _, v := range p.list(codes) {
		n := p.integer(v, -1)
		if n < 0 || n > 255 {
			p.fail(v, "value")
		}
		c.ExitCodes = append(c.ExitCodes, int(n))
	}
	if len(c.ExitCodes) == 0 {
		p.fail(codes, "required")
	}
	return c
}

func (p *parser) required(f field) string {
	v := p.str(f, "")
	if strings.TrimSpace(v) == "" {
		p.fail(f, "required")
	}
	return v
}

// Validate checks the document independently of the project and host tools.
func (c Config) Validate(reg *language.Registry, cat *catalog.Catalog, adapters *gates.Registry) ([]catalog.Scenario, error) {
	if !slices.Contains([]string{"standard", "extended", "custom"}, c.Selection.Profile) || c.Selection.Profile == "custom" && c.Selection.Include.empty() {
		return nil, &Diagnostic{Field: "selection.profile", Reason: "value"}
	}
	if c.Locale != "en" && c.Locale != "ru" {
		return nil, &Diagnostic{Field: "locale", Reason: "value"}
	}
	check := func(prefix string, defs []gates.Gate) error {
		for i, g := range defs {
			if adapters != nil {
				if _, err := adapters.Get(g.Adapter); err == nil {
					continue
				}
			}
			return &Diagnostic{Field: fmt.Sprintf("%sgates[%d].adapter", prefix, i), Reason: "value", cause: gates.ErrUnknownAdapter}
		}
		return nil
	}
	if err := check("", c.Gates); err != nil {
		return nil, err
	}
	if err := check("target_", c.TargetGates); err != nil {
		return nil, err
	}
	for i, t := range c.Targets {
		if err := check(fmt.Sprintf("targets[%d].", i), t.Gates); err != nil {
			return nil, err
		}
	}
	selected, err := c.Resolve(reg, cat)
	if err == nil && len(selected) == 0 {
		return nil, &Diagnostic{Field: "selection", Reason: "value"}
	}
	return selected, err
}

// CustomTargetsAllowed evaluates the active document after replacement.
func (c Config) CustomTargetsAllowed() bool {
	if c.AllowCustomTargets != nil {
		return *c.AllowCustomTargets
	}
	return len(c.Targets) == 0
}
