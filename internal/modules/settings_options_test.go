package modules

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func number(n float64) *float64 { return &n }
func TestSliderSchemaAndValues(t *testing.T) {
	f := Field{Key: "delay", Label: "Delay", Type: "number", Display: "slider", Min: number(0), Max: number(10), Step: number(.1), Default: float64(1)}
	m := Manifest{ID: "slider", Name: "Slider", Type: "utility", Command: "unused", SettingsSchema: []Field{f}}
	if err := validateManifest(&m); err != nil {
		t.Fatal(err)
	}
	for _, value := range []float64{0, .1, 1.2, 10} {
		if err := validateValue(f, value); err != nil {
			t.Fatal(err)
		}
	}
	for _, value := range []float64{-.1, 10.1, .15, math.NaN(), math.Inf(1)} {
		if err := validateValue(f, value); err == nil {
			t.Fatal("invalid number accepted", value)
		}
	}
	for _, change := range []func(*Field){func(f *Field) { f.Min = nil }, func(f *Field) { f.Max = number(0) }, func(f *Field) { f.Step = number(0) }, func(f *Field) { f.Default = float64(11) }} {
		bad := f
		change(&bad)
		m.SettingsSchema = []Field{bad}
		if err := validateManifest(&m); err == nil {
			t.Fatal("invalid slider accepted", bad)
		}
	}
}
func TestUserAutostartPersistsWithoutImmediateStart(t *testing.T) {
	m, dir, _, _ := fixture(t, "service")
	if err := m.SetAutostart("fixture", true); err != nil {
		t.Fatal(err)
	}
	if m.records["fixture"].service != nil {
		t.Fatal("enabling autostart started process immediately")
	}
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 {
		t.Fatal("manifest lost")
	}
	if err = m.Shutdown(); err != nil {
		t.Fatal(err)
	}
	again, err := New(m.root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Shutdown()
	result, err := again.ScanModules()
	if err != nil || len(result.Issues) > 0 {
		t.Fatalf("scan: %+v %v", result, err)
	}
	if !result.Modules[0].Manifest.Autostart || !result.Modules[0].State.Running {
		t.Fatal("user autostart not restored")
	}
	if err = again.SetAutostart("fixture", false); err != nil {
		t.Fatal(err)
	}
	if again.records["fixture"].service == nil {
		t.Fatal("disabling autostart stopped current process")
	}
	if err = again.Shutdown(); err != nil {
		t.Fatal(err)
	}
	last, err := New(m.root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer last.Shutdown()
	result, err = last.ScanModules()
	if err != nil || len(result.Issues) > 0 {
		t.Fatal(err, result.Issues)
	}
	if result.Modules[0].Manifest.Autostart || result.Modules[0].State.Running {
		t.Fatal("disabled autostart ignored")
	}
	if err = last.SetAutostart("../unknown", true); err == nil {
		t.Fatal("unknown module accepted")
	}
}
