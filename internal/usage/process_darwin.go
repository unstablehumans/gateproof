package usage

import (
	"context"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

func processInfo(k *unix.KinfoProc) processRecord {
	return processRecord{identity{int(k.Proc.P_pid), k.Proc.P_starttime.Nano()}, int(k.Eproc.Ppid)}
}

func lookup(pid int) (processRecord, error) {
	k, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil {
		return processRecord{}, err
	}
	return processInfo(k), nil
}

func processTable(ctx context.Context) (map[int]processRecord, error) {
	list, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, err
	}
	if len(list) > maxProcesses {
		return nil, errObservation
	}
	result := make(map[int]processRecord, len(list))
	for i := range list {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		p := processInfo(&list[i])
		result[p.pid] = p
	}
	return result, nil
}

// The Darwin proc_info PIDINFO call with PROC_PIDTASKINFO returns
// struct proc_taskinfo (six 64-bit counters, then twelve 32-bit fields).
// Use the kernel ABI directly so the CLI still builds with CGO_ENABLED=0.
func readResident(p processRecord) (int64, error) {
	const pidInfo, taskInfo = 2, 4
	var info [12]int64
	n, _, errno := syscall.Syscall6(syscall.SYS_PROC_INFO, pidInfo, uintptr(p.pid), taskInfo, 0, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info)) //nolint:gosec // G103: the synchronous syscall writes at most sizeof(info) bytes to the aligned, pointer-free buffer.
	if errno != 0 {
		return 0, errno
	}
	if n != unsafe.Sizeof(info) {
		return 0, errObservation
	}
	return info[1], nil
}
