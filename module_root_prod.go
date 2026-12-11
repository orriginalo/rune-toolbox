//go:build production

package main

import (
	"os"
	"path/filepath"
)

func moduleRoot() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return installedModuleRoot(filepath.Join(filepath.Dir(exe), "modules"))
}
