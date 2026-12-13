package modules

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveModulePreservesDataClosesViewsAndAllowsReinstall(t *testing.T) {
	root, data := t.TempDir(), t.TempDir()
	dir := filepath.Join(root, "fixture")
	writeStaticFixture(t, dir, "fixture", "1.0.0")
	m, err := NewWithData(root, data, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Shutdown()
	if _, err = m.ScanModules(); err != nil {
		t.Fatal(err)
	}
	if err = m.SaveConfig("fixture", map[string]any{"value": "retained"}); err != nil {
		t.Fatal(err)
	}
	view, err := m.GetModuleView(context.Background(), "fixture")
	if err != nil {
		t.Fatal(err)
	}
	if err = m.RemoveModule("fixture"); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("runtime remains in active catalog", err)
	}
	if !WasUninstalled(root, "fixture") {
		t.Fatal("bootstrap tombstone missing")
	}
	if _, err = http.Get(view.URL); err == nil {
		t.Fatal("static view remains served")
	}
	result, err := m.ScanModules()
	if err != nil || len(result.Modules) != 0 {
		t.Fatal("module resurrected", err)
	}
	stage := filepath.Join(root, ".reinstall")
	writeStaticFixture(t, stage, "fixture", "2.0.0")
	if err = m.InstallDirectory(stage, "fixture"); err != nil {
		t.Fatal(err)
	}
	r, err := m.lookup("fixture")
	if err != nil || r.state.Settings["value"] != "retained" {
		t.Fatal("settings lost after reinstall", err)
	}
	for _, id := range []string{"../fixture", "", ".", "C:/outside", "missing"} {
		if m.RemoveModule(id) == nil {
			t.Fatal("invalid/unknown removal accepted", id)
		}
	}
}
func TestRemoveModuleStopsServiceAndRefusesActiveActions(t *testing.T) {
	m, dir, _, _ := fixture(t, "service")
	if err := m.StartService("fixture"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { _, err := os.Stat(filepath.Join(dir, "parent.pid")); return err == nil })
	if err := m.RemoveModule("fixture"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.lookup("fixture"); err == nil {
		t.Fatal("removed service still registered")
	}
}
func TestRemoveModuleRefusesBusyOrSourceRepository(t *testing.T) {
	m, dir, _, _ := fixture(t, "utility")
	r, _ := m.lookup("fixture")
	r.action = &process{}
	if m.RemoveModule("fixture") == nil {
		t.Fatal("busy action interrupted")
	}
	r.action = nil
	os.Mkdir(filepath.Join(dir, ".git"), 0700)
	if m.RemoveModule("fixture") == nil {
		t.Fatal("source checkout removed")
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatal("refused deletion changed runtime")
	}
}
