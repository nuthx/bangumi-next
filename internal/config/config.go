package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/nuthx/bangumi-next/internal/rename"
	"github.com/pelletier/go-toml/v2"
)

type General struct {
	Theme mygo.ThemeSource `toml:"theme"`
}

type Settings struct {
	General General       `toml:"general"`
	Anime   rename.Format `toml:"anime"`
}

var Default = Settings{General: General{Theme: mygo.ThemeSystem}, Anime: rename.Default}

func Load(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return loadLegacy(filepath.Join(filepath.Dir(path), "native.json"))
	}
	if err != nil {
		return Default, err
	}
	cfg := Default
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return Default, err
	}
	return cfg, nil
}

// Read pre-TOML settings until the user saves config.toml.
func loadLegacy(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Default, nil
	}
	if err != nil {
		return Default, err
	}
	old := struct {
		rename.Format
		Theme mygo.ThemeSource
	}{Default.Anime, Default.General.Theme}
	if err := json.Unmarshal(data, &old); err != nil {
		return Default, err
	}
	return Settings{General: General{Theme: old.Theme}, Anime: old.Format}, nil
}

func Save(path string, cfg Settings) error {
	data, err := toml.Marshal(cfg)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
