package main

import (
	"changeme/internal/modules"
	state "changeme/internal/overlay"
	"changeme/internal/storage"
	"context"
	"errors"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"
)

type OverlaySnapshot struct {
	FX               []state.FXSession       `json:"fx"`
	ToastBottomInset int                     `json:"toastBottomInset"`
	Hotkey           string                  `json:"hotkey"`
	HotkeyError      string                  `json:"hotkeyError"`
	Interactive      bool                    `json:"interactive"`
	Visible          bool                    `json:"visible"`
	Widgets          map[string]state.Widget `json:"widgets"`
}

type OverlayService struct {
	fx               state.FXQueue
	fxWake           chan struct{}
	fxStop           chan struct{}
	core             *modules.Manager
	app              *application.App
	store            *state.Store
	main             *application.WebviewWindow
	notices          *NotificationCenter
	mu               sync.Mutex
	windowMu         sync.Mutex
	timers           map[string]*time.Timer
	interactive      bool
	hotkeyError      string
	registered       string
	closed           bool
	ready            bool
	width, height    int
	toastBottomInset int
	returnFocus      uintptr
}

func newOverlayService(core *modules.Manager) (*OverlayService, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	layout, err := storage.Open()
	if err != nil {
		return nil, err
	}
	target := filepath.Join(layout.Module("rune-toolbox"), "overlay_state.json")
	if err = storage.CopyMissing(filepath.Join(dir, "RuneToolbox", "overlay_state.json"), target); err != nil {
		return nil, err
	}
	store, err := state.Open(target)
	if err != nil {
		return nil, err
	}
	return &OverlayService{core: core, store: store, timers: map[string]*time.Timer{}, width: 1280, height: 720, fxWake: make(chan struct{}, 1), fxStop: make(chan struct{})}, nil
}

func (o *OverlayService) createMain() {
	o.main = o.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Rune Overlay", Name: "overlay", Width: 1280, Height: 720, Hidden: true,
		Frameless: true, DisableResize: true, AlwaysOnTop: true,
		BackgroundType: application.BackgroundTypeTransparent, BackgroundColour: application.NewRGBA(0, 0, 0, 0),
		Windows: application.WindowsWindow{HiddenOnTaskbar: true, WebView2CompositionHosting: true, DisableFramelessWindowDecorations: true, Theme: application.Dark}, URL: "/?surface=overlay",
	})
	o.main.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) { e.Cancel(); o.Hide() })
	o.main.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		o.mu.Lock()
		o.ready = true
		o.mu.Unlock()
		o.fitMonitor()
		if err := o.RefreshWidgets(); err != nil {
			o.app.Logger.Warn("HUD layout", "error", err)
		}
		o.applyWindow()
	})
	o.app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		// A hidden WebView may defer its runtime-ready event until first Show.
		// Native windows already exist here: do not gate opening on JS readiness.
		o.mu.Lock()
		o.ready = true
		o.mu.Unlock()
		o.fitMonitor()
		if err := o.SetHotkey(o.store.Snapshot().Hotkey); err != nil {
			o.mu.Lock()
			o.hotkeyError = err.Error()
			o.mu.Unlock()
			o.broadcast()
		}
		for _, alarm := range o.store.Snapshot().Alarms {
			o.arm(alarm)
		}
		o.applyWindow()
	})
}

func (o *OverlayService) ServiceStartup(context.Context, application.ServiceOptions) error {
	go o.runFX()
	if o.app != nil {
		if screen := overlayMonitor(o.app); screen != nil {
			o.mu.Lock()
			o.width = screen.Bounds.Width
			o.height = screen.Bounds.Height
			o.mu.Unlock()
		}
	}
	return o.RefreshWidgets()
}
func (o *OverlayService) ServiceShutdown() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.closed {
		return nil
	}
	o.closed = true
	if o.fxStop != nil {
		close(o.fxStop)
	}
	for _, timer := range o.timers {
		timer.Stop()
	}
	return nil
}
func (o *OverlayService) Snapshot() OverlaySnapshot {
	o.mu.Lock()
	interactive, err, bottom := o.interactive, o.hotkeyError, o.toastBottomInset
	o.mu.Unlock()
	saved := o.store.Snapshot()
	fx := o.fx.Snapshot()
	visible := state.WindowVisible(interactive, saved.Widgets)
	if o.notices != nil && o.notices.hasSurface() {
		visible = true
	}
	return OverlaySnapshot{Hotkey: saved.Hotkey, HotkeyError: err, Interactive: interactive, Visible: visible || len(fx) > 0, Widgets: saved.Widgets, ToastBottomInset: max(64, bottom), FX: fx}
}
func (o *OverlayService) broadcast() {
	if o.app != nil {
		o.app.Event.Emit("overlay:state", o.Snapshot())
	}
}
func (o *OverlayService) fitMonitor() {
	if o.app == nil || o.main == nil {
		return
	}
	screen := overlayMonitor(o.app)
	if screen == nil {
		return
	}
	// SetBounds also refreshes the native layered surface. Leave an unchanged
	// monitor alone so toggling the HUD doesn't recreate its fullscreen backing.
	if o.main.Bounds() != screen.Bounds {
		o.main.SetBounds(screen.Bounds)
	}
	o.mu.Lock()
	o.width = screen.Bounds.Width
	o.height = screen.Bounds.Height
	o.toastBottomInset = notificationBottomInset(screen)
	o.mu.Unlock()
}
func (o *OverlayService) viewport() (int, int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return max(240, o.width), max(240, o.height)
}
func (o *OverlayService) applyWindow() {
	// Timer expiry, module events and the hotkey may arrive concurrently. Read
	// interactive state only after serialising native visibility/style changes.
	o.windowMu.Lock()
	defer o.windowMu.Unlock()
	o.mu.Lock()
	ready, closed, target := o.ready, o.closed, o.returnFocus
	o.mu.Unlock()
	if !ready || closed || o.main == nil {
		return
	}
	snapshot := o.Snapshot()
	if err := overlayAppearance(o.main, !snapshot.Interactive); err != nil {
		o.app.Logger.Warn("HUD click-through", "error", err)
	}
	visible := o.main.IsVisible()
	if snapshot.Visible && !visible {
		if snapshot.Interactive {
			o.main.Show()
		} else {
			overlayShowPassive(o.main)
		}
	} else if !snapshot.Visible && visible {
		o.main.Hide()
	}
	if !snapshot.Interactive {
		overlayRestoreFocus(o.main, target)
	}
}
func (o *OverlayService) Show() {
	o.mu.Lock()
	if o.closed {
		o.mu.Unlock()
		return
	}
	wasInteractive := o.interactive
	o.mu.Unlock()
	if !wasInteractive && o.app != nil {
		target := overlayCaptureFocus()
		o.mu.Lock()
		o.returnFocus = target
		o.mu.Unlock()
		o.fitMonitor()
	}
	if err := o.RefreshWidgets(); err != nil {
		if o.app != nil {
			o.app.Logger.Warn("HUD layout", "error", err)
		}
		return
	}
	o.mu.Lock()
	o.interactive = true
	o.mu.Unlock()
	o.broadcast()
	o.applyWindow()
	if o.main != nil {
		o.main.Focus()
	}
}

// Hide exits editing; pinned visible widgets remain on the same click-through window.
func (o *OverlayService) Hide() {
	o.mu.Lock()
	if o.closed {
		o.mu.Unlock()
		return
	}
	o.interactive = false
	o.mu.Unlock()
	o.broadcast()
	o.applyWindow()
}
func (o *OverlayService) Toggle() {
	if o.Snapshot().Interactive {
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

// RefreshWidgets reconciles the catalog and clamps layouts when the active monitor changes.
func (o *OverlayService) RefreshWidgets() error {
	definitions := []state.Definition{}
	for _, m := range o.core.OverlayManifests() {
		if !m.Overlay.HasWidget() {
			continue
		}
		definitions = append(definitions, state.Definition{ID: m.ID, Width: m.Overlay.Width, Height: m.Overlay.Height})
	}
	width, height := o.viewport()
	defaults := state.DefaultLayout(definitions, width, height)
	before := o.store.Snapshot().Widgets
	next := map[string]state.Widget{}
	for _, d := range definitions {
		w, exists := before[d.ID]
		if !exists {
			w = defaults[d.ID]
		}
		next[d.ID] = state.ClampWidget(w, width, height)
	}
	if reflect.DeepEqual(before, next) {
		return nil
	}
	if err := o.store.Update(func(s *state.State) error {
		// Reconcile against the latest data under the store lock: opacity/pin/drag
		// edits may have landed while the catalog was being read.
		next = map[string]state.Widget{}
		for _, d := range definitions {
			w, exists := s.Widgets[d.ID]
			if !exists {
				w = defaults[d.ID]
			}
			next[d.ID] = state.ClampWidget(w, width, height)
		}
		s.Widgets = next
		return nil
	}); err != nil {
		return err
	}
	o.broadcast()
	o.applyWindow()
	return nil
}
func (o *OverlayService) updateWidget(id string, change func(*state.Widget) error) error {
	if _, err := o.core.OverlayManifest(id); err != nil {
		return err
	}
	if err := o.store.Update(func(s *state.State) error {
		w, ok := s.Widgets[id]
		if !ok {
			return errors.New("виджет отсутствует в макете")
		}
		if err := change(&w); err != nil {
			return err
		}
		s.Widgets[id] = w
		return nil
	}); err != nil {
		return err
	}
	o.broadcast()
	o.applyWindow()
	return nil
}
func (o *OverlayService) SetWidgetVisible(id string, visible bool) error {
	return o.updateWidget(id, func(w *state.Widget) error { w.Visible = visible; return nil })
}
func (o *OverlayService) SetWidgetPinned(id string, pinned bool) error {
	manifest, err := o.core.OverlayManifest(id)
	if err != nil {
		return err
	}
	if pinned && !manifest.Overlay.Pinnable {
		return errors.New("этот виджет нельзя закрепить")
	}
	return o.updateWidget(id, func(w *state.Widget) error {
		w.Pinned = pinned
		if pinned {
			w.Visible = true
		}
		return nil
	})
}
func (o *OverlayService) SetWidgetOpacity(id string, opacity float64) error {
	if math.IsNaN(opacity) || math.IsInf(opacity, 0) || opacity < .3 || opacity > 1 {
		return errors.New("прозрачность должна быть от 30 до 100%")
	}
	return o.updateWidget(id, func(w *state.Widget) error { w.Opacity = opacity; return nil })
}
func (o *OverlayService) SaveWidgetLayout(id string, x, y, width, height int) error {
	if width < 180 || height < 100 {
		return errors.New("недопустимый размер виджета")
	}
	vw, vh := o.viewport()
	return o.updateWidget(id, func(w *state.Widget) error {
		w.X = x
		w.Y = y
		w.Width = width
		w.Height = height
		*w = state.ClampWidget(*w, vw, vh)
		return nil
	})
}
func (o *OverlayService) HideAll() error {
	if err := o.store.Update(func(s *state.State) error {
		for id, w := range s.Widgets {
			w.Visible = false
			w.Pinned = false
			s.Widgets[id] = w
		}
		return nil
	}); err != nil {
		return err
	}
	o.broadcast()
	o.applyWindow()
	return nil
}
func (o *OverlayService) ResetLayout() error {
	definitions := []state.Definition{}
	for _, m := range o.core.OverlayManifests() {
		definitions = append(definitions, state.Definition{ID: m.ID, Width: m.Overlay.Width, Height: m.Overlay.Height})
	}
	width, height := o.viewport()
	defaults := state.DefaultLayout(definitions, width, height)
	if err := o.store.Update(func(s *state.State) error {
		for id, d := range defaults {
			old, exists := s.Widgets[id]
			if exists {
				d.Visible = old.Visible
				d.Pinned = old.Pinned
				d.Opacity = old.Opacity
			}
			s.Widgets[id] = d
		}
		return nil
	}); err != nil {
		return err
	}
	o.broadcast()
	o.applyWindow()
	return nil
}
