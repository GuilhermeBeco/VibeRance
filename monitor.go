package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Monitor struct {
	mu        sync.Mutex
	cfg       *Config
	appCounts map[string]int
}

func NewMonitor(cfg *Config) *Monitor {
	return &Monitor{cfg: cfg, appCounts: map[string]int{}}
}

func (m *Monitor) UpdateConfig(cfg *Config) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cfg = cfg
	m.appCounts = map[string]int{} // reconcile on next poll
}

func binaryOf(path string) string {
	base := filepath.Base(path)
	if i := strings.LastIndex(base, ".exe"); i > 0 {
		return base[:i]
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

// countInstances returns how many processes whose executable basename matches pattern.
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
		exe, err := os.Readlink(fmt.Sprintf("/proc/%s/exe", e.Name()))
		if err != nil {
			continue
		}
		if binaryOf(exe) == target {
			n++
		}
	}
	return n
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
		counts[app.Binary] = countInstances(app.Binary)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, app := range cfg.Apps {
		if app.Binary == "" {
			continue
		}
		prev := m.appCounts[app.Binary]
		cur := counts[app.Binary]
		m.appCounts[app.Binary] = cur
		if app.ColorSaturation && prev == 0 && cur > 0 {
			RunScript(cfg.Scripts.ColorSaturationEnable)
		} else if app.ColorSaturation && prev > 0 && cur == 0 {
			RunScript(cfg.Scripts.ColorSaturationDisable)
		}
		if app.VariableRefreshRate && prev == 0 && cur > 0 {
			RunScript(cfg.Scripts.VariableRefreshRateEnable)
		} else if app.VariableRefreshRate && prev > 0 && cur == 0 {
			RunScript(cfg.Scripts.VariableRefreshRateDisable)
		}
	}
}

// RunningApps returns the current running instances counts for display.
func (m *Monitor) RunningApps() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []string
	for binary, n := range m.appCounts {
		if n > 0 {
			out = append(out, fmt.Sprintf("%s (%d)", binary, n))
		}
	}
	return out
}
