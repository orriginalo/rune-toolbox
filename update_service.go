package main

import (
	"changeme/internal/modules"
	"changeme/internal/updates"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

//go:embed assets/update-public.pem
var updatePublicKey []byte

//go:embed frontend/package.json
var applicationMetadata []byte

func appVersion() string {
	var m struct {
		Version string `json:"version"`
	}
	_ = json.Unmarshal(applicationMetadata, &m)
	return m.Version
}

type UpdatePreferences struct {
	AutoCheck    bool `json:"autoCheck"`
	AutoDownload bool `json:"autoDownload"`
}
type UpdateSnapshot struct {
	Revision    uint64            `json:"revision"`
	Preferences UpdatePreferences `json:"preferences"`
	Current     string            `json:"current"`
	Latest      string            `json:"latest"`
	Phase       string            `json:"phase"`
	Error       string            `json:"error"`
	LastChecked string            `json:"lastChecked"`
	Written     int64             `json:"written"`
	Total       int64             `json:"total"`
	Busy        bool              `json:"busy"`
	Development bool              `json:"development"`
}
type UpdateService struct {
	app          *application.App
	core         *modules.Manager
	notices      *NotificationCenter
	path         string
	mu           sync.Mutex
	state        UpdateSnapshot
	closed       bool
	ctx          context.Context
	cancel       context.CancelFunc
	work         sync.WaitGroup
	frames       map[string]bool
	pending      map[string]bool
	prepareID    string
	prepareError string
	prepareWake  chan struct{}
}

func newUpdateService(dir string) *UpdateService {
	s := &UpdateService{path: filepath.Join(dir, "updates.json"), frames: map[string]bool{}, prepareWake: make(chan struct{}, 1)}
	s.state = UpdateSnapshot{Preferences: UpdatePreferences{true, true}, Current: appVersion(), Phase: "idle", Development: !productionBuild}
	if data, err := os.ReadFile(s.path); err == nil {
		preferences := s.state.Preferences
		if json.Unmarshal(data, &preferences) == nil {
			s.state.Preferences = preferences
		}
	}
	return s
}
func (s *UpdateService) Snapshot() UpdateSnapshot { s.mu.Lock(); defer s.mu.Unlock(); return s.state }
func (s *UpdateService) change(fn func(*UpdateSnapshot)) {
	s.mu.Lock()
	fn(&s.state)
	s.state.Revision++
	s.mu.Unlock()
	if s.app != nil {
		s.app.Event.Emit("app:update", s.Snapshot())
	}
}
func (s *UpdateService) ServiceStartup(context.Context, application.ServiceOptions) error {
	s.ctx, s.cancel = context.WithCancel(context.Background())
	if err := s.app.Updater.Init(updater.Config{CurrentVersion: appVersion(), Providers: []updater.Provider{updates.NewGitHub(nil)}, PublicKey: updatePublicKey, Window: updater.WindowNone}); err != nil {
		return err
	}
	s.app.Event.On(updater.EventDownloadProgress, func(e *application.CustomEvent) {
		if p, ok := e.Data.(updater.Progress); ok {
			s.change(func(v *UpdateSnapshot) { v.Written = p.Written; v.Total = p.Total })
		}
	})
	s.app.Event.On(updater.EventVerifying, func(*application.CustomEvent) { s.change(func(v *UpdateSnapshot) { v.Phase = "verifying" }) })
	if productionBuild {
		s.work.Add(1)
		go func() {
			defer s.work.Done()
			timer := time.NewTimer(25 * time.Second)
			defer timer.Stop()
			for {
				select {
				case <-s.ctx.Done():
					return
				case <-timer.C:
					if s.Snapshot().Preferences.AutoCheck {
						_ = s.Check()
					}
					timer.Reset(6 * time.Hour)
				}
			}
		}()
	}
	return nil
}
func (s *UpdateService) ServiceShutdown() error {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
	s.work.Wait()
	return nil
}
func (s *UpdateService) SavePreferences(autoCheck, autoDownload bool) error {
	preferences := UpdatePreferences{autoCheck, autoDownload}
	data, _ := json.MarshalIndent(preferences, "", "  ")
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("приложение закрывается")
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(s.path), ".updates-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	e := f.Close()
	if err != nil {
		return err
	}
	if e != nil {
		return e
	}
	if err = os.Rename(f.Name(), s.path); err != nil {
		return err
	}
	s.state.Preferences = preferences
	// Return the new preferences through Snapshot; avoid emitting while holding mu.
	s.state.Revision++
	return nil
}
func (s *UpdateService) begin(fn func(context.Context) error) error {
	s.mu.Lock()
	if s.closed || s.ctx == nil {
		s.mu.Unlock()
		return errors.New("обновления ещё не готовы")
	}
	if s.state.Busy || s.state.Phase == "ready" {
		s.mu.Unlock()
		return nil
	}
	s.state.Busy = true
	s.state.Error = ""
	s.work.Add(1)
	s.mu.Unlock()
	s.change(func(*UpdateSnapshot) {})
	go func() {
		defer s.work.Done()
		ctx, cancel := context.WithTimeout(s.ctx, 4*time.Minute)
		defer cancel()
		err := fn(ctx)
		s.change(func(v *UpdateSnapshot) {
			v.Busy = false
			if err != nil && s.ctx.Err() == nil {
				v.Error = err.Error()
				v.Phase = "error"
			}
		})
	}()
	return nil
}
func (s *UpdateService) Check() error {
	return s.begin(func(ctx context.Context) error {
		s.change(func(v *UpdateSnapshot) { v.Phase = "checking"; v.Written = 0; v.Total = 0 })
		release, err := s.app.Updater.Check(ctx)
		s.change(func(v *UpdateSnapshot) { v.LastChecked = time.Now().UTC().Format(time.RFC3339) })
		if err != nil {
			return err
		}
		if release == nil {
			s.change(func(v *UpdateSnapshot) { v.Phase = "up-to-date"; v.Latest = "" })
			return nil
		}
		s.change(func(v *UpdateSnapshot) { v.Phase = "available"; v.Latest = release.Version })
		if productionBuild && s.Snapshot().Preferences.AutoDownload {
			return s.download(ctx)
		}
		return nil
	})
}
func (s *UpdateService) Download() error {
	if !productionBuild {
		return errors.New("установка обновлений отключена в wails dev")
	}
	return s.begin(s.download)
}
func (s *UpdateService) download(ctx context.Context) error {
	s.change(func(v *UpdateSnapshot) { v.Phase = "downloading"; v.Written = 0; v.Total = 0 })
	if err := s.app.Updater.DownloadAndInstall(ctx); err != nil {
		return err
	}
	s.change(func(v *UpdateSnapshot) { v.Phase = "ready" })
	if s.notices != nil {
		s.notices.handle(modules.Event{Kind: "notify", ModuleID: "rune-toolbox", ModuleName: "Rune Toolbox", ModuleIcon: "download", Notification: &modules.Notification{ID: "app-update", Level: "info", Title: "Обновление готово", Body: "Откройте настройки Toolbox, чтобы перезапустить приложение."}})
	}
	return nil
}
func (s *UpdateService) RegisterFrame(id string, active bool) {
	if id == "" || len(id) > 100 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if active {
		if len(s.frames) < 128 {
			s.frames[id] = true
		}
	} else {
		delete(s.frames, id)
		delete(s.pending, id)
		s.wakePrepare()
	}
}
func (s *UpdateService) AckFrame(operation, id, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if operation != s.prepareID || !s.pending[id] {
		return
	}
	delete(s.pending, id)
	if message != "" {
		s.prepareError = message
	}
	s.wakePrepare()
}
func (s *UpdateService) wakePrepare() {
	select {
	case s.prepareWake <- struct{}{}:
	default:
	}
}
func (s *UpdateService) flushFrames() error {
	s.mu.Lock()
	s.prepareID = fmt.Sprint(time.Now().UnixNano())
	id := s.prepareID
	s.pending = map[string]bool{}
	for k := range s.frames {
		s.pending[k] = true
	}
	s.prepareError = ""
	s.mu.Unlock()
	s.app.Event.Emit("update:prepare", map[string]string{"operation": id})
	timer := time.NewTimer(22 * time.Second)
	defer timer.Stop()
	defer func() { s.mu.Lock(); s.prepareID = ""; s.pending = nil; s.mu.Unlock() }()
	for {
		s.mu.Lock()
		count, message := len(s.pending), s.prepareError
		s.mu.Unlock()
		if message != "" {
			return errors.New(message)
		}
		if count == 0 {
			return nil
		}
		select {
		case <-s.ctx.Done():
			return s.ctx.Err()
		case <-timer.C:
			return errors.New("виджеты не подтвердили сохранение; повторите обновление")
		case <-s.prepareWake:
		}
	}
}
func (s *UpdateService) Restart() error {
	if !productionBuild {
		return errors.New("установка обновлений отключена в wails dev")
	}
	s.mu.Lock()
	if s.closed || s.state.Busy || s.state.Phase != "ready" {
		s.mu.Unlock()
		return errors.New("обновление ещё не готово")
	}
	s.state.Busy = true
	s.mu.Unlock()
	var result error
	defer func() {
		s.change(func(v *UpdateSnapshot) {
			v.Busy = false
			if result != nil {
				v.Error = result.Error()
			}
		})
	}()
	if _, result = s.core.UpdateSession(); result != nil {
		return result
	}
	if result = s.flushFrames(); result != nil {
		return result
	}
	var running []string
	running, result = s.core.UpdateSession()
	if result != nil {
		return result
	}
	previous, existed := os.LookupEnv("RUNE_RESUME_MODULES")
	os.Setenv("RUNE_RESUME_MODULES", strings.Join(running, ","))
	result = s.app.Updater.Restart(s.ctx)
	if result != nil {
		if existed {
			os.Setenv("RUNE_RESUME_MODULES", previous)
		} else {
			os.Unsetenv("RUNE_RESUME_MODULES")
		}
	}
	return result
}
