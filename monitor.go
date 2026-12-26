package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Monitor struct {
	mu         sync.Mutex
	cfg        *Config
	prevCounts map[string]int  // last seen instance count per process name
	active     map[string]bool // "<process>|<op>" -> enable script fired and not yet disabled
}

func NewMonitor(cfg *Config) *Monitor {
	m := &Monitor{cfg: cfg, prevCounts: map[string]int{}, active: map[string]bool{}}
	// initialize counters to current state so existing processes don't trigger anything on startup
	m.primeCounts(cfg)
	return m
}

func (m *Monitor) primeCounts(cfg *Config) {
	if cfg == nil {
		return
	}
	for _, app := range cfg.Apps {
		if app.Binary == "" {
			continue
		}
		key := binaryOf(app.Binary)
		if _, seen := m.prevCounts[key]; !seen {
			m.prevCounts[key] = countInstances(key)
		}
	}
}

// binaryOf returns the match key for a config entry. Config entries match by
// process name (the comm shown in process lists), so game launchers / Proton
// processes are matched by what btop shows, not by the exe path basename.
func binaryOf(path string) string {
	base := path
	if i := strings.LastIndexAny(base, "/\\"); i >= 0 {
		base = base[i+1:]
	}
	if strings.HasSuffix(base, ".exe") {
		base = base[:len(base)-4]
	}
	return base
}

func isDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// countInstances returns how many running processes have the given comm name.
func countInstances(pattern string) int {
	target := binaryOf(pattern)
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0
	}
	n := 0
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
		if binaryOf(name) == target {
			n++
		}
	}
	return n
}

// UpdateConfig swaps the active config without resetting detection state, so
// existing processes don't spuriously retrigger scripts. New patterns are
// initialized to the current instance count (no immediate fire). Binaries
// removed from the config have their active ops disabled and their state pruned.
func (m *Monitor) UpdateConfig(cfg *Config) {
	m.mu.Lock()
	defer m.mu.Unlock()
	keep := map[string]bool{}
	for _, app := range cfg.Apps {
		if app.Binary == "" {
			continue
		}
		keep[binaryOf(app.Binary)] = true
	}
	// disable ops whose app is no longer configured
	for key, wasActive := range m.active {
		if !wasActive {
			continue
		}
		parts := strings.Split(key, "|")
		if len(parts) != 2 || keep[parts[0]] {
			continue
		}
		if parts[1] == "sat" {
			go RunScript(cfg.Scripts.ColorSaturationDisable)
		} else if parts[1] == "vrr" {
			go RunScript(cfg.Scripts.VariableRefreshRateDisable)
		}
		delete(m.active, key)
	}
	// prune state for removed binaries
	for k := range m.prevCounts {
		if !keep[k] {
			delete(m.prevCounts, k)
		}
	}
	m.cfg = cfg
	// initialize counters for brand-new patterns (no immediate triggering)
	for _, app := range cfg.Apps {
		if app.Binary == "" {
			continue
		}
		key := binaryOf(app.Binary)
		if _, seen := m.prevCounts[key]; !seen {
			m.prevCounts[key] = countInstances(key)
		}
	}
}

// Run polls the process list and triggers scripts on transitions.
func (m *Monitor) Run(stop <-chan struct{}) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-stop:
			return
		case <-tick.C:
			m.pollOnce()
		}
	}
}

func (m *Monitor) pollOnce() {
	m.mu.Lock()
	cfg := m.cfg
	m.mu.Unlock()
	if cfg == nil {
		return
	}
	counts := map[string]int{}
	for _, app := range cfg.Apps {
		if app.Binary == "" {
			continue
		}
		key := binaryOf(app.Binary)
		if _, seen := counts[key]; !seen {
			counts[key] = countInstances(key)
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	for _, app := range cfg.Apps {
		if app.Binary == "" {
			continue
		}
		key := binaryOf(app.Binary)
		cur := counts[key]
		prev := m.prevCounts[key]
		m.prevCounts[key] = cur

		if app.ColorSaturation {
			actKey := key + "|sat"
			if prev == 0 && cur > 0 && !m.active[actKey] {
				m.active[actKey] = true
				go RunScript(cfg.Scripts.ColorSaturationEnable)
			} else if prev > 0 && cur == 0 && m.active[actKey] {
				m.active[actKey] = false
				go RunScript(cfg.Scripts.ColorSaturationDisable)
			}
		}
		if app.VariableRefreshRate {
			actKey := key + "|vrr"
			if prev == 0 && cur > 0 && !m.active[actKey] {
				m.active[actKey] = true
				go RunScript(cfg.Scripts.VariableRefreshRateEnable)
			} else if prev > 0 && cur == 0 && m.active[actKey] {
				m.active[actKey] = false
				go RunScript(cfg.Scripts.VariableRefreshRateDisable)
			}
		}
	}
}

// RunningApps returns the current running instances counts for display.
func (m *Monitor) RunningApps() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []string
	for binary, n := range m.prevCounts {
		if n > 0 {
			out = append(out, fmt.Sprintf("%s (%d)", binary, n))
		}
	}
	return out
}
