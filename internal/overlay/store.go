package overlay

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
)

type Widget struct {
	ModuleID string  `json:"moduleId"`
	Pinned   bool    `json:"pinned"`
	Visible  bool    `json:"visible"`
	X        int     `json:"x"`
	Y        int     `json:"y"`
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	Opacity  float64 `json:"opacity"`
}
type Alarm struct {
	Surface  string `json:"surface"`
	ModuleID string `json:"moduleId"`
	Key      string `json:"key"`
	Deadline int64  `json:"deadline"`
	Title    string `json:"title"`
	Message  string `json:"message"`
}
type State struct {
	SchemaVersion int               `json:"schemaVersion"`
	Hotkey        string            `json:"hotkey"`
	Widgets       map[string]Widget `json:"widgets"`
	Alarms        map[string]Alarm  `json:"alarms"`
	Delivered     map[string]int64  `json:"delivered"`
}
type Store struct {
	mu    sync.Mutex
	path  string
	state State
}

func clone[T any](v T) T {
	data, _ := json.Marshal(v)
	var result T
	_ = json.Unmarshal(data, &result)
	return result
}
func Open(path string) (*Store, error) {
	s := &Store{path: path, state: State{SchemaVersion: 2, Hotkey: "Ctrl+Shift+R", Widgets: map[string]Widget{}, Alarms: map[string]Alarm{}, Delivered: map[string]int64{}}}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		var legacy struct {
			SchemaVersion int               `json:"schemaVersion"`
			Pins          map[string]Widget `json:"pins"`
		}
		if err = json.Unmarshal(data, &legacy); err != nil {
			return nil, fmt.Errorf("invalid overlay state: %w", err)
		}
		if err = json.Unmarshal(data, &s.state); err != nil {
			return nil, fmt.Errorf("invalid overlay state: %w", err)
		}
		if s.state.Widgets == nil {
			s.state.Widgets = map[string]Widget{}
		}
		if legacy.SchemaVersion < 2 {
			for id, p := range legacy.Pins {
				p.ModuleID = id
				p.Visible = p.Pinned
				p.Height = max(100, p.Height-32)
				s.state.Widgets[id] = p
			}
		}
	}
	s.state.SchemaVersion = 2
	if s.state.Hotkey == "" {
		s.state.Hotkey = "Ctrl+Shift+R"
	}
	if s.state.Widgets == nil {
		s.state.Widgets = map[string]Widget{}
	}
	if s.state.Alarms == nil {
		s.state.Alarms = map[string]Alarm{}
	}
	if s.state.Delivered == nil {
		s.state.Delivered = map[string]int64{}
	}
	for id, p := range s.state.Widgets {
		p.ModuleID = id
		p.Width = max(180, min(1600, p.Width))
		p.Height = max(100, min(1200, p.Height))
		if math.IsNaN(p.Opacity) || p.Opacity < .3 || p.Opacity > 1 {
			p.Opacity = 1
		}
		s.state.Widgets[id] = p
	}
	return s, nil
}
func (s *Store) Snapshot() State { s.mu.Lock(); defer s.mu.Unlock(); return clone(s.state) }
func (s *Store) Update(change func(*State) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := clone(s.state)
	if err := change(&next); err != nil {
		return err
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".overlay-*.tmp")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if err = file.Chmod(0600); err == nil {
		_, err = file.Write(data)
	}
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(name, s.path); err != nil {
		return err
	}
	s.state = next
	return nil
}
