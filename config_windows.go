//go:build windows

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	UnmuteOnAlarm      bool `json:"unmute_on_alarm"`
	AlarmVolume        int  `json:"alarm_volume"`
	RestoreAudioOnStop bool `json:"restore_audio_on_stop"`
}

func defaultConfig() Config {
	return Config{
		UnmuteOnAlarm:      true,
		AlarmVolume:        100,
		RestoreAudioOnStop: false,
	}
}

func loadConfig() (*Config, error) {
	path, err := appConfigPath()
	if err != nil {
		cfg := defaultConfig()
		return &cfg, nil
	}

	b, err := os.ReadFile(path)
	if err != nil {
		cfg := defaultConfig()
		return &cfg, nil
	}

	cfg := defaultConfig()
	if err := json.Unmarshal(b, &cfg); err != nil {
		return nil, err
	}
	cfg.AlarmVolume = clamp(cfg.AlarmVolume, 0, 100)
	return &cfg, nil
}

func saveConfig(cfg *Config) error {
	path, err := appConfigPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	cfg.AlarmVolume = clamp(cfg.AlarmVolume, 0, 100)
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}

func clamp(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
