//go:build !production

package main

import (
	"os"
	"path/filepath"
)

func moduleRoot() (string, error) {
	root, err := os.Getwd()
	if err != nil {
		return "", err
	}
	workspace := filepath.Dir(root)
	sharedModules := filepath.Join(workspace, "modules")
	if spec, err := os.Stat(filepath.Join(workspace, "docs", "MODULE_SPEC.md")); err == nil && !spec.IsDir() {
		if modules, err := os.Stat(sharedModules); err == nil && modules.IsDir() {
			return installedModuleRoot(sharedModules)
		}
	}
	return installedModuleRoot(filepath.Join(root, "modules"))
}
