package gates_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/gates"
)

const resultTemplate = `{"ruleId":"G402","message":{"text":"%s"},"locations":[{"physicalLocation":{"artifactLocation":{"uri":"%s"},"region":{"startLine":8,"snippet":{"text":"private-marker"}}}}]}`
const runTemplate = `{"tool":{"driver":{"name":"synthetic"}},"results":[%s]}`

func doc(results string) string {
	return `{"version":"2.1.0","runs":[` + fmt.Sprintf(runTemplate, results) + `]}`
}

func TestSARIF(t *testing.T) {
	adapter := gates.SARIFAdapter{}
	gate := gates.Gate{Executable: "scan", Scope: "sub"}
	one := fmt.Sprintf(resultTemplate, "diagnostic", "dir/a%20b.go")
	two := fmt.Sprintf(resultTemplate, "G402: diagnostic", "file:///project/app.go")
	data := `{"version":"2.1.0","runs":[` + fmt.Sprintf(runTemplate, one) + "," + fmt.Sprintf(runTemplate, two) + `]}`
	findings, err := adapter.Parse(gate, "", data)
	if err != nil || len(findings) != 2 || findings[0].File != "sub/dir/a b.go" || findings[1].File != "/project/app.go" {
		t.Fatal("locations", err)
	}
	for _, f := range findings {
		if f.Line != 8 || f.Rule != "G402" || f.Message != "G402: diagnostic" || f.Source != "scan" {
			t.Fatal("bad projection")
		}
	}
	if clean, err := adapter.Parse(gate, doc(""), ""); err != nil || len(clean) > 0 {
		t.Fatal(err)
	}
	for i, bad := range []string{"", doc("null"), doc("{}"), doc(one) + "{}", strings.Replace(data, "2.1.0", "2.0.0", 1),
		strings.Replace(data, `"tool":`, `"invocations":[{"executionSuccessful":false}],"tool":`, 1),
		strings.Replace(data, `"tool":`, `"externalPropertyFileReferences":{},"tool":`, 1),
		strings.Replace(data, `"results":`, `"Results":`, 1),
		strings.Replace(data, `"results":`, `"invocations":null,"results":`, 1),
		strings.Replace(data, `"ruleId":`, `"kind":null,"ruleId":`, 1),
		strings.Replace(data, `"ruleId":`, `"level":"","ruleId":`, 1),
		strings.Replace(data, `"ruleId":`, `"suppressions":null,"ruleId":`, 1),
		strings.Replace(strings.Replace(data, `"uri":`, `"index":0,"uri":`, 1), `"results":`, `"artifacts":[{"location":{"uri":"other.go"}}],"results":`, 1),
		strings.Replace(data, `"startLine":8`, `"startLine":0`, 1),
		strings.Replace(data, `"uri":`, `"uriBaseId":"root","uri":`, 1),
		strings.Replace(data, `"results":`, `"results":[],"results":`, 1),
		strings.Replace(data, `"ruleId":`, `"suppressions":[{}],"ruleId":`, 1),
		strings.Replace(data, `"ruleId":`, `"kind":"pass","ruleId":`, 1),
		strings.Replace(data, `"ruleId":`, `"baselineState":"absent","ruleId":`, 1),
		strings.Replace(data, "dir/a%20b.go", "https://example.test/a.go", 1),
		strings.Replace(data, "dir/a%20b.go", "%2e%2e/x", 1),
		strings.Replace(data, "dir/a%20b.go", "file://remote/path", 1),
	} {
		f, err := adapter.Parse(gate, bad, "")
		if err == nil || len(f) != 0 || strings.Contains(err.Error(), "private-marker") {
			t.Errorf("unsafe acceptance %d", i)
		}
	}
	if _, err := adapter.Parse(gate, data, data); err == nil {
		t.Fatal("ambiguous channel")
	}
}
func TestSplitRuleAttribution(t *testing.T) {
	c, err := catalog.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	messages := []string{"TLS InsecureSkipVerify set to true.", "TLS MinVersion too low.", "unrelated"}
	for i, id := range []string{"TLS-001", "TLS-002"} {
		s, err := c.ByID(id)
		if err != nil {
			t.Fatal(err)
		}
		spec := s.AnchoredEvidence("")
		for j, message := range messages {
			f, err := (gates.SARIFAdapter{}).Parse(gates.Gate{}, doc(fmt.Sprintf(resultTemplate, message, spec.Files[0])), "")
			if err != nil {
				t.Fatal(err)
			}
			matched := evaluator.Evidence(spec, gates.Result{}, gates.Result{Findings: f})
			if (len(matched) == 1) != (i == j) {
				t.Errorf("attribution %s %d", id, j)
			}
		}
	}
}
func TestRejectInvalidStructuredResults(t *testing.T) {
	for _, tc := range []struct {
		a    gates.Adapter
		docs []string
	}{
		{gates.GitleaksAdapter{}, []string{"[]garbage", "[null]", "[{}]", "[] []"}},
		{gates.GolangCILintAdapter{}, []string{`{"Issues":[null]}`, `{"Issues":[{}]}`, `{"Issues":[]}x`, `{"Issues":[]}{}`}},
	} {
		for _, data := range tc.docs {
			if _, err := tc.a.Parse(gates.Gate{}, data, ""); err == nil {
				t.Errorf("%s accepted %s", tc.a.Name(), data)
			}
		}
	}
}

func TestSARIFIdentity(t *testing.T) {
	good := doc(fmt.Sprintf(resultTemplate, "TLS InsecureSkipVerify set to true.", "config.go"))
	indexed := strings.Replace(strings.Replace(good, `"ruleId":`, `"ruleIndex":0,"ruleId":`, 1), `"driver":{`, `"driver":{"rules":[{"id":"G402"}],`, 1)
	adapter := gates.SARIFAdapter{}
	if f, err := adapter.Parse(gates.Gate{}, indexed, ""); err != nil || len(f) != 1 {
		t.Fatal(err)
	}
	for key, bad := range map[string]string{
		"alternative rule":  strings.Replace(good, `"ruleId":`, `"rule":{"id":"G999"},"ruleId":`, 1),
		"wrong index":       strings.Replace(indexed, "G402", "G999", 1),
		"unresolved index":  strings.Replace(indexed, `"ruleIndex":0`, `"ruleIndex":1`, 1),
		"reversed range":    strings.Replace(good, `"startLine":8`, `"startLine":8,"endLine":2`, 1),
		"reversed columns":  strings.Replace(good, `"startLine":8`, `"startLine":8,"startColumn":10,"endColumn":2`, 1),
		"conflicting code":  strings.Replace(good, "TLS ", "G999: TLS ", 1),
		"quoted code":       strings.Replace(good, "TLS ", "no G402: TLS ", 1),
		"repeated code":     strings.Replace(good, "TLS ", "G402: G402: TLS ", 1),
		"duplicate unicode": strings.Replace(good, `"results":`, `"reſults":[{}],"results":`, 1),
	} {
		if f, err := adapter.Parse(gates.Gate{}, bad, ""); err == nil || len(f) > 0 {
			t.Error("accepted", key)
		}
	}
	if _, err := (gates.GolangCILintAdapter{}).Parse(gates.Gate{}, `{"Iſsues":[{}],"Issues":[]}`, ""); err == nil {
		t.Error("ignored alias of Issues")
	}
}
