package main

import (
	"changeme/internal/modules"
	"changeme/internal/notice"
	state "changeme/internal/overlay"
	"github.com/wailsapp/wails/v3/pkg/application"
	"path/filepath"
	"testing"
)

func TestNotificationRoutingAndScope(t *testing.T) {
	n, err := newNotificationCenter(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = n.center.SaveSettings(notice.Settings{Volume: 0}); err != nil {
		t.Fatal(err)
	}
	p := 12.0
	e := modules.Event{ModuleID: "backup", ModuleName: "Rune Backup", ModuleIcon: "archive", Revision: 1, Kind: "progress", Notification: &modules.Notification{ID: "job", Progress: &p}}
	n.handle(e)
	p = 64
	n.handle(e)
	if len(n.Snapshot().Items) != 1 {
		t.Fatal("progress spam")
	}
	p = 100
	n.handle(e)
	s := n.Snapshot()
	if s.Items[0].Level != "success" || s.Items[0].Progress != nil {
		t.Fatal(s)
	}
	e.Kind = "notify"
	e.Notification = &modules.Notification{ID: "job", Level: "success", Title: "Done"}
	n.handle(e)
	if len(n.Snapshot().Items) != 1 {
		t.Fatal("completion duplicated")
	}
	e.ModuleID = "other"
	n.handle(e)
	if len(n.Snapshot().Items) != 2 {
		t.Fatal("module id collision")
	}
	e.ModuleID = "backup"
	e.Notification = &modules.Notification{Level: "error", Title: "Failed"}
	n.handle(e)
	count := len(n.Snapshot().Items)
	e.Kind = "state"
	e.State = &modules.State{Status: modules.Status{State: "err", Text: "Process failed"}}
	n.handle(e)
	if len(n.Snapshot().Items) != count {
		t.Fatal("IPC/process error duplicated")
	}
}

func TestNotificationStackClearsTaskbar(t *testing.T) {
	for _, c := range []struct {
		bounds, work application.Rect
		want         int
	}{
		{application.Rect{Height: 1080}, application.Rect{Height: 1032}, 64},
		{application.Rect{Y: -1080, Height: 1080}, application.Rect{Y: -1080, Height: 1008}, 88},
		{application.Rect{Height: 1440}, application.Rect{Height: 1440}, 64},
		{application.Rect{Height: 1080}, application.Rect{}, 64},
	} {
		if got := notificationBottomInset(&application.Screen{Bounds: c.bounds, WorkArea: c.work}); got != c.want {
			t.Fatal(got, c.want)
		}
	}
}
func TestNotificationsKeepOnlyPassiveSurfaceAlive(t *testing.T) {
	n, _ := newNotificationCenter(t.TempDir())
	n.center.SaveSettings(notice.Settings{Volume: 0})
	store, err := state.Open(filepath.Join(t.TempDir(), "overlay.json"))
	if err != nil {
		t.Fatal(err)
	}
	o := &OverlayService{notices: n, store: store}
	if o.Snapshot().Visible {
		t.Fatal("empty notification surface")
	}
	n.publish(notice.Item{ID: "one", Title: "Test"})
	if s := o.Snapshot(); !s.Visible || s.Interactive {
		t.Fatal("toast cannot wake HUD")
	}
	if err := n.SaveSettings(notice.Settings{Volume: 0, DND: true}); err != nil {
		t.Fatal(err)
	}
	if o.Snapshot().Visible {
		t.Fatal("DND did not hide toasts")
	}
}
