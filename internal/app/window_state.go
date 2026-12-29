package app

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/nuthx/bangumi-next/internal/config"
)

// Keep the StateKey active so enabling memory mid-session captures this window.
type windowStateStore struct {
	path    string
	general *config.General
}

func (s windowStateStore) LoadWindowStates() (map[string]mygo.WindowState, error) {
	if !s.general.RememberWindow {
		return nil, nil
	}
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var states map[string]mygo.WindowState
	if err := json.Unmarshal(data, &states); err != nil {
		return nil, err
	}
	return states, nil
}

func (s windowStateStore) SaveWindowStates(states map[string]mygo.WindowState) error {
	if !s.general.RememberWindow {
		return nil
	}
	data, err := json.MarshalIndent(states, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(s.path+".tmp", data, 0644); err != nil {
		return err
	}
	return os.Rename(s.path+".tmp", s.path)
}
