package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// wrapperDir returns ~/.local/share/vibrance — where generated enable/disable
// wrappers live. The user's original toggle scripts stay untouched.
func wrapperDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "vibrance"), nil
}

// Generated from the user's toggle scripts, but made idempotent:
// each wrapper only acts when the display is not already in the desired state.
var enableColorSaturationScript = `#!/bin/bash
STATE_FILE="${XDG_RUNTIME_DIR:-/tmp}/nvibrant-state"
if [[ "$(cat "$STATE_FILE" 2>/dev/null)" != "330" ]]; then
    nvibrant 0 330
    echo 330 > "$STATE_FILE"
    notify-send "Display" "Vibrance enabled"
fi
`

var disableColorSaturationScript = `#!/bin/bash
STATE_FILE="${XDG_RUNTIME_DIR:-/tmp}/nvibrant-state"
nvibrant 0 0
echo 0 > "$STATE_FILE"
notify-send "Display" "Vibrance disabled"
`

var enableVrrScript = `#!/bin/bash
CURRENT_STATUS=$(kscreen-doctor -o | grep -i "Vrr:")
if [[ "$CURRENT_STATUS" == *"Never"* ]]; then
    kscreen-doctor output.1.vrrpolicy.automatic
    notify-send "Display" "Variable Refresh Rate Enabled"
fi
`

var disableVrrScript = `#!/bin/bash
kscreen-doctor output.1.vrrpolicy.never
notify-send "Display" "Variable Refresh Rate Disabled"
`

// GenerateWrappers writes the four idempotent wrapper scripts and returns their paths.
func GenerateWrappers() (map[string]string, error) {
	dir, err := wrapperDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	files := map[string]string{
		"enable_color_saturation.sh":       enableColorSaturationScript,
		"disable_color_saturation.sh":      disableColorSaturationScript,
		"enable_variable_refresh_rate.sh":  enableVrrScript,
		"disable_variable_refresh_rate.sh": disableVrrScript,
	}
	out := map[string]string{}
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o755); err != nil {
			return nil, fmt.Errorf("write wrapper %s: %w", name, err)
		}
		out[name] = p
	}
	return out, nil
}

// ApplyWrapperDefaults fills in empty script paths with the generated wrappers.
func ApplyWrapperDefaults(cfg *Config) error {
	wrappers, err := GenerateWrappers()
	if err != nil {
		return err
	}
	if cfg.Scripts.ColorSaturationEnable == "" {
		cfg.Scripts.ColorSaturationEnable = wrappers["enable_color_saturation.sh"]
	}
	if cfg.Scripts.ColorSaturationDisable == "" {
		cfg.Scripts.ColorSaturationDisable = wrappers["disable_color_saturation.sh"]
	}
	if cfg.Scripts.VariableRefreshRateEnable == "" {
		cfg.Scripts.VariableRefreshRateEnable = wrappers["enable_variable_refresh_rate.sh"]
	}
	if cfg.Scripts.VariableRefreshRateDisable == "" {
		cfg.Scripts.VariableRefreshRateDisable = wrappers["disable_variable_refresh_rate.sh"]
	}
	return nil
}
