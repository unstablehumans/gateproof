//go:build darwin || linux

package native

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestNativeDescriptor(t *testing.T) {
	if os.Getenv("GP_SYNTHETIC_DESCRIPTOR") == "1" {
		e, r := helperRequest(t, "fd")
		result := e.Run(t.Context(), r)
		if result.Err != nil || result.ExitCode != 0 {
			t.Fatal("ambient descriptor reached direct gate", result.Err, result.ExitCode)
		}
		return
	}
	file, err := os.CreateTemp(t.TempDir(), "synthetic")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Symlink(bin, filepath.Join(dir, "self")); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "./self", "-test.run=^TestNativeDescriptor$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GP_SYNTHETIC_DESCRIPTOR=1")
	cmd.ExtraFiles = []*os.File{nil, nil, nil, nil, nil, nil, file}
	if data, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(data))
	}
}
