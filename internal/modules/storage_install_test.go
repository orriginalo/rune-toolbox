package modules

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func writeStaticFixture(t *testing.T, dir, id, version string) {
	t.Helper()
	os.MkdirAll(filepath.Join(dir, "ui"), 0700)
	os.WriteFile(filepath.Join(dir, "ui", "index.html"), []byte(version), 0600)
	data, _ := json.Marshal(map[string]any{"id": id, "name": "Widget", "version": version, "description": "Test", "type": "utility", "ui": map[string]string{"type": "static", "entry": "ui/index.html"}, "settings_schema": []map[string]any{{"key": "value", "type": "text", "label": "Value", "default": "default"}}})
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
}
func TestSharedDataMigrationAndRuntimeSwap(t *testing.T) {
	root, data := t.TempDir(), t.TempDir()
	dir := filepath.Join(root, "fixture")
	writeStaticFixture(t, dir, "fixture", "1.0.0")
	os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"value":"legacy"}`), 0600)
	os.Mkdir(filepath.Join(dir, ".data"), 0700)
	os.WriteFile(filepath.Join(dir, ".data", "private"), []byte("original"), 0600)
	m, err := NewWithData(root, data, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Shutdown()
	if _, err = m.ScanModules(); err != nil {
		t.Fatal(err)
	}
	if err = m.SaveConfig("fixture", map[string]any{"value": "current"}); err != nil {
		t.Fatal(err)
	}
	os.Remove(filepath.Join(data, "fixture", ".data", "private"))
	if _, err = m.ScanModules(); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(data, "fixture", ".data", "private")); !os.IsNotExist(err) {
		t.Fatal("deleted data resurrected on scan")
	}
	stage := filepath.Join(root, ".install-test")
	writeStaticFixture(t, stage, "fixture", "1.1.0")
	if err = m.InstallDirectory(stage, "fixture"); err != nil {
		t.Fatal(err)
	}
	r, err := m.lookup("fixture")
	if err != nil {
		t.Fatal(err)
	}
	if r.state.Settings["value"] != "current" || r.manifest.Version != "1.1.0" {
		t.Fatal("swap lost settings or version")
	}
	old, _ := os.ReadFile(filepath.Join(dir, "config.json"))
	if len(old) != 0 {
		t.Fatal("code contains migrated config after new clean install")
	}
}
func TestInstallerCannotReplaceSourceCheckout(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "fixture")
	writeStaticFixture(t, target, "fixture", "1.0.0")
	os.Mkdir(filepath.Join(target, ".git"), 0700)
	m, _ := New(root, nil)
	defer m.Shutdown()
	m.ScanModules()
	stage := filepath.Join(root, ".install-test")
	writeStaticFixture(t, stage, "fixture", "2.0.0")
	if err := m.InstallDirectory(stage, "fixture"); err == nil {
		t.Fatal("replaced source checkout")
	}
	b, _ := os.ReadFile(filepath.Join(target, "ui", "index.html"))
	if string(b) != "1.0.0" {
		t.Fatal("modified source")
	}
}
