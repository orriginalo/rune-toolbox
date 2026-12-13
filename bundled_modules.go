package main

import (
	"changeme/internal/modules"
	"embed"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

//go:embed all:bundled-modules
var bundledModules embed.FS

func installBundledModules(root string) error {
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	entries, err := fs.ReadDir(bundledModules, "bundled-modules")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		id := entry.Name()
		if modules.WasUninstalled(root, id) {
			continue
		}
		target := filepath.Join(root, id)
		if _, err := os.Stat(target); err == nil {
			continue
		}
		tmp, err := os.MkdirTemp(root, ".rune-install-"+id+"-")
		if err != nil {
			return err
		}
		sub, err := fs.Sub(bundledModules, "bundled-modules/"+id)
		if err != nil {
			return err
		}
		err = fs.WalkDir(sub, ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			dest := filepath.Join(tmp, filepath.FromSlash(path))
			if d.IsDir() {
				return os.MkdirAll(dest, 0700)
			}
			data, err := fs.ReadFile(sub, path)
			if err != nil {
				return err
			}
			return os.WriteFile(dest, data, 0600)
		})
		if err == nil {
			err = os.Rename(tmp, target)
		}
		if filepath.Dir(tmp) == filepath.Clean(root) && strings.HasPrefix(filepath.Base(tmp), ".rune-install-") {
			_ = os.RemoveAll(tmp)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
