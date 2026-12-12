package main

import (
	"changeme/internal/modules"
	"changeme/internal/notice"
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type NotificationCenter struct {
	center       *notice.Center
	app          *application.App
	overlay      *OverlayService
	wake         chan struct{}
	done         chan struct{}
	stop         sync.Once
	mu           sync.Mutex
	audioMu      sync.Mutex
	linger       atomic.Int64
	active       map[string]string
	statuses     map[string]string
	closed       atomic.Bool
	recentErrors map[string]time.Time
}

func notificationBottomInset(screen *application.Screen) int {
	if screen == nil || screen.WorkArea.Height <= 0 {
		return 64
	}
	return max(64, screen.Bounds.Y+screen.Bounds.Height-screen.WorkArea.Y-screen.WorkArea.Height+16)
}

func newNotificationCenter(dir string) (*NotificationCenter, error) {
	c, err := notice.Open(filepath.Join(dir, "notifications.json"))
	if err != nil {
		return nil, err
	}
	return &NotificationCenter{center: c, wake: make(chan struct{}, 1), done: make(chan struct{}), active: map[string]string{}, statuses: map[string]string{}, recentErrors: map[string]time.Time{}}, nil
}
func (n *NotificationCenter) changed() {
	select {
	case n.wake <- struct{}{}:
	default:
	}
}
func (n *NotificationCenter) ServiceStartup(context.Context, application.ServiceOptions) error {
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-n.done:
				return
			case <-ticker.C:
				if n.center.Expire() {
					n.linger.Store(time.Now().Add(300 * time.Millisecond).UnixMilli())
					n.changed()
				}
				if until := n.linger.Load(); until > 0 && time.Now().UnixMilli() >= until && n.linger.CompareAndSwap(until, 0) {
					n.changed()
				}
			case <-n.wake:
				if n.app != nil {
					n.app.Event.Emit("notifications:state", n.Snapshot())
				}
				if n.overlay != nil {
					if n.overlay.main != nil && !n.overlay.main.IsVisible() {
						n.overlay.fitMonitor()
					}
					n.overlay.broadcast()
					n.overlay.applyWindow()
				}
			}
		}
	}()
	return nil
}
func (n *NotificationCenter) ServiceShutdown() error {
	n.stop.Do(func() { n.closed.Store(true); close(n.done); n.audioMu.Lock(); stopNoticeSound(); n.audioMu.Unlock() })
	return nil
}
func (n *NotificationCenter) Snapshot() notice.Snapshot { return n.center.Snapshot() }
func (n *NotificationCenter) SaveSettings(s notice.Settings) error {
	n.audioMu.Lock()
	defer n.audioMu.Unlock()
	if err := n.center.SaveSettings(s); err != nil {
		return err
	}
	if s.Muted || s.DND || s.Volume == 0 {
		stopNoticeSound()
	}
	if s.DND {
		n.linger.Store(0)
	}
	n.changed()
	return nil
}
func (n *NotificationCenter) Dismiss(id string) {
	n.center.Dismiss(id)
	n.linger.Store(time.Now().Add(300 * time.Millisecond).UnixMilli())
	n.changed()
}
func (n *NotificationCenter) Preview(level string) {
	sound := ""
	if level == "timer" {
		sound = "timer"
		level = "info"
	}
	n.publish(notice.Item{ID: fmt.Sprintf("system:preview:%d", time.Now().UnixNano()), ModuleName: "Система", Icon: "bell", Level: level, Sound: sound, Title: "Уведомления Rune", Body: "Так выглядит и звучит новое уведомление"})
}
func (n *NotificationCenter) publish(item notice.Item) {
	n.audioMu.Lock()
	defer n.audioMu.Unlock()
	if n.closed.Load() {
		return
	}
	play, volume := n.center.Push(item)
	if play {
		kind := item.Sound
		if kind == "" {
			kind = item.Level
		}
		playNoticeSound(kind, volume)
	}
	n.changed()
}
func (n *NotificationCenter) hasSurface() bool {
	return len(n.center.Snapshot().Items) > 0 || n.linger.Load() > time.Now().UnixMilli()
}
func (n *NotificationCenter) handle(e modules.Event) {
	n.mu.Lock()
	defer n.mu.Unlock()
	name := e.ModuleName
	if name == "" {
		name = e.ModuleID
	}
	icon := e.ModuleIcon
	if icon == "" {
		icon = "box"
	}
	base := notice.Item{ModuleID: e.ModuleID, ModuleName: name, Icon: icon}
	switch e.Kind {
	case "progress", "notify":
		if e.Notification == nil {
			return
		}
		p := e.Notification
		localID := p.ID
		if localID == "" {
			localID = n.active[e.ModuleID]
		}
		if localID == "" {
			if p.Progress != nil {
				localID = "progress"
			} else {
				localID = fmt.Sprint(e.Revision)
			}
		}
		base.ID = e.ModuleID + ":" + localID
		base.Title = p.Title
		base.Body = p.Body
		base.Level = p.Level
		base.Progress = p.Progress
		base.Silent = p.Silent
		base.Sound = p.Sound
		if p.Level == "error" {
			n.recentErrors[e.ModuleID] = time.Now()
		}
		if p.Progress != nil {
			n.active[e.ModuleID] = localID
			if base.Title == "" {
				base.Title = "Выполняется"
			}
			if *p.Progress == 100 {
				base.Progress = nil
				base.Level = "success"
				if p.Title == "" {
					base.Title = "Операция завершена"
				}
			}
		} else {
			if n.active[e.ModuleID] == localID && base.Level == "info" {
				base.Level = "success"
			}
			delete(n.active, e.ModuleID)
		}
		if e.ModuleID == "rune-timer" {
			base.Sound = "timer"
			if base.Title == name {
				base.Title = "Время вышло"
			}
		} else if base.Title == name && base.Progress == nil && base.Level == "success" {
			base.Title = "Операция завершена"
		}
		n.publish(base)
	case "state":
		if e.State == nil {
			return
		}
		s := e.State
		previous := n.statuses[e.ModuleID]
		n.statuses[e.ModuleID] = s.Status.State
		if s.Status.State == "err" && previous != "err" {
			if at, ok := n.recentErrors[e.ModuleID]; ok && time.Since(at) < 2*time.Second {
				return
			}
			n.recentErrors[e.ModuleID] = time.Now()
			localID := n.active[e.ModuleID]
			if localID == "" {
				localID = "status"
			}
			delete(n.active, e.ModuleID)
			base.ID = e.ModuleID + ":" + localID
			base.Title = "Ошибка модуля"
			base.Body = s.Status.Text
			base.Level = "error"
			n.publish(base)
		} else if localID := n.active[e.ModuleID]; localID != "" && s.Progress != nil && !s.Progress.Running {
			delete(n.active, e.ModuleID)
			base.ID = e.ModuleID + ":" + localID
			base.Title = "Операция завершена"
			base.Body = s.Progress.Message
			base.Level = "success"
			if s.Status.State == "idle" {
				base.Level = "warn"
				base.Title = "Операция остановлена"
			}
			n.publish(base)
		}
	}
}
