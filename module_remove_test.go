package main

import (
	"changeme/internal/modules"
	"os"
	"path/filepath"
	"testing"
)

func TestUninstalledBundledModuleDoesNotReturn(t *testing.T) {
	root := t.TempDir()
	if err := installBundledModules(root); err != nil {
		t.Fatal(err)
	}
	m, err := modules.NewWithData(root, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Shutdown()
	if _, err = m.ScanModules(); err != nil {
		t.Fatal(err)
	}
	if err = m.RemoveModule("rune-timer"); err != nil {
		t.Fatal(err)
	}
	if err = installBundledModules(root); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(root, "rune-timer")); !os.IsNotExist(err) {
		t.Fatal("removed bundled module resurrected", err)
	}
	if _, err = os.Stat(filepath.Join(root, "rune-notes", "manifest.json")); err != nil {
		t.Fatal("unrelated module changed", err)
	}
}
func TestUninstalledLegacyModuleDoesNotReturn(t *testing.T) {
	t.Setenv("RUNE_HOME", t.TempDir())
	legacy := t.TempDir()
	if err := installBundledModules(legacy); err != nil {
		t.Fatal(err)
	}
	root, err := installedModuleRoot(legacy)
	if err != nil {
		t.Fatal(err)
	}
	m, err := modules.NewWithData(root, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Shutdown()
	if _, err = m.ScanModules(); err != nil {
		t.Fatal(err)
	}
	if err = m.RemoveModule("rune-timer"); err != nil {
		t.Fatal(err)
	}
	if _, err = installedModuleRoot(legacy); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(root, "rune-timer")); !os.IsNotExist(err) {
		t.Fatal("legacy bootstrap resurrected removed module", err)
	}
}
