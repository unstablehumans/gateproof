//go:build !darwin && !linux

package native

import (
	"os/exec"
	"time"

	"github.com/unstablehumans/gateproof/internal/execution"
)

func configureGroup(*exec.Cmd) error   { return execution.ErrUnsupported }
func stopGroup(int) error              { return execution.ErrUnsupported }
func groupStopped(int, time.Time) bool { return false }

func privateHandle(fd int) {}

func privateDescriptors() error { return execution.ErrUnsupported }
