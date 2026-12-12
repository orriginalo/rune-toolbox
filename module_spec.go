package main

import (
	"bytes"
	"changeme/internal/storage"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed docs/MODULE_SPEC.md
var bundledModuleSpec []byte

var specCopyMu sync.Mutex

// CopyModuleSpec puts a real, persistent file on the system clipboard.
func (m *ModuleManager) CopyModuleSpec() error {
	specCopyMu.Lock()
	defer specCopyMu.Unlock()
	if m.window == nil {
		return fmt.Errorf("окно Toolbox ещё не готово")
	}
	layout, err := storage.Open()
	if err != nil {
		return err
	}
	path, err := prepareModuleSpec(layout.Root)
	if err != nil {
		return fmt.Errorf("не удалось подготовить спецификацию: %w", err)
	}
	application.InvokeSync(func() { err = copyFileToClipboard(uintptr(m.window.NativeWindow()), path) })
	return err
}

func prepareModuleSpec(root string) (string, error) {
	sum := sha256.Sum256(bundledModuleSpec)
	dir := filepath.Join(root, "cache", "shared-docs", fmt.Sprintf("%x", sum[:16]))
	target := filepath.Join(dir, "MODULE_SPEC.md")
	if data, err := os.ReadFile(target); err == nil && bytes.Equal(data, bundledModuleSpec) {
		return target, nil
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	file, err := os.CreateTemp(dir, ".spec-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(bundledModuleSpec); err != nil {
		file.Close()
		return "", err
	}
	if err = file.Close(); err != nil {
		return "", err
	}
	if err = os.Rename(file.Name(), target); err != nil {
		return "", err
	}
	return target, nil
}
