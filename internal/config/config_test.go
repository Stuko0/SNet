package config

import (
	"os"
	"path/filepath"
	"testing"
)

func conHomeTemporal(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	t.Setenv("XDG_CONFIG_HOME", "")
	return filepath.Join(tmpDir, ".config", "nmtui", "config.toml")
}

func TestLoadSinArchivoDevuelveDefaults(t *testing.T) {
	conHomeTemporal(t)

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("should not fail without a file: %v", err)
	}
	def := Default()
	if cfg.LastTab != def.LastTab {
		t.Errorf("LastTab = %d, expected %d", cfg.LastTab, def.LastTab)
	}
	if cfg.ConfirmDelete != def.ConfirmDelete {
		t.Errorf("ConfirmDelete = %v, expected %v", cfg.ConfirmDelete, def.ConfirmDelete)
	}
}

func TestSaveYLoadRoundtrip(t *testing.T) {
	path := conHomeTemporal(t)

	cfg := Default()
	cfg.LastTab = 3
	cfg.RefreshSec = 30
	cfg.ConfirmDelete = false
	if err := SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file was not created: %v", err)
	}

	got, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if got.LastTab != 3 || got.RefreshSec != 30 || got.ConfirmDelete {
		t.Errorf("roundtrip incorrecto: %+v", got)
	}
}

func TestLoadConfigCorruptaNoRompe(t *testing.T) {
	path := conHomeTemporal(t)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("this is not = = toml [[["), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("should fall back to defaults instead of failing: %v", err)
	}
	if cfg.LastTab != 0 {
		t.Errorf("LastTab = %d, expected 0 (default)", cfg.LastTab)
	}
}

func TestNormalizeFixesInvalidValues(t *testing.T) {
	cases := []struct {
		desc string
		in   Config
		want Config
	}{
		{"tab negativa", Config{LastTab: -1, ConfirmDelete: true}, Config{LastTab: 0, ConfirmDelete: true}},
		{"tab out of range", Config{LastTab: 99, ConfirmDelete: true}, Config{LastTab: 0, ConfirmDelete: true}},
		{"valid tab is respected", Config{LastTab: 4, ConfirmDelete: true}, Config{LastTab: 4, ConfirmDelete: true}},
		{"refresh negativo", Config{RefreshSec: -5}, Config{RefreshSec: 0}},
		{"too-low refresh is raised", Config{RefreshSec: 1}, Config{RefreshSec: 5}},
		{"valid refresh is respected", Config{RefreshSec: 30}, Config{RefreshSec: 30}},
		{"huge refresh is capped", Config{RefreshSec: 99999}, Config{RefreshSec: 3600}},
	}
	for _, c := range cases {
		got := c.in
		got.normalize()
		if got.LastTab != c.want.LastTab {
			t.Errorf("%s: LastTab = %d, expected %d", c.desc, got.LastTab, c.want.LastTab)
		}
		if got.RefreshSec != c.want.RefreshSec {
			t.Errorf("%s: RefreshSec = %d, expected %d", c.desc, got.RefreshSec, c.want.RefreshSec)
		}
	}
}

func TestSaveEsAtomico(t *testing.T) {
	path := conHomeTemporal(t)
	if err := SaveConfig(Default()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("temporary file left behind %s.tmp", path)
	}
}

func TestNumTabsEsPositivo(t *testing.T) {
	if NumTabs <= 0 {
		t.Fatal("NumTabs must be positive")
	}

	cfg := Config{LastTab: NumTabs - 1}
	cfg.normalize()
	if cfg.LastTab != NumTabs-1 {
		t.Errorf("last valid index (%d) was normalized to %d", NumTabs-1, cfg.LastTab)
	}
}
