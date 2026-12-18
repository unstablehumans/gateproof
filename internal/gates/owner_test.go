package gates

import "testing"

func TestServicePackagePaths(t *testing.T) {
	g := Gate{Module: "example.org/m", ModuleRoot: ".", Scope: "service1/cmd"}
	for pkg, want := range map[string]string{"example.org/m/service2": "service2/check.go", "example.org/more": "service1/cmd/check.go", "example.org/m/service1": "service1/check.go"} {
		if got := resolveGoTestPath(g, pkg, "check.go"); got != want {
			t.Errorf("%s: %s", pkg, got)
		}
	}
}
