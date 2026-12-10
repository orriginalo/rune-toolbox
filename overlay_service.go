package main

import (
	"changeme/internal/modules"
	state "changeme/internal/overlay"
	"context"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type OverlaySnapshot struct {
	Hotkey      string               `json:"hotkey"`
	HotkeyError string               `json:"hotkeyError"`
	Visible     bool                 `json:"visible"`
	Pins        map[string]state.Pin `json:"pins"`
}
type OverlayService struct {
	core        *modules.Manager
	app         *application.App
	store       *state.Store
	main        *application.WebviewWindow
	notify      *notifications.NotificationService
	mu          sync.Mutex
	pins        map[string]*application.WebviewWindow
	timers      map[string]*time.Timer
	visible     bool
	hotkeyError string
	registered  string
	closed      bool
	restoring   map[string]bool
}

func newOverlayService(core *modules.Manager) (*OverlayService, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	store, err := state.Open(filepath.Join(dir, "RuneToolbox", "overlay_state.json"))
	if err != nil {
		return nil, err
	}
	return &OverlayService{core: core, store: store, pins: map[string]*application.WebviewWindow{}, timers: map[string]*time.Timer{}, restoring: map[string]bool{}}, nil
}
func (o *OverlayService) createMain() {
	o.main = o.app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Rune Overlay", Name: "overlay", Width: 640, Height: 420, MinWidth: 560, MinHeight: 320, Hidden: true, Frameless: true, AlwaysOnTop: true, BackgroundType: application.BackgroundTypeTranslucent, BackgroundColour: application.NewRGBA(14, 14, 17, 235), Windows: application.WindowsWindow{HiddenOnTaskbar: true, BackdropType: application.Acrylic, WebView2CompositionHosting: true}, URL: "/?surface=overlay"})
	o.main.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) { e.Cancel(); o.Hide() })
	o.main.OnWindowEvent(events.Common.WindowLostFocus, func(*application.WindowEvent) { o.dismissAfterFocusLoss() })
	o.app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		if err := o.SetHotkey(o.store.Snapshot().Hotkey); err != nil {
			o.mu.Lock()
			o.hotkeyError = err.Error()
			o.mu.Unlock()
			o.broadcast()
		}
		for _, alarm := range o.store.Snapshot().Alarms {
			o.arm(alarm)
		}
	})
}
func (o *OverlayService) dismissAfterFocusLoss() {
	time.AfterFunc(120*time.Millisecond, func() {
		o.mu.Lock()
		windows := []*application.WebviewWindow{}
		for _, w := range o.pins {
			windows = append(windows, w)
		}
		closed := o.closed
		o.mu.Unlock()
		if closed || o.main.IsFocused() {
			return
		}
		for _, w := range windows {
			if w.IsFocused() {
				return
			}
		}
		o.Hide()
	})
}
func (o *OverlayService) ServiceStartup(context.Context, application.ServiceOptions) error {
	for id, p := range o.store.Snapshot().Pins {
		if p.Pinned {
			if err := o.pin(id, true); err != nil {
				o.app.Logger.Warn("restore widget", "module", id, "error", err)
			}
		}
	}
	return nil
}
func (o *OverlayService) ServiceShutdown() error {
	o.mu.Lock()
	o.closed = true
	for _, timer := range o.timers {
		timer.Stop()
	}
	o.mu.Unlock()
	return nil
}
func (o *OverlayService) Snapshot() OverlaySnapshot {
	o.mu.Lock()
	visible, err := o.visible, o.hotkeyError
	o.mu.Unlock()
	s := o.store.Snapshot()
	return OverlaySnapshot{Hotkey: s.Hotkey, HotkeyError: err, Visible: visible, Pins: s.Pins}
}
func (o *OverlayService) broadcast() { o.app.Event.Emit("overlay:state", o.Snapshot()) }
func (o *OverlayService) Show() {
	o.mu.Lock()
	if o.closed {
		o.mu.Unlock()
		return
	}
	o.visible = true
	o.mu.Unlock()
	o.applyPins()
	o.main.Center()
	o.main.Show()
	o.main.Restore()
	o.main.Focus()
	o.broadcast()
}
func (o *OverlayService) Hide() {
	o.mu.Lock()
	if o.closed {
		o.mu.Unlock()
		return
	}
	o.visible = false
	o.mu.Unlock()
	o.main.Hide()
	o.applyPins()
	o.broadcast()
}
func (o *OverlayService) Toggle() {
	if o.Snapshot().Visible {
		o.Hide()
	} else {
		o.Show()
	}
}
func (o *OverlayService) SetHotkey(value string) error {
	value = strings.TrimSpace(strings.ReplaceAll(value, "Win+", "Super+"))
	if len(value) > 80 || !strings.Contains(value, "+") {
		return errors.New("используйте сочетание с модификатором, например Ctrl+Shift+R")
	}
	o.mu.Lock()
	previous := o.registered
	o.mu.Unlock()
	if previous == value {
		return nil
	}
	if err := o.app.GlobalShortcut.Register(value, o.Toggle); err != nil {
		return err
	}
	if err := o.store.Update(func(s *state.State) error { s.Hotkey = value; return nil }); err != nil {
		_ = o.app.GlobalShortcut.Unregister(value)
		return err
	}
	if previous != "" {
		_ = o.app.GlobalShortcut.Unregister(previous)
	}
	o.mu.Lock()
	o.registered = value
	o.hotkeyError = ""
	o.mu.Unlock()
	o.broadcast()
	return nil
}
func (o *OverlayService) Pin(moduleID string) error { return o.pin(moduleID, false) }
func (o *OverlayService) pin(id string, restore bool) error {
	manifest, err := o.core.OverlayManifest(id)
	if err != nil {
		return err
	}
	if !manifest.Overlay.Pinnable {
		return errors.New("этот виджет нельзя закрепить")
	}
	o.mu.Lock()
	existing := o.pins[id]
	o.mu.Unlock()
	if existing != nil {
		if err := o.store.Update(func(s *state.State) error { p := s.Pins[id]; p.Pinned = true; s.Pins[id] = p; return nil }); err != nil {
			return err
		}
		existing.Show()
		o.applyPins()
		o.broadcast()
		return nil
	}
	p, exists := o.store.Snapshot().Pins[id]
	if !exists {
		p = state.Pin{ModuleID: id, Pinned: true, Width: manifest.Overlay.Width, Height: manifest.Overlay.Height + 32, Opacity: 1}
	}
	p.Pinned = true
	if err = o.store.Update(func(s *state.State) error { s.Pins[id] = p; return nil }); err != nil {
		return err
	}
	background := application.BackgroundTypeSolid
	if manifest.Overlay.Transparent {
		background = application.BackgroundTypeTransparent
	}
	w := o.app.Window.NewWithOptions(application.WebviewWindowOptions{Title: manifest.Name, Name: "widget-" + id, Width: p.Width, Height: p.Height, MinWidth: 180, MinHeight: 132, Frameless: true, AlwaysOnTop: true, BackgroundType: background, BackgroundColour: application.NewRGBA(14, 14, 17, 0), Windows: application.WindowsWindow{HiddenOnTaskbar: true, WebView2CompositionHosting: true, WindowDidMoveDebounceMS: 200}, URL: "/?surface=pinned&module=" + id})
	o.mu.Lock()
	o.pins[id] = w
	o.restoring[id] = true
	o.mu.Unlock()
	w.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		if exists {
			w.SetPosition(p.X, p.Y)
		} else {
			w.Center()
		}
		visible := false
		bounds := w.Bounds()
		for _, screen := range o.app.Screen.GetAll() {
			area := screen.WorkArea
			if bounds.X < area.X+area.Width && bounds.X+bounds.Width > area.X && bounds.Y < area.Y+area.Height && bounds.Y+bounds.Height > area.Y {
				visible = true
			}
		}
		if !visible {
			w.Center()
		}
		o.mu.Lock()
		o.restoring[id] = false
		o.mu.Unlock()
		o.saveBounds(id)
		o.applyPins()
	})
	w.OnWindowEvent(events.Common.WindowLostFocus, func(*application.WindowEvent) { o.dismissAfterFocusLoss() })
	w.OnWindowEvent(events.Common.WindowDidMove, func(*application.WindowEvent) { o.saveBounds(id) })
	w.OnWindowEvent(events.Common.WindowDidResize, func(*application.WindowEvent) { o.saveBounds(id) })
	w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if o.store.Snapshot().Pins[id].Pinned {
			e.Cancel()
			_ = o.Unpin(id)
		}
	})
	if !restore {
		w.Show()
	}
	o.applyPins()
	o.broadcast()
	return nil
}
func (o *OverlayService) saveBounds(id string) {
	o.mu.Lock()
	w := o.pins[id]
	skip := o.closed || o.restoring[id]
	o.mu.Unlock()
	if w == nil || skip {
		return
	}
	b := w.Bounds()
	if b.Width < 100 || b.Height < 100 {
		return
	}
	_ = o.store.Update(func(s *state.State) error {
		p := s.Pins[id]
		if !p.Pinned {
			return nil
		}
		p.X = b.X
		p.Y = b.Y
		p.Width = b.Width
		p.Height = b.Height
		s.Pins[id] = p
		return nil
	})
}
func (o *OverlayService) Unpin(id string) error {
	o.saveBounds(id)
	if err := o.store.Update(func(s *state.State) error {
		p, ok := s.Pins[id]
		if !ok {
			return errors.New("unknown pinned widget")
		}
		p.Pinned = false
		s.Pins[id] = p
		return nil
	}); err != nil {
		return err
	}
	o.mu.Lock()
	w := o.pins[id]
	delete(o.pins, id)
	o.mu.Unlock()
	if w != nil {
		w.Close()
	}
	o.broadcast()
	return nil
}
func (o *OverlayService) SetPinnedOptions(id string, opacity float64, clickThrough bool) error {
	if math.IsNaN(opacity) || opacity < .3 || opacity > 1 {
		return errors.New("прозрачность должна быть от 30 до 100%")
	}
	if _, err := o.core.OverlayManifest(id); err != nil {
		return err
	}
	if err := o.store.Update(func(s *state.State) error {
		p, ok := s.Pins[id]
		if !ok || !p.Pinned {
			return errors.New("виджет не закреплён")
		}
		p.Opacity = opacity
		p.ClickThrough = clickThrough
		s.Pins[id] = p
		return nil
	}); err != nil {
		return err
	}
	o.applyPins()
	o.broadcast()
	return nil
}
func (o *OverlayService) applyPins() {
	snap := o.Snapshot()
	o.mu.Lock()
	windows := map[string]*application.WebviewWindow{}
	for id, w := range o.pins {
		windows[id] = w
	}
	o.mu.Unlock()
	for id, w := range windows {
		p := snap.Pins[id]
		if p.Pinned {
			if err := overlayAppearance(w, p.Opacity, p.ClickThrough && !snap.Visible); err != nil {
				o.app.Logger.Warn("widget appearance", "error", err)
			}
		}
	}
}
func (o *OverlayService) GetView(id string) (modules.ViewInfo, error) {
	return o.core.GetOverlayView(id)
}
func (o *OverlayService) Call(id, method string, args map[string]any) (any, error) {
	if _, err := o.core.OverlayManifest(id); err != nil {
		return nil, err
	}
	str := func(key string) string { s, _ := args[key].(string); return s }
	switch method {
	case "getSetting":
		return o.core.GetOverlaySetting(id, str("key"))
	case "setSetting":
		return nil, o.core.SetOverlaySetting(id, str("key"), args["value"])
	case "runAction":
		return nil, o.core.RunOverlayAction(id, str("actionId"), args["payload"])
	case "saveTextFile":
		return o.core.SaveOverlayText(id, str("dirPath"), str("filename"), str("content"))
	case "notify":
		return o.deliver(id, str("key"), str("title"), str("message"), str("_surface"))
	case "scheduleNotification":
		if len(str("title")) > 256 || len(str("message")) > 4096 {
			return nil, errors.New("notification too long")
		}
		deadline, _ := args["deadline"].(float64)
		if math.IsNaN(deadline) || math.IsInf(deadline, 0) || deadline < float64(time.Now().UnixMilli())-60000 || deadline > float64(time.Now().Add(7*24*time.Hour).UnixMilli()) {
			return nil, errors.New("invalid notification deadline")
		}
		alarm := state.Alarm{Surface: str("_surface"), ModuleID: id, Key: str("key"), Deadline: int64(deadline), Title: str("title"), Message: str("message")}
		if alarm.Key == "" || len(alarm.Key) > 100 {
			return nil, errors.New("invalid alarm key")
		}
		key := id + ":" + alarm.Key
		if err := o.store.Update(func(s *state.State) error { s.Alarms[key] = alarm; return nil }); err != nil {
			return nil, err
		}
		o.arm(alarm)
		return nil, nil
	case "cancelNotification":
		key := id + ":" + str("key")
		o.mu.Lock()
		if timer := o.timers[key]; timer != nil {
			timer.Stop()
			delete(o.timers, key)
		}
		o.mu.Unlock()
		return nil, o.store.Update(func(s *state.State) error { delete(s.Alarms, key); return nil })
	}
	return nil, errors.New("unknown overlay method")
}
func (o *OverlayService) arm(alarm state.Alarm) {
	key := alarm.ModuleID + ":" + alarm.Key
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.closed {
		return
	}
	if timer := o.timers[key]; timer != nil {
		timer.Stop()
	}
	o.timers[key] = time.AfterFunc(max(0, time.Until(time.UnixMilli(alarm.Deadline))), func() { _, _ = o.deliver(alarm.ModuleID, alarm.Key, alarm.Title, alarm.Message, alarm.Surface) })
}
func (o *OverlayService) deliver(id, key, title, body, surface string) (bool, error) {
	if len(title) > 256 || len(body) > 4096 {
		return false, errors.New("notification too long")
	}
	o.mu.Lock()
	closed := o.closed
	o.mu.Unlock()
	if closed {
		return false, nil
	}
	if _, err := o.core.OverlayManifest(id); err != nil {
		return false, err
	}
	delivered := true
	full := id + ":" + key
	if err := o.store.Update(func(s *state.State) error {
		if key != "" {
			if _, ok := s.Delivered[full]; ok {
				delivered = false
				return nil
			}
			s.Delivered[full] = time.Now().UnixMilli()
			delete(s.Alarms, full)
			if len(s.Delivered) > 128 {
				keys := []string{}
				for k := range s.Delivered {
					keys = append(keys, k)
				}
				sort.Slice(keys, func(i, j int) bool { return s.Delivered[keys[i]] < s.Delivered[keys[j]] })
				delete(s.Delivered, keys[0])
			}
		}
		return nil
	}); err != nil {
		return false, err
	}
	if !delivered {
		return false, nil
	}
	if key != "" {
		o.mu.Lock()
		if timer := o.timers[full]; timer != nil {
			timer.Stop()
			delete(o.timers, full)
		}
		o.mu.Unlock()
	}
	_ = o.core.NotifyOverlay(id, title, body)
	if o.notify != nil {
		if err := o.notify.SendNotification(notifications.NotificationOptions{ID: fmt.Sprintf("rune-%d", time.Now().UnixNano()), Title: title, Body: body}); err != nil {
			o.app.Logger.Warn("native notification", "error", err)
		}
	}
	if o.app != nil {
		o.app.Event.Emit("overlay:message", map[string]any{"moduleId": id, "type": "notification", "soundMode": surface, "key": key, "title": title, "message": body})
	}
	return true, nil
}
