package main

import (
	"changeme/internal/storage"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

func (m *ModuleManager) GetModuleOrder() ([]string, error) {
	m.orderMu.Lock()
	defer m.orderMu.Unlock()
	layout, err := storage.Open()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(layout.Module("rune-toolbox"), "module_order.json"))
	if errors.Is(err, os.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var ids []string
	err = json.Unmarshal(data, &ids)
	return ids, err
}
func (m *ModuleManager) SaveModuleOrder(ids []string) error {
	m.orderMu.Lock()
	defer m.orderMu.Unlock()
	if len(ids) > 10000 {
		return errors.New("слишком много модулей")
	}
	seen := map[string]bool{}
	clean := make([]string, 0, len(ids))
	for _, id := range ids {
		if len(id) > 256 {
			return errors.New("недопустимый ID модуля")
		}
		if id != "" && !seen[id] {
			seen[id] = true
			clean = append(clean, id)
		}
	}
	layout, err := storage.Open()
	if err != nil {
		return err
	}
	dir := layout.Module("rune-toolbox")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".module-order-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	data, err := json.MarshalIndent(clean, "", "  ")
	if err == nil {
		_, err = file.Write(data)
	}
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), filepath.Join(dir, "module_order.json"))
}
