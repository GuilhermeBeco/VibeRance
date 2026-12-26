package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// ProcEntry is a running process row, shown like btop's process list.
type ProcEntry struct {
	PID   int
	Name  string
	RSSKB int
}

// RunningProcesses reads /proc and returns a sorted snapshot of running processes.
func RunningProcesses() []ProcEntry {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	var out []ProcEntry
	for _, e := range entries {
		if !e.IsDir() || !isDigits(e.Name()) {
			continue
		}
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		name, ok := procComm(pid)
		if !ok {
			continue
		}
		out = append(out, ProcEntry{PID: pid, Name: name, RSSKB: procRSSKB(pid)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].PID < out[j].PID
	})
	return out
}

// procComm reads /proc/<pid>/comm — the process name shown in btop-style lists.
func procComm(pid int) (string, bool) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid))
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(data)), true
}

// procRSSKB reads the resident set size from /proc/<pid>/status.
func procRSSKB(pid int) int {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				kb, err := strconv.Atoi(fields[1])
				if err == nil {
					return kb
				}
			}
		}
	}
	return 0
}
