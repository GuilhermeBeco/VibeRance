package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type AppEntry struct {
	Binary              string `json:"binary"`
	ColorSaturation     bool   `json:"color_saturation"`
	VariableRefreshRate bool   `json:"variable_refresh_rate"`
}

type Config struct {
	CloseToTray   bool `json:"close_to_tray"`
	RunAtStartup  bool `json:"run_at_startup"`
	StartupInTray bool `json:"startup_in_tray"`
	Scripts       struct {
		ColorSaturationEnable      string `json:"color_saturation_enable"`
		ColorSaturationDisable     string `json:"color_saturation_disable"`
		VariableRefreshRateEnable  string `json:"variable_refresh_rate_enable"`
		VariableRefreshRateDisable string `json:"variable_refresh_rate_disable"`
	} `json:"scripts"`
	Apps []AppEntry `json:"apps"`
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".vibe-config.json"), nil
}

func LoadConfig() (*Config, error) {
	p, err := configPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("invalid config %s: %w", p, err)
	}
	return &cfg, nil
}

func SaveConfig(cfg *Config) error {
	p, err := configPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}
