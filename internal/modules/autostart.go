package modules

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type modulePreferences struct {
	Autostart *bool `json:"autostart"`
}

func readAutostart(dir string, fallback bool) (bool, error) {
	data, err := os.ReadFile(filepath.Join(dir, ".toolbox.json"))
	if errors.Is(err, os.ErrNotExist) {
		return fallback, nil
	}
	if err != nil {
		return false, err
	}
	var prefs modulePreferences
	if err = json.Unmarshal(data, &prefs); err != nil {
		return false, fmt.Errorf("invalid module preferences: %w", err)
	}
	if prefs.Autostart == nil {
		return fallback, nil
	}
	return *prefs.Autostart, nil
}

// Preference applies on the next discovery/startup; it never starts or stops a running service.
func (m *Manager) SetAutostart(id string, enabled bool) error {
	m.operations.Lock()
	defer m.operations.Unlock()
	record, err := m.lookup(id)
	if err != nil {
		return err
	}
	if record.manifest.Type != "service" && record.manifest.Type != "hybrid" {
		return errors.New("autostart is only available for service and hybrid modules")
	}
	if err = writeJSONFile(record.dataDirectory(), ".toolbox.json", modulePreferences{Autostart: &enabled}); err != nil {
		return err
	}
	m.mu.Lock()
	record.manifest.Autostart = enabled
	m.mu.Unlock()
	return nil
}
