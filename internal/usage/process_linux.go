package usage

import (
	"context"
	"os"
	"strconv"
	"strings"
)

// /proc/PID/stat fields 4, 22 and 24 are parent PID, start ticks and
// resident pages. The command field can contain spaces and parentheses.
func procStat(pid int) (processRecord, int64, error) {
	if pid <= 0 {
		return processRecord{}, 0, errObservation
	}
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return processRecord{}, 0, err
	}
	end := strings.LastIndexByte(string(data), ')')
	if end < 0 {
		return processRecord{}, 0, errObservation
	}
	fields := strings.Fields(string(data[end+1:]))
	if len(fields) < 22 {
		return processRecord{}, 0, errObservation
	}
	parent, e1 := strconv.Atoi(fields[1])
	start, e2 := strconv.ParseInt(fields[19], 10, 64)
	pages, e3 := strconv.ParseInt(fields[21], 10, 64)
	page := int64(os.Getpagesize())
	if e1 != nil || e2 != nil || e3 != nil || parent < 0 || pages < 0 || pages > (1<<53-1)/page {
		return processRecord{}, 0, errObservation
	}
	return processRecord{identity{pid, start}, parent}, pages * page, nil
}

func lookup(pid int) (processRecord, error) {
	p, _, err := procStat(pid)
	return p, err
}

func processTable(ctx context.Context) (map[int]processRecord, error) {
	dir, err := os.Open("/proc")
	if err != nil {
		return nil, err
	}
	defer func() { _ = dir.Close() }()
	names, err := dir.Readdirnames(maxProcesses + 1024)
	if err != nil || len(names) >= maxProcesses+1024 {
		return nil, errObservation
	}
	table := make(map[int]processRecord)
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		pid, err := strconv.Atoi(name)
		if err != nil {
			continue
		}
		if len(table) >= maxProcesses {
			return nil, errObservation
		}
		p, err := lookup(pid)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		table[pid] = p
	}
	return table, nil
}

func readResident(p processRecord) (int64, error) {
	current, n, err := procStat(p.pid)
	if err != nil {
		return 0, err
	}
	if current != p {
		return 0, errObservation
	}
	return n, nil
}
