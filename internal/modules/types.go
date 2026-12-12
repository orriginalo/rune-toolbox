package modules

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"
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
	Min         *float64 `json:"min,omitempty"`
	Max         *float64 `json:"max,omitempty"`
	Step        *float64 `json:"step,omitempty"`
	Unit        string   `json:"unit,omitempty"`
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
type Overlay struct {
	FX           string   `json:"fx,omitempty"`
	Entry        string   `json:"entry,omitempty"`
	Width        int      `json:"width"`
	Height       int      `json:"height"`
	Pinnable     bool     `json:"pinnable"`
	Transparent  bool     `json:"transparent"`
	QuickToggle  bool     `json:"quick_toggle"`
	QuickActions []string `json:"quick_actions"`
}
type Manifest struct {
	Overlay        *Overlay  `json:"overlay,omitempty"`
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	ShortName      string    `json:"short_name,omitempty"`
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
	ID       string   `json:"id,omitempty"`
	Silent   bool     `json:"silent,omitempty"`
	Sound    string   `json:"sound,omitempty"`
	Progress *float64 `json:"progress,omitempty"`
	Level    string   `json:"level"`
	Title    string   `json:"title"`
	Body     string   `json:"body"`
}
type Event struct {
	ModuleName   string        `json:"moduleName,omitempty"`
	ModuleIcon   string        `json:"moduleIcon,omitempty"`
	Data         any           `json:"data,omitempty"`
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
	if strings.ContainsAny(m.ShortName, "\r\n\t") || utf8.RuneCountInString(m.ShortName) > 64 {
		return fmt.Errorf("short_name must be a single line of up to 64 characters")
	}
	m.ShortName = strings.TrimSpace(m.ShortName)
	if m.Type != "utility" && m.Type != "service" && m.Type != "hybrid" && m.Type != "widget" {
		return fmt.Errorf("unknown module type %q", m.Type)
	}
	if m.UI != nil {
		if err := m.UI.validate(); err != nil {
			return err
		}
	}
	if m.Overlay != nil {
		o := m.Overlay
		if o.Entry != "" {
			if err := (ModuleUI{Type: "static", Entry: o.Entry}).validate(); err != nil {
				return err
			}
		}
		if o.FX != "" {
			if err := (ModuleUI{Type: "static", Entry: o.FX}).validate(); err != nil {
				return fmt.Errorf("overlay.fx: %w", err)
			}
		}
		if o.Entry == "" && o.FX == "" && !o.QuickToggle && len(o.QuickActions) == 0 {
			return fmt.Errorf("overlay requires entry, fx or quick controls")
		}
		if o.QuickToggle && m.Type != "service" && m.Type != "hybrid" {
			return fmt.Errorf("quick_toggle requires a service or hybrid")
		}
		if o.Width == 0 {
			o.Width = 340
		}
		if o.Height == 0 {
			o.Height = 220
		}
		if o.Width < 180 || o.Width > 1200 || o.Height < 100 || o.Height > 1000 {
			return fmt.Errorf("overlay size out of range")
		}
		if o.QuickActions == nil {
			o.QuickActions = []string{}
		}
	}
	if m.Type == "widget" && (m.Command != "" || m.Overlay == nil || (m.Overlay.Entry == "" && m.Overlay.FX == "") || len(m.Actions) > 0 || m.Autostart) {
		return fmt.Errorf("widget must have overlay entry or fx and no process/actions/autostart")
	}
	uiOnly := m.Type == "widget" || (m.Type == "utility" && ((m.UI != nil && m.UI.Type == "static") || (m.Overlay != nil && (m.Overlay.Entry != "" || m.Overlay.FX != ""))))
	if m.Command == "" && (!uiOnly || len(m.Actions) != 0 || m.Autostart) {
		return fmt.Errorf("command is required except for UI-only modules")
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
	if m.Overlay != nil {
		for _, id := range m.Overlay.QuickActions {
			if !seen[id] {
				return fmt.Errorf("unknown overlay action %q", id)
			}
		}
	}
	seen = map[string]bool{}
	for i := range m.SettingsSchema {
		f := &m.SettingsSchema[i]
		if f.Key == "" || f.Label == "" || seen[f.Key] {
			return fmt.Errorf("invalid or duplicate setting %q", f.Key)
		}
		seen[f.Key] = true
		if f.Display != "" && !((f.Type == "select" && (f.Display == "pills" || f.Display == "dropdown")) || (f.Type == "number" && f.Display == "slider")) {
			return fmt.Errorf("invalid display for %s", f.Key)
		}
		if f.Type == "number" {
			for _, bound := range []*float64{f.Min, f.Max, f.Step} {
				if bound != nil && (math.IsNaN(*bound) || math.IsInf(*bound, 0)) {
					return fmt.Errorf("invalid numeric bounds for %s", f.Key)
				}
			}
			if f.Min != nil && f.Max != nil && *f.Min >= *f.Max {
				return fmt.Errorf("min must be less than max for %s", f.Key)
			}
			if f.Step != nil && *f.Step <= 0 {
				return fmt.Errorf("step must be positive for %s", f.Key)
			}
			if f.Display == "slider" && (f.Min == nil || f.Max == nil) {
				return fmt.Errorf("slider requires min and max for %s", f.Key)
			}
			if f.Display == "slider" && f.Step == nil {
				step := float64(1)
				f.Step = &step
			}
		} else if f.Min != nil || f.Max != nil || f.Step != nil || f.Unit != "" {
			return fmt.Errorf("numeric options require number type for %s", f.Key)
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
				if f.Min != nil {
					f.Default = *f.Min
				}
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
		if valid && f.Min != nil {
			valid = n >= *f.Min
		}
		if valid && f.Max != nil {
			valid = n <= *f.Max
		}
		if valid && f.Step != nil {
			base := float64(0)
			if f.Min != nil {
				base = *f.Min
			}
			steps := (n - base) / *f.Step
			valid = math.Abs(steps-math.Round(steps)) <= 1e-8*math.Max(1, math.Abs(steps))
		}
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
