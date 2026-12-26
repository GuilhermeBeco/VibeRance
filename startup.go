package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// autostartDir returns ~/.config/autostart.
func autostartDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "autostart"), nil
}

// currentExecutable returns the absolute path of the running binary.
func currentExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		return resolved, nil
	}
	return exe, nil
}

// ApplyAutostart writes (or removes) the autostart .desktop entry from cfg.
func ApplyAutostart(cfg *Config) error {
	dir, err := autostartDir()
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "vibrance.desktop")

	if !cfg.RunAtStartup {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}

	exe, err := currentExecutable()
	if err != nil {
		return err
	}
	line := exe
	if cfg.StartupInTray {
		line += " --tray"
	}

	iconLine := ""
	if exe, err := currentExecutable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exe), "icon.jpg")
		if _, err := os.Stat(candidate); err == nil {
			iconLine = fmt.Sprintf("Icon=%s\n", candidate)
		}
	}
	content := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=VibeRance
Comment=Toggle color saturation and variable refresh rate per app
%sExec=%s
X-GNOME-Autostart-enabled=true
`, iconLine, line)

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}
