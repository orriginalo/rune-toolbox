package modules

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
)

type Action struct {
	ID          string   `json:"id"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Args        []string `json:"args"`
	Style       string   `json:"style"`
	Confirm     string   `json:"confirm,omitempty"`
}
type Field struct {
	Category    string   `json:"category,omitempty"`
	Display     string   `json:"display,omitempty"`
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type"`
	Mode        string   `json:"mode,omitempty"`
	Options     []string `json:"options,omitempty"`
	Default     any      `json:"default"`
}
type Manifest struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	Version        string    `json:"version"`
	Icon           string    `json:"icon"`
	Banner         string    `json:"banner,omitempty"`
	Type           string    `json:"type"`
	Command        string    `json:"command"`
	DefaultArgs    []string  `json:"default_args"`
	Autostart      bool      `json:"autostart"`
	UI             *ModuleUI `json:"ui"`
	Actions        []Action  `json:"actions"`
	SettingsSchema []Field   `json:"settings_schema"`
}
type Status struct {
	State string `json:"state"`
	Text  string `json:"text"`
}
type Progress struct {
	Percent float64 `json:"percent"`
	Message string  `json:"message"`
	Running bool    `json:"running"`
}
type Log struct {
	Time    string `json:"time"`
	Level   string `json:"level"`
	Message string `json:"message"`
}
type State struct {
	ActionRunning bool           `json:"actionRunning"`
	Settings      map[string]any `json:"settings"`
	Status        Status         `json:"status"`
	Running       bool           `json:"running"`
	Progress      *Progress      `json:"progress"`
	Logs          []Log          `json:"logs"`
}
type Snapshot struct {
	Manifest Manifest `json:"manifest"`
	State    State    `json:"state"`
	Revision uint64   `json:"revision"`
}
type ScanResult struct {
	Modules   []Snapshot `json:"modules"`
	Directory string     `json:"directory"`
	Issues    []string   `json:"issues"`
}
type Notification struct {
	Level string `json:"level"`
	Title string `json:"title"`
	Body  string `json:"body"`
}
type Event struct {
	ModuleID     string        `json:"moduleID"`
	Revision     uint64        `json:"revision"`
	Kind         string        `json:"kind"`
	State        *State        `json:"state,omitempty"`
	Log          *Log          `json:"log,omitempty"`
	Notification *Notification `json:"notification,omitempty"`
}

var validID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

func validateManifest(m *Manifest) error {
	if !validID.MatchString(m.ID) || m.Name == "" {
		return fmt.Errorf("manifest requires a valid id and name")
	}
	if m.Type != "utility" && m.Type != "service" && m.Type != "hybrid" {
		return fmt.Errorf("unknown module type %q", m.Type)
	}
	if m.UI != nil {
		if err := m.UI.validate(); err != nil {
			return err
		}
	}
	if m.Command == "" && (m.Type != "utility" || m.UI == nil || m.UI.Type != "static" || len(m.Actions) != 0 || m.Autostart) {
		return fmt.Errorf("command is required except for a static utility without actions or autostart")
	}
	if m.Actions == nil {
		m.Actions = []Action{}
	}
	if m.SettingsSchema == nil {
		m.SettingsSchema = []Field{}
	}
	if m.DefaultArgs == nil {
		m.DefaultArgs = []string{}
	}
	seen := map[string]bool{}
	for i := range m.Actions {
		a := &m.Actions[i]
		if a.ID == "" || a.Label == "" || seen[a.ID] {
			return fmt.Errorf("invalid or duplicate action %q", a.ID)
		}
		seen[a.ID] = true
		if a.Style == "" {
			a.Style = "secondary"
		}
		if a.Style != "primary" && a.Style != "secondary" && a.Style != "danger" {
			return fmt.Errorf("invalid action style %q", a.Style)
		}
		if a.Args == nil {
			a.Args = []string{}
		}
	}
	seen = map[string]bool{}
	for i := range m.SettingsSchema {
		f := &m.SettingsSchema[i]
		if f.Key == "" || f.Label == "" || seen[f.Key] {
			return fmt.Errorf("invalid or duplicate setting %q", f.Key)
		}
		seen[f.Key] = true
		if f.Display != "" && (f.Type != "select" || (f.Display != "pills" && f.Display != "dropdown")) {
			return fmt.Errorf("invalid display for %s", f.Key)
		}
		switch f.Type {
		case "text", "password", "number", "toggle", "select", "path", "list":
		default:
			return fmt.Errorf("unknown setting type %q", f.Type)
		}
		if f.Type == "path" && f.Mode != "file" && f.Mode != "dir" {
			return fmt.Errorf("invalid path mode for %s", f.Key)
		}
		if f.Type == "select" && len(f.Options) == 0 {
			return fmt.Errorf("missing options for %s", f.Key)
		}
		if f.Default == nil {
			switch f.Type {
			case "number":
				f.Default = float64(0)
			case "toggle":
				f.Default = false
			case "list":
				f.Default = []any{}
			case "select":
				f.Default = f.Options[0]
			default:
				f.Default = ""
			}
		}
		if err := validateValue(*f, f.Default); err != nil {
			return err
		}
	}
	return nil
}
func validateValue(f Field, value any) error {
	valid := false
	switch f.Type {
	case "number":
		n, ok := value.(float64)
		valid = ok && !math.IsNaN(n) && !math.IsInf(n, 0)
	case "toggle":
		_, valid = value.(bool)
	case "list":
		items, ok := value.([]any)
		valid = ok
		for _, item := range items {
			if _, ok := item.(string); !ok {
				valid = false
			}
		}
	case "select":
		text, ok := value.(string)
		if ok {
			for _, option := range f.Options {
				if text == option {
					valid = true
				}
			}
		}
	default:
		_, valid = value.(string)
	}
	if !valid {
		return fmt.Errorf("invalid value for %s", f.Key)
	}
	return nil
}
func clone[T any](value T) T {
	data, _ := json.Marshal(value)
	var copy T
	_ = json.Unmarshal(data, &copy)
	return copy
}
