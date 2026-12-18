package config_test

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/testlang"
)

func parse(s string) (config.Config, error) { return config.Read(strings.NewReader(s)) }

const gate = `{name: unit, executable: tool, args: ["a b", "$X"], adapter: check, findings: stdout, timeout: 1m, success: {exit_codes: [0]}, blocking: {exit_codes: [2]}}`

func TestInvalidInput(t *testing.T) {
	for name, body := range map[string]string{
		"empty":            "",
		"version":          "version: 2",
		"quoted":           "version: '1'",
		"root":             "[]",
		"extra":            "version: 1\n---\n{}",
		"duplicate":        "version: 1\nversion: 1",
		"unknown":          "version: 1\nreport: {typo: abc}",
		"alias":            "version: 1\nlocale: &a en\nreport: {format: *a}",
		"merge":            "version: 1\n<<: {}",
		"oversized":        "version: 1\n#" + strings.Repeat("x", 1<<20),
		"custom tag":       "version: 1\nlocale: !env HOME",
		"duration":         "limits: {timeout: 0s}",
		"negative":         "limits: {output_bytes: -2}",
		"overflow":         "limits: {output_bytes: 99999999999999999999999}",
		"report":           "report: {format: pdf}",
		"bad scope":        "gates: [" + strings.Replace(gate, "args:", "scope: ../, args:", 1) + "]",
		"bad finding":      "gates: [" + strings.Replace(gate, "stdout", "{file: C:/oops}", 1) + "]",
		"missing":          "gates: [{name: unit}]",
		"codes":            "gates: [" + strings.Replace(gate, "[2]", "[256]", 1) + "]",
		"timeout":          "gates: [" + strings.Replace(gate, "1m", "0s", 1) + "]",
		"module":           "gates: [" + strings.Replace(gate, "adapter:", "module: example.com/mod, adapter:", 1) + "]",
		"gate environment": "gates: [" + strings.Replace(gate, "adapter:", "env: {GOMODCACHE: /synthetic}, adapter:", 1) + "]",
		"duplicate gate":   "gates: [" + gate + "]\ntargets: [{id: a, language: testlang, path: ., gates: [" + gate + "]}]",
		"windows":          `targets: [{id: a, language: testlang, path: '..\other'}]`,
		"pair":             "targets: [{id: a, language: testlang, path: .}, {id: b, language: testlang, path: .}]",
		"id":               "targets: [{id: a, language: testlang, path: .}, {id: a, language: testlang, path: b}]",
	} {
		t.Run(name, func(t *testing.T) {
			if strings.HasPrefix(body, "gates:") ||
				strings.HasPrefix(body, "limits:") ||
				strings.HasPrefix(body, "report:") ||
				strings.HasPrefix(body, "targets:") {
				body = "version: 1\n" + body
			}
			if _, err := parse(body); err == nil {
				t.Fatal("accepted invalid document")
			}
		})
	}
}

func TestDiagnostic(t *testing.T) {
	tr, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	_, err = parse("version: 1\ngates: [{name: unit, executable: tool, args: [secret: gp-synthetic]}]")
	var d *config.Diagnostic
	if !errors.As(err, &d) || d.Field != "gates[0].args[0]" || d.Line != 2 || d.Column < 1 {
		t.Fatal(err)
	}
	en, ru := d.Message(tr, "en"), d.Message(tr, "ru")
	if en == ru || strings.Contains(en+ru+err.Error(), "gp-synthetic") {
		t.Fatal("unsafe or untranslated error")
	}
}

func TestSettings(t *testing.T) {
	c, err := parse("version: 1")
	if err != nil {
		t.Fatal(err)
	}
	if c.Limits.Timeout != 15*time.Minute ||
		c.Limits.OutputBytes != 1048576 ||
		c.Locale != "en" ||
		c.Format != "terminal" ||
		len(c.Gates) > 0 ||
		c.Selection.Profile != "standard" {
		t.Fatal(c)
	}
	c, err = parse("version: 1\nlocale: ru\nreport: {format: json}\ngates: [" + gate + "]")
	if err != nil {
		t.Fatal(err)
	}
	c = c.Effective(config.Limits{Timeout: time.Minute, OutputBytes: 15}, "en")
	if c.Format != "json" ||
		c.Locale != "en" ||
		c.Limits.OutputBytes != 15 ||
		c.Limits.Timeout != time.Minute ||
		len(c.Gates) != 1 {
		t.Fatal(c)
	}
	g := c.Gates[0]
	if !slices.Equal(g.Arguments, []string{"a b", "$X"}) ||
		g.Findings.Stream != "stdout" ||
		g.Timeout != time.Minute ||
		g.Scope != "." ||
		g.Blocking.ExitCodes[0] != 2 ||
		g.Success.ExitCodes[0] != 0 {
		t.Fatal(g)
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	f := dir + "/explicit"
	if err := os.WriteFile(f, []byte("version: 1\nlocale: ru"), 0600); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{".gateproof.yaml": []byte("bad")}
	c, err := config.Load(f, files)
	if err != nil || c.Locale != "ru" {
		t.Fatal(c, err)
	}
	files[".gateproof.yaml"] = []byte(config.Template())
	if _, err = config.Load("", files); err != nil {
		t.Fatal(err)
	}
	if _, err = config.Load("", nil); err == nil {
		t.Fatal("missing default")
	}
	for _, p := range []string{dir, dir + "/missing"} {
		if _, err = config.Load(p, files); err == nil {
			t.Fatal("fell back")
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
	data, err := os.ReadFile("../../docs/developer/configuration.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = parse(string(data)); err != nil {
		t.Fatal(err)
	}
}

func TestResolve(t *testing.T) {
	r, err := language.NewRegistry(testlang.Module{})
	if err != nil {
		t.Fatal(err)
	}
	s := catalog.Scenario{
		ID:          "CRYPTO-001",
		Version:     "1",
		Category:    domain.CategoryCrypto,
		Severity:    domain.SeverityHigh,
		Description: catalog.LocalizedText{"en": "example"},
		Implementations: []catalog.Implementation{{
			Language: "testlang",
			Files: []catalog.FileSpec{{Path: "a",
				Content: "b"}},
			Applicability: func(language.Facts) (bool, string) { return true, "" },
		}},
		Evidence:        catalog.EvidenceSpec{Files: []string{"a"}},
		Recommendations: catalog.LocalizedText{"en": "example"},
		Tests:           []string{"example"},
	}
	opt := s
	opt.ID = "CRYPTO-002"
	opt.Optional = true
	cat, err := catalog.New("1", []catalog.Scenario{opt, s})
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct{ sel, want string }{
		"extended":     {"profile: extended", "CRYPTO-001 CRYPTO-002"},
		"custom":       {"profile: custom, include: {ids: [CRYPTO-002]}", "CRYPTO-002"},
		"standard":     {"include: {ids: [CRYPTO-002]}", ""},
		"union":        {"profile: extended, include: {categories: [CRYPTO], ids: [CRYPTO-001]}, exclude: {ids: [CRYPTO-002]}", "CRYPTO-001"},
		"no inclusion": {"profile: custom", "error"},
		"profile":      {"profile: unknown", "error"},
		"category":     {"include: {categories: [BAD]}", "error"},
		"reference":    {"exclude: {ids: [BAD]}", "error"},
	} {
		t.Run(name, func(t *testing.T) {
			c, err := parse("version: 1\ntargets: [{id: root, language: testlang, path: .}]\nselection: {" + tc.sel + "}")
			var got []catalog.Scenario
			if err == nil {
				got, err = c.Resolve(r, cat)
			}
			if tc.want == "error" {
				if err == nil {
					t.Fatal("wanted error")
				}
				return
			}
			var ids []string
			for _, sc := range got {
				ids = append(ids, sc.ID)
			}
			if err != nil || strings.Join(ids, " ") != tc.want {
				t.Fatal(ids, err)
			}
		})
	}
	for _, id := range []string{"unknown", "agnostic"} {
		c, err := parse("version: 1\ntargets: [{id: a, path: ., language: " + id + "}]")
		if err == nil {
			_, err = c.Resolve(r, cat)
		}
		if err == nil {
			t.Error("accepted", id)
		}
	}
}

func TestCustomTargetsPolicy(t *testing.T) {
	for _, targets := range []string{"", "targets: []", "targets: [{id: api, language: go, path: api}]"} {
		for _, choice := range []string{"", "true", "false"} {
			doc := "version: 1\n" + targets + "\n"
			if choice != "" {
				doc += "allow_custom_targets: " + choice
			}
			c, err := parse(doc)
			want := choice == "true" || choice == "" && targets != "targets: [{id: api, language: go, path: api}]"
			if err != nil || c.Effective(config.Limits{}, "").CustomTargetsAllowed() != want {
				t.Errorf("%s want %t: %v", doc, want, err)
			}
		}
	}
}

func TestCommonGateValidation(t *testing.T) {
	const common = "target_gates: [" + gate + "]\n"
	const named = "targets: [{id: a, language: go, path: a, gates: [" + gate + "]}, {id: b, language: go, path: b, gates: [" + gate + "]}]"
	for _, bad := range []string{"allow_custom_targets: null", "allow_custom_targets: 'true'", "allow_custom_targets: 1", "allow_custom_targets: true\nallow_custom_targets: false", "targets: [{id: a, language: go, path: ., allow_custom_targets: true}]", "target_gates: null", common + named, common + "gates: [" + gate + "]", "target_gates: [" + gate + "," + gate + "]", strings.Replace(common, "[2]", "[400]", 1)} {
		if _, err := parse("version: 1\n" + bad); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
	c, err := parse("version: 1\n" + strings.Replace(common, "unit", "shared", 1) + named)
	if err != nil || len(c.TargetGates) != 1 {
		t.Fatal(err)
	}
	_, err = c.Validate(nil, nil, nil)
	var d *config.Diagnostic
	if !errors.As(err, &d) || d.Field != "target_gates[0].adapter" {
		t.Fatal(err)
	}
}
