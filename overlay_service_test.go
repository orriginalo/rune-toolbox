package main

import (
	"changeme/internal/modules"
	state "changeme/internal/overlay"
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
