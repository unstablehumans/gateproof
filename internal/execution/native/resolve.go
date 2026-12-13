package native

import (
	"fmt"
	"os/exec"
)

// Resolve locates an executable on the host PATH. The composition root
// uses it to build the authorization policy before an assessment starts;
// a missing executable is an explicit error naming the program.
func Resolve(program string) (string, error) {
	path, err := exec.LookPath(program)
	if err != nil {
		return "", fmt.Errorf("native: resolve %q: %w", program, err)
	}
	return path, nil
}
