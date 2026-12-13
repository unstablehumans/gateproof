package gates

import (
	"path"
	"path/filepath"
)

// resolveReportedPath resolves one reported file location: a relative
// location joins the gate's working scope so findings stay
// workspace-relative; an absolute location passes through unchanged for
// runner-level relativization. Every adapter that receives tool-reported
// paths resolves them through this helper so all gates share the text
// adapter's path semantics.
func resolveReportedPath(gate Gate, reported string) string {
	if filepath.IsAbs(reported) {
		return reported
	}
	return path.Join(gate.Scope, reported)
}
