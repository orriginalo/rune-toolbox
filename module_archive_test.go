package main

import (
	"archive/zip"
	"changeme/internal/modules"
	"os"
	"path/filepath"
	"testing"
)

func TestZipImportCreatesDataAndPreservesItOnReplacement(t *testing.T) {
	runtime, data := t.TempDir(), filepath.Join(t.TempDir(), "data")
	core, err := modules.NewWithData(runtime, data, nil)
	if err != nil {
		t.Fatal(err)
	}
	m := &ModuleManager{core: core}
	defer m.ServiceShutdown()
	archive := filepath.Join(t.TempDir(), "module.zip")
	makeZip := func(version string) {
		file, err := os.Create(archive)
		if err != nil {
			t.Fatal(err)
		}
		writer := zip.NewWriter(file)
		for name, body := range map[string]string{"wrapper/actual-module/manifest.json": `{"id":"rune-weather","name":"Weather","version":"` + version + `","type":"utility","ui":{"type":"static","entry":"ui/index.html"},"settings_schema":[{"key":"city","label":"City","type":"text","default":"Default"}]}`, "wrapper/actual-module/ui/index.html": version} {
			entry, _ := writer.Create(name)
			entry.Write([]byte(body))
		}
		writer.Close()
		file.Close()
	}
	makeZip("1.0.0")
	if err = m.ImportModuleArchive(archive); err != nil {
		t.Fatal(err)
	}
	m.install.work.Wait()
	first := m.GetModuleInstall()
	if first.Error != "" || first.Phase != "Установлен" {
		t.Fatal(first)
	}
	if _, err = os.Stat(filepath.Join(data, "rune-weather")); err != nil {
		t.Fatal("no data directory", err)
	}
	if err = core.SaveConfig("rune-weather", map[string]any{"city": "Current city"}); err != nil {
		t.Fatal(err)
	}
	makeZip("1.1.0")
	if err = m.ImportModuleArchive(archive); err != nil {
		t.Fatal(err)
	}
	m.install.work.Wait()
	second := m.GetModuleInstall()
	if second.Error != "" || second.OperationID == first.OperationID {
		t.Fatal("replacement operation", second)
	}
	config, err := os.ReadFile(filepath.Join(data, "rune-weather", "config.json"))
	if err != nil || string(config) == "" {
		t.Fatal(err)
	}
	result, err := core.ScanModules()
	if err != nil || len(result.Issues) > 0 || result.Modules[0].State.Settings["city"] != "Current city" {
		t.Fatal("lost settings", err, result)
	}
	before, _ := os.ReadFile(filepath.Join(runtime, "rune-weather", "ui", "index.html"))
	os.WriteFile(archive, []byte("broken zip"), 0600)
	if err = m.ImportModuleArchive(archive); err != nil {
		t.Fatal(err)
	}
	m.install.work.Wait()
	if m.GetModuleInstall().Error == "" {
		t.Fatal("broken ZIP accepted")
	}
	after, _ := os.ReadFile(filepath.Join(runtime, "rune-weather", "ui", "index.html"))
	if string(after) != string(before) {
		t.Fatal("failed import changed active runtime")
	}
}
