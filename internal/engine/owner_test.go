package engine

import (
	"fmt"
	"testing"

	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
)

func TestOwnerDiagnostics(t *testing.T) {
	for _, tc := range []struct{ owner, target, scope, pkg, want string }{
		{".", "service1", "service1/internal/auth", "service1/internal/auth", "service1/internal/auth/check.go"},
		{"tools/tool2", "tools/tool2/cmd", "tools/tool2/cmd/api", "cmd/api", "tools/tool2/cmd/api/check.go"},
	} {
		const mod = "example.org/platform"
		defs := []gates.Gate{{Scope: tc.scope}}
		g := withModuleMetadata(defs, language.Target{Path: tc.target, Metadata: map[string]string{"module": mod, "project_root": tc.owner}})[0]
		if g.ModuleRoot != tc.owner || defs[0].ModuleRoot != "" {
			t.Error(g)
		}
		for _, name := range []string{"check.go", "./check.go", mod + "/" + tc.pkg + "/check.go"} {
			out := fmt.Sprintf(`{"Action":"output","Package":"%[1]s","Test":"TestCheck","Output":"%[2]s:12: error\n"}
{"Action":"fail","Package":"%[1]s","Test":"TestCheck"}
`, mod+"/"+tc.pkg, name)
			findings, err := (gates.GoTestAdapter{}).Parse(g, out, "")
			if err != nil || len(findings) != 1 || findings[0].File != tc.want {
				t.Error(name, findings, err)
			}
		}
	}
}
