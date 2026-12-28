package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app", "config.toml")
	cfg, err := Load(path)
	if err != nil || cfg != Default {
		t.Fatalf("initial load: %+v, %v", cfg, err)
	}
	cfg.Anime.Pattern = "{name_cn}"
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(path); err != nil || got != cfg {
		t.Fatalf("reload: %+v, %v", got, err)
	}
	if err := os.WriteFile(path, []byte(`[anime]
pattern = "{name_jp}"`), 0644); err != nil {
		t.Fatal(err)
	}
	cfg.Anime.Pattern = "{name_jp}"
	if got, err := Load(path); err != nil || got != cfg {
		t.Fatalf("partial config: %+v, %v", got, err)
	}
}

func TestLegacySettings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	legacy := []byte(`{"Pattern":"{name_cn}","Date":"YYYY","Theme":"dark"}`)
	if err := os.WriteFile(filepath.Join(dir, "native.json"), legacy, 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil || cfg.Anime.Pattern != "{name_cn}" || cfg.Anime.Date != "YYYY" || cfg.General.Theme != "dark" {
		t.Fatalf("legacy settings: %+v, %v", cfg, err)
	}
	cfg.General.Theme = "light"
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(path); err != nil || got != cfg {
		t.Fatalf("TOML precedence: %+v, %v", got, err)
	}
	if err := os.WriteFile(path, []byte("[anime"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("invalid TOML ignored")
	}
}
