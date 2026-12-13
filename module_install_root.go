package main

import (
	"changeme/internal/modules"
	"changeme/internal/storage"
	"os"
	"path/filepath"
)

func installedModuleRoot(legacy string) (string, error) {
	layout, err := storage.Open()
	if err != nil {
		return "", err
	}
	root := filepath.Join(layout.Programs(), "modules")
	if err = os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	entries, err := os.ReadDir(legacy)
	if os.IsNotExist(err) {
		return root, nil
	}
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "pulse-radar" {
			continue
		}
		if modules.WasUninstalled(root, entry.Name()) {
			continue
		}
		src := filepath.Join(legacy, entry.Name())
		if _, err = os.Stat(filepath.Join(src, "manifest.json")); os.IsNotExist(err) {
			continue
		}
		target := filepath.Join(root, entry.Name())
		if _, err = os.Stat(target); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return "", err
		}
		data := layout.Module(entry.Name())
		marker := filepath.Join(data, ".migration-v1.json")
		if _, err = os.Stat(marker); os.IsNotExist(err) {
			for _, part := range []string{"config.json", ".toolbox.json", ".data"} {
				if err = storage.CopyMissing(filepath.Join(src, part), filepath.Join(data, part)); err != nil {
					return "", err
				}
			}
		}
		stage, err := os.MkdirTemp(root, ".install-*")
		if err != nil {
			return "", err
		}
		err = storage.CopyProgram(src, stage)
		if err == nil {
			err = os.Rename(stage, target)
		}
		os.RemoveAll(stage)
		if err != nil {
			return "", err
		}
	}
	return root, nil
}
