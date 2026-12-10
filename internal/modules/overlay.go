package modules

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

//go:embed overlay_bridge.js
var overlayBridge string

//go:embed overlay-fonts/*.woff2
var overlayFonts embed.FS
var headTag = regexp.MustCompile(`(?i)<head(?:\s[^>]*)?>`)

const overlayCSS = `<style>@font-face{font-family:"Rune Sans";src:url("./_rune_fonts/sans-latin.woff2")}@font-face{font-family:"Rune Sans";src:url("./_rune_fonts/sans-cyrillic.woff2");unicode-range:U+0400-052F}@font-face{font-family:"Rune Mono";src:url("./_rune_fonts/mono.woff2")}:root{--bg:#0E0E11;--surface:#16161B;--accent:#5E6AD2;--text:#F4F4F5;--muted:#9CA3AF;color-scheme:dark;font:13px/1.45 "Rune Sans",system-ui,sans-serif;color:var(--text);background:transparent}*{box-sizing:border-box}body{margin:0}button,input,textarea{font:inherit;color:inherit}button{cursor:pointer}button:disabled{cursor:default;opacity:.5}:focus-visible{outline:2px solid var(--accent);outline-offset:2px}@media(prefers-reduced-motion:reduce){*,*::before,*::after{transition:none!important;animation:none!important}}</style>`

type overlayResponse struct {
	header http.Header
	bytes.Buffer
	code int
}

func (r *overlayResponse) WriteHeader(code int) {
	if r.code == 0 {
		r.code = code
	}
}
func (r *overlayResponse) Write(p []byte) (int, error) {
	if r.code == 0 {
		r.code = http.StatusOK
	}
	return r.Buffer.Write(p)
}
func (r *overlayResponse) Header() http.Header { return r.header }
func overlayHandler(next http.Handler, enabled bool, prefix string, host string) http.Handler {
	if !enabled {
		return next
	}
	injection := []byte(overlayCSS + "<script>" + overlayBridge + "</script>")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if strings.HasPrefix(r.URL.Path, prefix+"_rune_fonts/") {
			name := strings.TrimPrefix(r.URL.Path, prefix+"_rune_fonts/")
			if strings.ContainsAny(name, "/\\") || strings.HasPrefix(name, ".") {
				http.NotFound(w, r)
				return
			}
			data, err := overlayFonts.ReadFile("overlay-fonts/" + name)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "font/woff2")
			if r.Method != http.MethodHead {
				_, _ = w.Write(data)
			}
			return
		}
		if r.Method != "GET" || !(strings.HasSuffix(strings.ToLower(r.URL.Path), ".html") || strings.HasSuffix(strings.ToLower(r.URL.Path), ".htm")) {
			next.ServeHTTP(w, r)
			return
		}
		recorder := &overlayResponse{header: make(http.Header)}
		next.ServeHTTP(recorder, r)
		body := recorder.Bytes()
		if recorder.code == 200 {
			if loc := headTag.FindIndex(body); loc != nil {
				body = append(append(append([]byte{}, body[:loc[1]]...), injection...), body[loc[1]:]...)
			} else {
				at := 0
				if i := bytes.IndexByte(body, '>'); bytes.HasPrefix(bytes.ToLower(body), []byte("<!doctype")) && i >= 0 {
					at = i + 1
				}
				body = append(append(append([]byte{}, body[:at]...), injection...), body[at:]...)
			}
		}
		for k, v := range recorder.Header() {
			w.Header()[k] = v
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.WriteHeader(recorder.code)
		_, _ = w.Write(body)
	})
}
func (m *Manager) GetOverlayView(id string) (ViewInfo, error) {
	m.operations.Lock()
	defer m.operations.Unlock()
	r, err := m.lookup(id)
	if err != nil {
		return ViewInfo{}, err
	}
	if r.manifest.Overlay == nil || r.manifest.Overlay.Entry == "" {
		return ViewInfo{}, errors.New("module has no custom overlay")
	}
	return m.staticViewFor("overlay:"+id, r.dir, r.manifest.Overlay.Entry, true)
}
func (m *Manager) OverlayManifest(id string) (Manifest, error) {
	m.operations.Lock()
	defer m.operations.Unlock()
	r, err := m.lookup(id)
	if err != nil {
		return Manifest{}, err
	}
	if r.manifest.Overlay == nil {
		return Manifest{}, errors.New("module does not support overlay")
	}
	return clone(r.manifest), nil
}
func (m *Manager) RunOverlayAction(id, actionID string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil || len(data) > 8192 {
		return errors.New("action payload exceeds 8 KiB")
	}
	m.operations.Lock()
	defer m.operations.Unlock()
	r, err := m.lookup(id)
	if err != nil {
		return err
	}
	if r.manifest.Overlay == nil {
		return errors.New("module has no overlay")
	}
	for _, a := range r.manifest.Actions {
		if a.ID == actionID {
			return m.start(r, &a, string(data))
		}
	}
	return errors.New("unknown module action")
}

var settingKey = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,99}$`)

func readWidgetData(dir string) (map[string]any, error) {
	data, err := os.ReadFile(filepath.Join(dir, ".data", "overlay.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}
	var values map[string]any
	err = json.Unmarshal(data, &values)
	if values == nil && err == nil {
		values = map[string]any{}
	}
	return values, err
}
func (m *Manager) GetOverlaySetting(id, key string) (any, error) {
	m.operations.Lock()
	defer m.operations.Unlock()
	r, err := m.lookup(id)
	if err != nil {
		return nil, err
	}
	if r.manifest.Overlay == nil || !settingKey.MatchString(key) {
		return nil, errors.New("invalid overlay setting")
	}
	m.mu.Lock()
	v, ok := r.state.Settings[key]
	m.mu.Unlock()
	if ok {
		return clone(v), nil
	}
	values, err := readWidgetData(r.dir)
	return values[key], err
}
func (m *Manager) SetOverlaySetting(id, key string, value any) error {
	if !settingKey.MatchString(key) {
		return errors.New("invalid setting key")
	}
	data, err := json.Marshal(value)
	if err != nil || len(data) > 1<<20 {
		return errors.New("setting exceeds 1 MiB")
	}
	m.operations.Lock()
	r, err := m.lookup(id)
	if err != nil {
		m.operations.Unlock()
		return err
	}
	if r.manifest.Overlay == nil {
		m.operations.Unlock()
		return errors.New("module has no overlay")
	}
	for _, f := range r.manifest.SettingsSchema {
		if f.Key == key {
			if f.Type == "path" {
				m.operations.Unlock()
				return errors.New("измените путь в настройках Toolbox")
			}
			m.mu.Lock()
			settings := clone(r.state.Settings)
			m.mu.Unlock()
			m.operations.Unlock()
			settings[key] = value
			return m.SaveConfig(id, settings)
		}
	}
	defer m.operations.Unlock()
	values, err := readWidgetData(r.dir)
	if err != nil {
		return err
	}
	values[key] = value
	directory := filepath.Join(r.dir, ".data")
	if err = os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	if err = writeJSONFile(directory, "overlay.json", values); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	revision := m.nextLocked(r)
	if m.emit != nil {
		m.emit(Event{ModuleID: id, Revision: revision, Kind: "overlay", Data: map[string]any{"key": key, "value": value}})
	}
	return nil
}
func expandOverlayDir(value string) (string, error) {
	home, _ := os.UserHomeDir()
	value = strings.ReplaceAll(value, "%USERPROFILE%", home)
	value = os.ExpandEnv(value)
	if !filepath.IsAbs(value) {
		return "", errors.New("notes directory must be absolute")
	}
	return filepath.Clean(value), nil
}
func (m *Manager) SaveOverlayText(id, dir, name, content string) (string, error) {
	if len(content) > 1<<20 {
		return "", errors.New("note exceeds 1 MiB")
	}
	if name == "" || strings.ContainsAny(name, "/\\:\x00") || strings.HasPrefix(name, ".") || len(name) > 160 {
		return "", errors.New("invalid note filename")
	}
	ext := strings.ToLower(filepath.Ext(name))
	if ext != ".md" && ext != ".txt" {
		return "", errors.New("only .md and .txt are allowed")
	}
	m.operations.Lock()
	r, err := m.lookup(id)
	if err != nil {
		m.operations.Unlock()
		return "", err
	}
	if r.manifest.Overlay == nil {
		m.operations.Unlock()
		return "", errors.New("module has no overlay")
	}
	m.mu.Lock()
	settings := clone(r.state.Settings)
	m.mu.Unlock()
	allowed := false
	target, err := expandOverlayDir(dir)
	if err == nil {
		for _, f := range r.manifest.SettingsSchema {
			if f.Type == "path" && f.Mode == "dir" {
				if p, ok := settings[f.Key].(string); ok {
					approved, e := expandOverlayDir(p)
					if e == nil && strings.EqualFold(approved, target) {
						allowed = true
					}
				}
			}
		}
	}
	m.operations.Unlock()
	if !allowed {
		return "", errors.New("directory is not approved in module settings")
	}
	if err = os.MkdirAll(target, 0700); err != nil {
		return "", err
	}
	root, err := os.OpenRoot(target)
	if err != nil {
		return "", err
	}
	defer root.Close()
	for n := 0; n < 100; n++ {
		filename := name
		if n > 0 {
			filename = strings.TrimSuffix(name, ext) + fmt.Sprintf("-%d", n+1) + ext
		}
		file, e := root.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if errors.Is(e, os.ErrExist) {
			continue
		}
		if e != nil {
			return "", e
		}
		_, e = file.WriteString(content)
		if e == nil {
			e = file.Sync()
		}
		closeErr := file.Close()
		if e != nil {
			_ = root.Remove(filename)
			return "", e
		}
		if closeErr != nil {
			return "", closeErr
		}
		return filepath.Join(target, filename), nil
	}
	return "", errors.New("too many notes with this name")
}
func (m *Manager) NotifyOverlay(id, title, body string) error {
	m.operations.Lock()
	defer m.operations.Unlock()
	r, err := m.lookup(id)
	if err != nil {
		return err
	}
	if r.manifest.Overlay == nil {
		return errors.New("module has no overlay")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	revision := m.nextLocked(r)
	if m.emit != nil {
		m.emit(Event{ModuleID: id, Revision: revision, Kind: "notify", Notification: &Notification{Level: "info", Title: title, Body: body}})
	}
	return nil
}

// OverlayManifests reads the current catalog without rescanning or restarting modules.
func (m *Manager) OverlayManifests() []Manifest {
	m.operations.Lock()
	defer m.operations.Unlock()
	result := []Manifest{}
	for _, r := range m.records {
		if r.manifest.Overlay != nil {
			result = append(result, clone(r.manifest))
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}
