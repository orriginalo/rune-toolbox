package modules

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOverlayManifestModes(t *testing.T) {
	for _, raw := range []string{`{"id":"widget","name":"Widget","type":"widget","overlay":{"entry":"overlay/index.html","pinnable":true}}`, `{"id":"auto","name":"Auto","type":"service","command":"unused","actions":[{"id":"check","label":"Check"}],"overlay":{"quick_toggle":true,"quick_actions":["check"]}}`, `{"id":"combo","name":"Combo","type":"hybrid","command":"unused","overlay":{"entry":"overlay/index.html"}}`} {
		var m Manifest
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			t.Fatal(err)
		}
		if err := validateManifest(&m); err != nil {
			t.Fatal(err)
		}
		if m.Overlay.Width != 340 || m.Overlay.Height != 220 {
			t.Fatal("missing defaults")
		}
	}
	for _, raw := range []string{`{"id":"w","name":"W","type":"widget","command":"exe","overlay":{"entry":"overlay/index.html"}}`, `{"id":"w","name":"W","type":"widget","overlay":{"entry":"../index.html"}}`, `{"id":"w","name":"W","type":"widget","overlay":{"quick_toggle":true}}`, `{"id":"w","name":"W","type":"utility","command":"exe","overlay":{"quick_actions":["missing"]}}`} {
		var m Manifest
		_ = json.Unmarshal([]byte(raw), &m)
		if err := validateManifest(&m); err == nil {
			t.Fatal("invalid manifest accepted", raw)
		}
	}
}
func TestOverlayFilesAndDrafts(t *testing.T) {
	m, dir, _, _ := fixture(t, "utility")
	out := filepath.Join(t.TempDir(), "notes")
	m.records["fixture"].manifest.Overlay = &Overlay{Entry: "overlay/index.html"}
	m.records["fixture"].manifest.SettingsSchema = append(m.records["fixture"].manifest.SettingsSchema, Field{Key: "notes_dir", Label: "Notes", Type: "path", Mode: "dir", Default: out})
	m.records["fixture"].state.Settings["notes_dir"] = out
	if err := m.SetOverlaySetting("fixture", "draft", "hello"); err != nil {
		t.Fatal(err)
	}
	value, err := m.GetOverlaySetting("fixture", "draft")
	if err != nil || value != "hello" {
		t.Fatal(value, err)
	}
	if err = m.SetOverlaySetting("fixture", "notes_dir", t.TempDir()); err == nil {
		t.Fatal("widget changed approved path")
	}
	first, err := m.SaveOverlayText("fixture", out, "note.md", "first")
	if err != nil {
		t.Fatal(err)
	}
	second, err := m.SaveOverlayText("fixture", out, "note.md", "second")
	if err != nil || second == first {
		t.Fatal("collision overwrote file", err)
	}
	data, _ := os.ReadFile(first)
	if string(data) != "first" {
		t.Fatal("note overwritten")
	}
	for _, name := range []string{"../outside.md", "evil.exe", ".hidden.md", "C:note.md"} {
		if _, err = m.SaveOverlayText("fixture", out, name, "text"); err == nil {
			t.Fatal("unsafe name accepted", name)
		}
	}
	forbidden := filepath.Join(t.TempDir(), "forbidden")
	if _, err = m.SaveOverlayText("fixture", forbidden, "note.md", "text"); err == nil {
		t.Fatal("unapproved directory accepted")
	}
	if _, err = os.Stat(forbidden); !os.IsNotExist(err) {
		t.Fatal("unapproved directory created")
	}
	if err = os.MkdirAll(filepath.Join(dir, "overlay"), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "overlay", "index.html"), []byte(`<!doctype html><head></head><body>widget</body>`), 0600); err != nil {
		t.Fatal(err)
	}
	view, err := m.GetOverlayView("fixture")
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.Get(view.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if !strings.HasPrefix(string(body), "<!doctype html>") || !strings.Contains(string(body), "window.RuneOverlay") || !strings.Contains(string(body), "--accent:#5E6AD2") {
		t.Fatal("missing bridge/theme or invalid doctype")
	}
	response, err = http.Get(strings.TrimSuffix(view.URL, "index.html") + "_rune_fonts/mono.woff2")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatal("font not served")
	}
	if err = m.SetOverlaySetting("fixture", "token", "updated"); err != nil {
		t.Fatal(err)
	}
	if _, err = m.GetModuleView(context.Background(), "fixture"); err == nil {
		t.Fatal("unexpected main UI")
	}
}
func TestOverlayActionPayload(t *testing.T) {
	m, _, _, _ := fixture(t, "utility")
	r := m.records["fixture"]
	r.manifest.Overlay = &Overlay{QuickActions: []string{"run"}}
	r.manifest.Actions[0].Args = []string{"payload"}
	if err := m.RunOverlayAction("fixture", "missing", nil); err == nil {
		t.Fatal("unknown action accepted")
	}
	if err := m.RunOverlayAction("fixture", "run", strings.Repeat("x", 9000)); err == nil {
		t.Fatal("large payload accepted")
	}
	if err := m.RunOverlayAction("fixture", "run", map[string]string{"text": "hello"}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { m.mu.Lock(); defer m.mu.Unlock(); return r.action == nil })
	m.mu.Lock()
	defer m.mu.Unlock()
	found := false
	for _, line := range r.state.Logs {
		if strings.Contains(line.Message, `"text":"hello"`) {
			found = true
		}
	}
	if !found {
		t.Fatal("action did not receive payload")
	}
}
