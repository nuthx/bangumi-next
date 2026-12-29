package config

import (
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/nuthx/bangumi-next/internal/rename"
	"github.com/pelletier/go-toml/v2"
)

type General struct {
	Theme          mygo.ThemeSource `toml:"theme"`
	WindowVibrancy bool             `toml:"window_vibrancy"`
	RememberWindow bool             `toml:"remember_window"`
}

type Settings struct {
	General General       `toml:"general"`
	Anime   rename.Format `toml:"anime"`
}

var Default = Settings{General: General{Theme: mygo.ThemeSystem, WindowVibrancy: true, RememberWindow: true}, Anime: rename.Default}

func Load(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Default, nil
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
