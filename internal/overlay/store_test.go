package overlay

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStateRoundTripAndIsolation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "overlay_state.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Snapshot().Hotkey != "Ctrl+Shift+R" {
		t.Fatal("default hotkey missing")
	}
	err = s.Update(func(v *State) error {
		v.Hotkey = "Ctrl+Shift+Space"
		v.Widgets["timer"] = Widget{ModuleID: "timer", Pinned: true, Visible: true, X: -200, Y: 50, Width: 260, Height: 182, Opacity: .65}
		v.Alarms["timer:a"] = Alarm{ModuleID: "timer", Key: "a", Deadline: 123}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	copy := s.Snapshot()
	delete(copy.Widgets, "timer")
	if len(s.Snapshot().Widgets) != 1 {
		t.Fatal("snapshot mutates stored state")
	}
	if err = s.Update(func(v *State) error { v.Hotkey = "bad"; return errors.New("reject") }); err == nil {
		t.Fatal("expected rejection")
	}
	again, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	state := again.Snapshot()
	if state.Hotkey != "Ctrl+Shift+Space" || state.Widgets["timer"].X != -200 || !state.Widgets["timer"].Visible || state.Alarms["timer:a"].Deadline != 123 {
		t.Fatal("state not restored", state)
	}
}

func TestLegacyPinsMigrateToCanvas(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte(`{"hotkey":"Ctrl+Shift+R","pins":{"notes":{"pinned":true,"x":200,"y":160,"width":360,"height":292,"opacity":0.6,"clickThrough":false}},"alarms":{"timer:a":{"moduleId":"timer","key":"a","deadline":123}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	w := s.Snapshot().Widgets["notes"]
	if !w.Visible || !w.Pinned || w.Width != 360 || w.Height != 260 || w.X != 200 || w.Opacity != .6 {
		t.Fatal("migration lost widget", w)
	}
	if s.Snapshot().Alarms["timer:a"].Deadline != 123 {
		t.Fatal("alarm lost")
	}
	if err = s.Update(func(v *State) error { return nil }); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), `"pins"`) || strings.Contains(string(data), "clickThrough") {
		t.Fatal("legacy native-window settings persisted")
	}
	again, err := Open(path)
	if err != nil || again.Snapshot().Widgets["notes"] != w {
		t.Fatal("canvas migration did not persist", err)
	}
}

func TestCanvasVisibilityAndBounds(t *testing.T) {
	widgets := DefaultLayout([]Definition{{ID: "timer", Width: 260, Height: 150}, {ID: "notes", Width: 360, Height: 260}}, 1280, 720)
	if WindowVisible(false, widgets) || !WindowVisible(true, widgets) {
		t.Fatal("un-pinned widgets keep HUD visible")
	}
	w := widgets["timer"]
	w.Pinned = true
	widgets["timer"] = w
	if !WindowVisible(false, widgets) {
		t.Fatal("pin hidden from HUD")
	}
	w.Visible = false
	widgets["timer"] = w
	if WindowVisible(false, widgets) {
		t.Fatal("disabled pin visible")
	}
	w = ClampWidget(Widget{X: -100, Y: 4000, Width: 1600, Height: 1200}, 800, 600)
	if w.X < 0 || w.Y < 80 || w.X+w.Width > 800 || w.Y+w.Height > 600 {
		t.Fatal("out-of-screen layout", w)
	}
}
