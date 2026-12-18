package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	Port         int           `json:"port"`
	Destinations []Destination `json:"destinations"`
}

type Destination struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

func Load(path string) (Config, error) {
	var cfg Config

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}

	err = json.Unmarshal(data, &cfg)

	return cfg, err
}

func ResolvePath(explicit string) (string, error) {
	if explicit != "" {
		return filepath.Abs(explicit)
	}

	if p := os.Getenv("LFT_CONFIG"); p != "" {
		return filepath.Abs(p)
	}

	exe, err := os.Executable()
	if err == nil {
		p := filepath.Join(filepath.Dir(exe), "config.json")
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}

	if _, err := os.Stat("config.json"); err == nil {
		return filepath.Abs("config.json")
	}

	return "", fmt.Errorf("Config.json not found; pass -config or set LFT_CONFIG in the ENV")

}
