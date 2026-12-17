package config

import (
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	LastTab int `toml:"last_tab"`

	RefreshSec int `toml:"refresh_sec"`

	ConfirmDelete bool `toml:"confirm_delete"`
}

const NumTabs = 5

func Default() *Config {
	return &Config{
		LastTab:       0,
		RefreshSec:    0,
		ConfirmDelete: true,
	}
}

func GetConfigPath() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = os.Getenv("HOME") + "/.config"
	}
	return filepath.Join(configDir, "nmtui", "config.toml")
}

func LoadConfig() (*Config, error) {
	path := GetConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Default(), nil
		}
		return nil, err
	}

	cfg := Default()
	if err := toml.Unmarshal(data, &cfg); err != nil {

		return Default(), nil
	}
	cfg.normalize()
	return cfg, nil
}

func (c *Config) normalize() {
	if c.LastTab < 0 || c.LastTab >= NumTabs {
		c.LastTab = 0
	}
	if c.RefreshSec < 0 {
		c.RefreshSec = 0
	}

	if c.RefreshSec > 0 && c.RefreshSec < 5 {
		c.RefreshSec = 5
	}
	if c.RefreshSec > 3600 {
		c.RefreshSec = 3600
	}
}

func SaveConfig(cfg *Config) error {
	path := GetConfigPath()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	data, err := toml.Marshal(cfg)
	if err != nil {
		return err
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
