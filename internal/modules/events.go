package modules

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"mime"
	"path/filepath"
	"strings"
	"time"
)

// Publication under mu preserves per-module event ordering.
func (m *Manager) nextLocked(record *record) uint64 {
	m.sequence++
	record.revision = m.sequence
	return m.sequence
}
func (m *Manager) publishStateLocked(record *record) {
	revision := m.nextLocked(record)
	if m.emit != nil {
		state := clone(record.state)
		m.emit(Event{ModuleID: record.manifest.ID, ModuleName: record.manifest.Name, ModuleIcon: record.manifest.Icon, Revision: revision, Kind: "state", State: &state})
	}
}
func (m *Manager) logLocked(record *record, level, text string) {
	line := Log{Time: time.Now().Format("15:04:05"), Level: level, Message: text}
	record.state.Logs = append(record.state.Logs, line)
	if len(record.state.Logs) > 500 {
		record.state.Logs = record.state.Logs[len(record.state.Logs)-500:]
	}
	revision := m.nextLocked(record)
	if m.emit != nil {
		m.emit(Event{ModuleID: record.manifest.ID, Revision: revision, Kind: "log", Log: &line})
	}
}
func (m *Manager) consume(record *record, source *process, line string, stderr bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	level := "INFO"
	if stderr {
		level = "ERROR"
	}
	if stderr || !strings.HasPrefix(line, "@@HUB:") {
		m.logLocked(record, level, line)
		return
	}
	var payload struct {
		Payload json.RawMessage `json:"payload"`
		ID      string          `json:"id"`
		Silent  bool            `json:"silent"`
		Sound   string          `json:"sound"`
		Type    string          `json:"type"`
		Percent *float64        `json:"percent"`
		Message string          `json:"message"`
		State   string          `json:"state"`
		Text    string          `json:"text"`
		Level   string          `json:"level"`
		Title   string          `json:"title"`
		Body    string          `json:"body"`
	}
	if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "@@HUB:")), &payload); err != nil {
		m.logLocked(record, "WARN", "Invalid IPC JSON: "+line)
		return
	}
	if len(payload.ID) > 128 || len(payload.Title) > 256 || len(payload.Body) > 4096 || len(payload.Message) > 4096 {
		m.logLocked(record, "WARN", "IPC notification exceeds size limits")
		return
	}
	switch payload.Type {
	case "fx":
		if record.manifest.Overlay == nil || record.manifest.Overlay.FX == "" || len(payload.Payload) > 65536 {
			m.logLocked(record, "WARN", "Invalid FX IPC (missing overlay.fx or payload exceeds 64 KiB)")
			return
		}
		var value any
		if len(payload.Payload) > 0 {
			if err := json.Unmarshal(payload.Payload, &value); err != nil {
				m.logLocked(record, "WARN", "Invalid FX payload")
				return
			}
		}
		if m.emit != nil {
			m.emit(Event{ModuleID: record.manifest.ID, Revision: m.nextLocked(record), Kind: "fx", Data: value})
		}
	case "progress":
		if payload.Percent == nil || math.IsNaN(*payload.Percent) || *payload.Percent < 0 || *payload.Percent > 100 {
			m.logLocked(record, "WARN", "Invalid progress IPC")
			return
		}
		record.state.Progress = &Progress{Percent: *payload.Percent, Message: payload.Message, Running: true}
		m.publishStateLocked(record)
		if m.emit != nil {
			m.emit(Event{ModuleID: record.manifest.ID, ModuleName: record.manifest.Name, ModuleIcon: record.manifest.Icon, Revision: m.nextLocked(record), Kind: "progress", Notification: &Notification{ID: payload.ID, Level: "info", Title: payload.Title, Body: payload.Message, Silent: payload.Silent, Progress: payload.Percent}})
		}
	case "status":
		if payload.State != "ok" && payload.State != "warn" && payload.State != "err" && payload.State != "idle" {
			m.logLocked(record, "WARN", "Invalid status IPC")
			return
		}
		record.state.Status = Status{payload.State, payload.Text}
		source.statusReceived = true
		m.publishStateLocked(record)
	case "notify":
		if payload.Level != "info" && payload.Level != "success" && payload.Level != "warn" && payload.Level != "error" {
			m.logLocked(record, "WARN", "Invalid notification IPC")
			return
		}
		notification := Notification{ID: payload.ID, Level: payload.Level, Title: payload.Title, Body: payload.Body, Silent: payload.Silent, Sound: payload.Sound}
		if m.emit != nil {
			m.emit(Event{ModuleID: record.manifest.ID, ModuleName: record.manifest.Name, ModuleIcon: record.manifest.Icon, Revision: m.nextLocked(record), Kind: "notify", Notification: &notification})
		}
	default:
		m.logLocked(record, "WARN", fmt.Sprintf("Unknown IPC type %q", payload.Type))
	}
}
func bannerDataURL(path string, data []byte) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif":
		return "data:" + mime.TypeByExtension(filepath.Ext(path)) + ";base64," + base64.StdEncoding.EncodeToString(data)
	default:
		return ""
	}
}
