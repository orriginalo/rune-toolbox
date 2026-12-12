package modules

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFXManifestAndStaticView(t *testing.T) {
	for _, kind := range []string{"widget", "utility", "service"} {
		m := Manifest{ID: "fx-only", Name: "Effects", Type: kind, Overlay: &Overlay{FX: "overlay/fx.html"}}
		if kind == "service" {
			m.Command = "unused"
		}
		if err := validateManifest(&m); err != nil {
			t.Fatal(kind, err)
		}
		if m.Overlay.HasWidget() {
			t.Fatal("FX-only module created dummy widget")
		}
	}
	for _, entry := range []string{"../fx.html", "fx.html", "/overlay/fx.html", "C:/fx.html", "overlay/fx.js", "https://localhost/fx.html"} {
		m := Manifest{ID: "fx", Name: "FX", Type: "widget", Overlay: &Overlay{FX: entry}}
		if validateManifest(&m) == nil {
			t.Fatal("unsafe FX entry accepted", entry)
		}
	}
	m, dir, _, _ := fixture(t, "utility")
	m.records["fixture"].manifest.Overlay = &Overlay{Entry: "overlay/index.html", FX: "effects/fx.html"}
	for _, entry := range []string{"overlay/index.html", "effects/fx.html"} {
		target := filepath.Join(dir, entry)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte("<!doctype html><head></head><body>effect</body>"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	fx, err := m.GetFXView("fixture")
	if err != nil {
		t.Fatal(err)
	}
	widget, err := m.GetOverlayView("fixture")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Split(fx.URL, "/")[2] == strings.Split(widget.URL, "/")[2] {
		t.Fatal("FX and widget origins collide")
	}
	response, err := http.Get(fx.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != 200 || !strings.Contains(string(body), "onFx:") || !strings.Contains(string(body), "fxDone:") {
		t.Fatal("FX SDK missing")
	}
	m.records["fixture"].manifest.Overlay = nil
	if _, err = m.GetFXView("fixture"); err == nil {
		t.Fatal("undeclared FX served")
	}
}

func TestMissingFXInstallLeavesCurrentModule(t *testing.T) {
	m, _, _, _ := fixture(t, "utility")
	stage := t.TempDir()
	manifest := []byte(`{"id":"fixture","name":"Replacement","type":"widget","overlay":{"fx":"overlay/missing.html"}}`)
	if err := os.WriteFile(filepath.Join(stage, "manifest.json"), manifest, 0600); err != nil {
		t.Fatal(err)
	}
	if err := m.InstallDirectory(stage, "fixture"); err == nil {
		t.Fatal("missing FX installed")
	}
	if m.records["fixture"].manifest.Name != "Fixture" {
		t.Fatal("current module replaced")
	}
}

func TestFXIPC(t *testing.T) {
	var events []Event
	m, err := New(t.TempDir(), func(e Event) { events = append(events, e) })
	if err != nil {
		t.Fatal(err)
	}
	r := &record{manifest: Manifest{ID: "slots", Overlay: &Overlay{FX: "overlay/fx.html"}}}
	m.consume(r, &process{}, `@@HUB:{"type":"fx","payload":{"effect":"jackpot","amount":42}}`, false)
	if len(events) != 1 || events[0].ModuleID != "slots" || events[0].Kind != "fx" || events[0].Revision == 0 || len(r.state.Logs) != 0 {
		t.Fatal(events, r.state.Logs)
	}
	if events[0].Data.(map[string]any)["amount"] != float64(42) {
		t.Fatal(events[0].Data)
	}
	data, _ := json.Marshal(map[string]any{"type": "fx", "payload": strings.Repeat("x", 65536)})
	m.consume(r, &process{}, "@@HUB:"+string(data), false)
	r.manifest.Overlay = nil
	m.consume(r, &process{}, `@@HUB:{"type":"fx","payload":null}`, false)
	if len(r.state.Logs) != 2 {
		t.Fatal("invalid FX not rejected")
	}
	for _, e := range events[1:] {
		if e.Kind == "fx" {
			t.Fatal("invalid FX forwarded")
		}
	}
}
