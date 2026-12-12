package notice

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Settings struct {
	Volume float64 `json:"volume"`
	Muted  bool    `json:"muted"`
	DND    bool    `json:"dnd"`
}
type Item struct {
	ID         string   `json:"id"`
	ModuleID   string   `json:"moduleId"`
	ModuleName string   `json:"moduleName"`
	Icon       string   `json:"icon"`
	Level      string   `json:"level"`
	Title      string   `json:"title"`
	Body       string   `json:"body"`
	Silent     bool     `json:"silent"`
	Sound      string   `json:"sound"`
	Progress   *float64 `json:"progress"`
	CreatedAt  int64    `json:"createdAt"`
	UpdatedAt  int64    `json:"updatedAt"`
	ExpiresAt  int64    `json:"expiresAt"`
}
type Snapshot struct {
	Settings Settings `json:"settings"`
	Items    []Item   `json:"items"`
}
type Center struct {
	mu        sync.Mutex
	path      string
	settings  Settings
	items     []Item
	now       func() time.Time
	lastSound time.Time
	evicted   map[string]bool
}

func Open(path string) (*Center, error) {
	c := &Center{path: path, settings: Settings{Volume: .35}, now: time.Now, items: []Item{}, evicted: map[string]bool{}}
	data, err := os.ReadFile(path)
	if err == nil {
		if err = json.Unmarshal(data, &c.settings); err != nil {
			return nil, err
		}
		if !valid(c.settings) {
			return nil, errors.New("invalid notification settings")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return c, nil
}
func valid(s Settings) bool {
	return !math.IsNaN(s.Volume) && !math.IsInf(s.Volume, 0) && s.Volume >= 0 && s.Volume <= 1
}
func (c *Center) SaveSettings(s Settings) error {
	if !valid(s) {
		return errors.New("громкость должна быть от 0 до 100%")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(c.path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(c.path), ".notifications-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(s)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(f.Name(), c.path); err != nil {
		return err
	}
	c.settings = s
	if s.DND {
		c.items = []Item{}
	}
	return nil
}
func cloneItem(n Item) Item {
	if n.Progress != nil {
		p := *n.Progress
		n.Progress = &p
	}
	return n
}
func (c *Center) Snapshot() Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	items := make([]Item, len(c.items))
	for i, n := range c.items {
		items[i] = cloneItem(n)
	}
	return Snapshot{Settings: c.settings, Items: items}
}
func Lifetime(level string) time.Duration {
	switch level {
	case "warn":
		return 6 * time.Second
	case "error":
		return 9 * time.Second
	default:
		return 4 * time.Second
	}
}

// Push returns whether this update should play a sound. Progress never beeps per tick.
func (c *Center) Push(n Item) (bool, float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.settings.DND {
		return false, 0
	}
	if n.Progress != nil && *n.Progress > 0 && c.evicted[n.ID] {
		return false, 0
	}
	if n.Progress == nil || *n.Progress == 0 {
		delete(c.evicted, n.ID)
	}
	if n.Level != "success" && n.Level != "warn" && n.Level != "error" {
		n.Level = "info"
	}
	if n.Progress != nil && (math.IsNaN(*n.Progress) || math.IsInf(*n.Progress, 0) || *n.Progress < 0 || *n.Progress > 100) {
		return false, 0
	}
	index := -1
	var old Item
	for i, item := range c.items {
		if item.ID == n.ID {
			index = i
			old = item
			break
		}
	}
	if index >= 0 && old.Progress != nil && n.Progress == nil && n.Level == "info" {
		n.Level = "success"
	}
	now := c.now()
	n.UpdatedAt = now.UnixMilli()
	n.CreatedAt = n.UpdatedAt
	if index >= 0 {
		n.CreatedAt = old.CreatedAt
	}
	if n.Progress == nil {
		n.ExpiresAt = now.Add(Lifetime(n.Level)).UnixMilli()
	} else {
		n.ExpiresAt = 0
	}
	n = cloneItem(n)
	if index < 0 {
		c.items = append(c.items, n)
		if len(c.items) > 4 {
			if dropped := c.items[0]; dropped.Progress != nil {
				c.evicted[dropped.ID] = true
				if len(c.evicted) > 128 {
					for id := range c.evicted {
						delete(c.evicted, id)
						break
					}
				}
			}
			c.items = append([]Item{}, c.items[len(c.items)-4:]...)
		}
	} else {
		c.items[index] = n
	}
	play := n.Progress == nil && !n.Silent && !c.settings.Muted && c.settings.Volume > 0 && (index < 0 || old.Progress != nil || old.Level != n.Level)
	if play && now.Sub(c.lastSound) >= 350*time.Millisecond {
		c.lastSound = now
		return true, c.settings.Volume
	}
	return false, 0
}
func (c *Center) Expire() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now().UnixMilli()
	kept := c.items[:0]
	changed := false
	for _, n := range c.items {
		if n.ExpiresAt > 0 && n.ExpiresAt <= now {
			changed = true
		} else {
			kept = append(kept, n)
		}
	}
	c.items = kept
	return changed
}
func (c *Center) Dismiss(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, n := range c.items {
		if n.ID == id {
			c.items = append(c.items[:i], c.items[i+1:]...)
			return
		}
	}
}
