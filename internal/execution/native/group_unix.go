//go:build darwin || linux

package native

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"syscall"
	"time"
)

func configureGroup(cmd *exec.Cmd) error {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return nil
}

func stopGroup(pid int) error {
	err := syscall.Kill(-pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}

func groupStopped(pid int, until time.Time) bool {
	for {
		if errors.Is(syscall.Kill(-pid, 0), syscall.ESRCH) {
			return true
		}
		if time.Now().After(until) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func privateHandle(fd int) { syscall.CloseOnExec(fd) }

// ExtraFiles is an explicit grant, but Unix also preserves any descriptors
// inherited without FD_CLOEXEC. Clear those grants before starting a child.
func privateDescriptors() error {
	path := "/dev/fd"
	if runtime.GOOS == "linux" {
		path = "/proc/self/fd"
	}
	// Read names only. On macOS fstatat on a descriptor that has
	// closed since enumeration can fail with EBADF.
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	entries, err := dir.Readdirnames(-1)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if fd, err := strconv.Atoi(entry); err == nil && fd >= 3 {
			privateHandle(fd)
		}
	}
	return nil
}
