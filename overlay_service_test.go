package main

import (
	"changeme/internal/modules"
	state "changeme/internal/overlay"
	"math"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func overlayFixture(t *testing.T) (*OverlayService, <-chan modules.Event) {
	t.Helper()
	root := t.TempDir()
	if err := installBundledModules(root); err != nil {
		t.Fatal(err)
	}
	events := make(chan modules.Event, 32)
	core, err := modules.New(root, func(e modules.Event) {
		if e.Kind == "notify" {
			events <- e
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := core.ScanModules()
	if err != nil || len(result.Issues) > 0 || len(result.Modules) != 2 {
		t.Fatal(err, result.Issues)
	}
	store, err := state.Open(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	o := &OverlayService{core: core, store: store, timers: map[string]*time.Timer{}}
	t.Cleanup(func() { _ = o.ServiceShutdown(); _ = core.Shutdown() })
	return o, events
}

func TestFXOnlyKeepsPassiveSurfaceUntilCompletion(t *testing.T) {
	o, _ := overlayFixture(t)
	dir := filepath.Join(o.core.InstallationRoot(), "fx-only", "overlay")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fx.html"), []byte("<!doctype html><body></body>"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(dir), "manifest.json"), []byte(`{"id":"fx-only","name":"Effects","type":"widget","overlay":{"fx":"overlay/fx.html"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if result, err := o.core.ScanModules(); err != nil || len(result.Issues) > 0 {
		t.Fatal(err, result.Issues)
	}
	if err := o.RefreshWidgets(); err != nil {
		t.Fatal(err)
	}
	if _, exists := o.Snapshot().Widgets["fx-only"]; exists {
		t.Fatal("FX-only created a widget layout")
	}
	if err := o.EmitFx("rune-timer", nil); err == nil {
		t.Fatal("undeclared FX accepted")
	}
	if err := o.EmitFx("fx-only", map[string]any{"effect": "welcome"}); err != nil {
		t.Fatal(err)
	}
	s := o.Snapshot()
	if !s.Visible || s.Interactive || len(s.FX) != 1 {
		t.Fatal("FX did not open passive surface", s)
	}
	f := s.FX[0]
	o.AckFx(f.ModuleID, f.Token, f.LastEvent)
	if !o.Snapshot().Visible {
		t.Fatal("ack hid running animation")
	}
	o.FinishFx(f.ModuleID, f.Token, f.LastEvent)
	if o.Snapshot().Visible {
		t.Fatal("completed FX retained passive window")
	}
}

func TestHUDTransitionsAndLayoutPersistence(t *testing.T) {
	o, _ := overlayFixture(t)
	o.width = 1280
	o.height = 720
	if err := o.RefreshWidgets(); err != nil {
		t.Fatal(err)
	}
	if o.Snapshot().Visible {
		t.Fatal("new HUD should be hidden")
	}
	o.Show()
	if !o.Snapshot().Interactive || !o.Snapshot().Visible {
		t.Fatal("editor did not open")
	}
	if err := o.SetWidgetPinned("rune-timer", true); err != nil {
		t.Fatal(err)
	}
	if err := o.SaveWidgetLayout("rune-timer", 400, 300, 300, 180); err != nil {
		t.Fatal(err)
	}
	if err := o.SetWidgetOpacity("rune-timer", .55); err != nil {
		t.Fatal(err)
	}
	o.Hide()
	s := o.Snapshot()
	if s.Interactive || !s.Visible {
		t.Fatal("HUD pin did not remain visible")
	}
	if err := o.SetWidgetVisible("rune-timer", false); err != nil {
		t.Fatal(err)
	}
	if o.Snapshot().Visible {
		t.Fatal("disabled pin kept native canvas open")
	}
	if err := o.SetWidgetVisible("rune-timer", true); err != nil {
		t.Fatal(err)
	}
	if !o.Snapshot().Visible {
		t.Fatal("enabled pin not restored")
	}
	if err := o.RefreshWidgets(); err != nil {
		t.Fatal(err)
	}
	w := o.Snapshot().Widgets["rune-timer"]
	if w.X != 400 || w.Y != 300 || w.Width != 300 || w.Height != 180 || w.Opacity != .55 {
		t.Fatal("layout lost", w)
	}
	if err := o.SetWidgetOpacity("rune-timer", math.NaN()); err == nil {
		t.Fatal("invalid opacity accepted")
	}
	if err := o.SaveWidgetLayout("rune-timer", 0, 0, -1, 100); err == nil {
		t.Fatal("invalid size accepted")
	}
	if err := o.SetWidgetVisible("unknown", true); err == nil {
		t.Fatal("unknown widget accepted")
	}
	if err := o.ResetLayout(); err != nil {
		t.Fatal(err)
	}
	w = o.Snapshot().Widgets["rune-timer"]
	if w.Width != 260 || w.Height != 150 || !w.Pinned || w.Opacity != .55 {
		t.Fatal("reset changed visibility/options", w)
	}
	if err := o.HideAll(); err != nil {
		t.Fatal(err)
	}
	for _, w := range o.Snapshot().Widgets {
		if w.Visible || w.Pinned {
			t.Fatal("hide all left widget enabled")
		}
	}
	if o.Snapshot().Visible {
		t.Fatal("empty HUD stayed visible")
	}
	o.Toggle()
	if !o.Snapshot().Interactive {
		t.Fatal("cannot reopen empty editor")
	}
}
func TestOverlayNotificationsDeduplicate(t *testing.T) {
	o, events := overlayFixture(t)
	var workers sync.WaitGroup
	for i := 0; i < 8; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			if _, err := o.Call("rune-timer", "notify", map[string]any{"key": "one-run", "title": "Timer", "message": "Done"}); err != nil {
				t.Error(err)
			}
		}()
	}
	workers.Wait()
	if len(events) != 1 {
		t.Fatal("duplicate completion notification", len(events))
	}
	if _, err := o.Call("unknown", "notify", map[string]any{}); err == nil {
		t.Fatal("unknown module used bridge")
	}
}
func TestOverlayAlarmAndCancellation(t *testing.T) {
	o, events := overlayFixture(t)
	if _, err := o.Call("rune-timer", "scheduleNotification", map[string]any{"key": "due", "deadline": float64(time.Now().Add(60 * time.Millisecond).UnixMilli()), "title": "Timer", "message": "Done"}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-events:
	case <-time.After(2 * time.Second):
		t.Fatal("alarm never fired")
	}
	if len(o.store.Snapshot().Alarms) != 0 {
		t.Fatal("delivered alarm not removed")
	}
	if _, err := o.Call("rune-timer", "scheduleNotification", map[string]any{"key": "cancelled", "deadline": float64(time.Now().Add(150 * time.Millisecond).UnixMilli()), "title": "Timer"}); err != nil {
		t.Fatal(err)
	}
	if _, err := o.Call("rune-timer", "cancelNotification", map[string]any{"key": "cancelled"}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-events:
		t.Fatal("cancelled alarm fired")
	case <-time.After(200 * time.Millisecond):
	}
	if _, err := o.Call("rune-timer", "scheduleNotification", map[string]any{"key": "bad", "deadline": float64(time.Now().Add(9 * 24 * time.Hour).UnixMilli())}); err == nil {
		t.Fatal("invalid deadline accepted")
	}
}
func TestBundledModuleInstallPreservesUserFiles(t *testing.T) {
	root := t.TempDir()
	if err := installBundledModules(root); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "rune-notes", "overlay", "index.html")
	if err := os.WriteFile(path, []byte("user version"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := installBundledModules(root); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "user version" {
		t.Fatal("bundled update overwrote user module")
	}
}
