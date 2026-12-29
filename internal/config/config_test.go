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
