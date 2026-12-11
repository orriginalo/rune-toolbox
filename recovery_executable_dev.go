//go:build !production

package main

import (
	"changeme/internal/storage"
	"path/filepath"
)

// A dev executable depends on the Vite server and must never enter a recovery kit.
func recoveryExecutable() (string, error) {
	layout, err := storage.Open()
	if err != nil {
		return "", err
	}
	return filepath.Join(layout.Programs(), "rune-toolbox", "rune-toolbox.exe"), nil
}
