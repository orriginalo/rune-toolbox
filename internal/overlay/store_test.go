package overlay

import (
	"errors"
	"path/filepath"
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
		v.Pins["timer"] = Pin{ModuleID: "timer", Pinned: true, X: -200, Y: 50, Width: 260, Height: 182, Opacity: .65, ClickThrough: true}
		v.Alarms["timer:a"] = Alarm{ModuleID: "timer", Key: "a", Deadline: 123}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	copy := s.Snapshot()
	delete(copy.Pins, "timer")
	if len(s.Snapshot().Pins) != 1 {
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
	if state.Hotkey != "Ctrl+Shift+Space" || state.Pins["timer"].X != -200 || !state.Pins["timer"].ClickThrough || state.Alarms["timer:a"].Deadline != 123 {
		t.Fatal("state not restored", state)
	}
}
