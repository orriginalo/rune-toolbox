package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestUpdatePreferencesAndFrameAcknowledgements(t *testing.T) {
	root := t.TempDir()
	s := newUpdateService(root)
	if s.state.Current != appVersion() || !s.state.Preferences.AutoCheck || !s.state.Preferences.AutoDownload {
		t.Fatal("incorrect defaults")
	}
	if err := s.SavePreferences(false, true); err != nil {
		t.Fatal(err)
	}
	loaded := newUpdateService(root)
	if loaded.Snapshot().Preferences.AutoCheck {
		t.Fatal("preference not persisted")
	}
	data, err := os.ReadFile(filepath.Join(root, "updates.json"))
	if err != nil {
		t.Fatal(err)
	}
	var prefs UpdatePreferences
	if json.Unmarshal(data, &prefs) != nil || prefs.AutoCheck {
		t.Fatal("bad settings JSON")
	}
	s.RegisterFrame("widget", true)
	s.mu.Lock()
	s.prepareID = "current"
	s.pending = map[string]bool{"widget": true}
	s.mu.Unlock()
	s.AckFrame("stale", "widget", "")
	if len(s.pending) != 1 {
		t.Fatal("stale ACK accepted")
	}
	s.AckFrame("current", "widget", "disk full")
	if s.prepareError != "disk full" || len(s.pending) != 0 {
		t.Fatal("flush error lost")
	}
	s.RegisterFrame("widget", false)
	if len(s.frames) != 0 {
		t.Fatal("unmounted frame retained")
	}
	s.closed = true
	if s.SavePreferences(true, true) == nil {
		t.Fatal("save after shutdown accepted")
	}
}
func TestUpdateFrameRemovalWakesPreflight(t *testing.T) {
	// Metadata must be a strict release version, shared by GUI and updater.
	if len(appVersion()) == 0 {
		t.Fatal("missing current version")
	}
	s := newUpdateService(t.TempDir())
	s.RegisterFrame("early", true)
	s.RegisterFrame("early", false)
	select {
	case <-s.prepareWake:
	case <-time.After(time.Second):
		t.Fatal("frame removal did not wake preflight")
	}
}
