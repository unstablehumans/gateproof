//go:build unix

package main

import (
	"os"
	"os/exec"
	"testing"
)

// Exercise main in a child test binary so a real SIGPIPE cannot terminate
// the parent test runner. Close the reader before starting the process.
func TestClosedOutputPipe(t *testing.T) {
	if len(os.Args) == 4 && os.Args[2] == "--" {
		os.Args = []string{os.Args[0], os.Args[3]}
		main()
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, stream := range []string{"stdout", "stderr"} {
		t.Run(stream, func(t *testing.T) {
			reader, writer, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = writer.Close() }()
			if err := reader.Close(); err != nil {
				t.Fatal(err)
			}
			arg := "version"
			if stream == "stderr" {
				arg = "--invalid"
			}
			cmd := exec.CommandContext(t.Context(), binary, "-test.run=^TestClosedOutputPipe$", "--", arg)
			cmd.Env = []string{}
			if stream == "stdout" {
				cmd.Stdout = writer
			} else {
				cmd.Stderr = writer
			}
			err = cmd.Run()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 4 {
				t.Fatalf("closed %s returned %v, want exit 4", stream, err)
			}
		})
	}
}
