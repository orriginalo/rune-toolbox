package modules

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
)

type record struct {
	manifest Manifest
	dir      string
	state    State
	revision uint64
	service  *process
	action   *process
}
type Manager struct {
	operations sync.Mutex
	mu         sync.Mutex
	root       string
	records    map[string]*record
	views      map[string]*staticView
	sequence   uint64
	closed     bool
	emit       func(Event)
}

func New(root string, emit func(Event)) (*Manager, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(absolute, 0700); err != nil {
		return nil, err
	}
	return &Manager{root: absolute, records: map[string]*record{}, views: map[string]*staticView{}, emit: emit}, nil
}

// Mutations are serialized, while output readers use only mu.
func (m *Manager) ScanModules() (ScanResult, error) {
	m.operations.Lock()
	defer m.operations.Unlock()
	if m.closed {
		return ScanResult{}, errors.New("module manager is shutting down")
	}
	if err := os.MkdirAll(m.root, 0700); err != nil {
		return ScanResult{}, err
	}
	entries, err := os.ReadDir(m.root)
	if err != nil {
		return ScanResult{}, err
	}
	result := ScanResult{Directory: m.root, Issues: []string{}, Modules: []Snapshot{}}
	discovered := map[string]bool{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(m.root, entry.Name())
		var manifest Manifest
		data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
		if os.IsNotExist(err) {
			continue
		}
		if err == nil {
			err = json.Unmarshal(data, &manifest)
		}
		if err == nil {
			err = validateManifest(&manifest)
		}
		if err == nil && manifest.ID != entry.Name() {
			err = errors.New("manifest id must match its module directory")
		}
		if err == nil && (manifest.Type == "service" || manifest.Type == "hybrid") {
			manifest.Autostart, err = readAutostart(dir, manifest.Autostart)
		}
		var config map[string]any
		if err == nil {
			config, err = readConfig(dir, manifest)
		}
		if err != nil {
			result.Issues = append(result.Issues, entry.Name()+": "+err.Error())
			// Retain a known module while its files are being edited.
			m.mu.Lock()
			_, exists := m.records[entry.Name()]
			m.mu.Unlock()
			if exists {
				discovered[entry.Name()] = true
			}
			continue
		}
		discovered[manifest.ID] = true
		m.mu.Lock()
		current := m.records[manifest.ID]
		m.mu.Unlock()
		restart := false
		newlyDiscovered := current == nil
		if current != nil {
			m.mu.Lock()
			changed := !reflect.DeepEqual(current.manifest, manifest) || !reflect.DeepEqual(current.state.Settings, config)
			running := current.service != nil
			busy := current.action != nil
			m.mu.Unlock()
			if changed && busy {
				result.Issues = append(result.Issues, manifest.ID+": reload deferred until current action completes")
				continue
			}
			if changed && running {
				if err := m.stop(current, true); err != nil {
					return result, err
				}
				restart = (manifest.Type == "service" || manifest.Type == "hybrid")
			}
		}
		if current != nil && (!reflect.DeepEqual(current.manifest.UI, manifest.UI) || !reflect.DeepEqual(current.manifest.Overlay, manifest.Overlay)) {
			m.closeStaticView(manifest.ID)
			m.closeStaticView("overlay:" + manifest.ID)
		}
		m.mu.Lock()
		if current == nil {
			current = &record{dir: dir, state: State{Status: Status{"idle", "Остановлен"}, Logs: []Log{}}}
			m.records[manifest.ID] = current
		}
		current.manifest = manifest
		current.state.Settings = config
		m.publishStateLocked(current)
		m.mu.Unlock()
		if restart || (newlyDiscovered && manifest.Autostart && (manifest.Type == "service" || manifest.Type == "hybrid")) {
			if err := m.start(current, nil); err != nil {
				result.Issues = append(result.Issues, manifest.ID+": "+err.Error())
			}
		}
	}
	m.mu.Lock()
	removed := []*record{}
	for id, record := range m.records {
		if !discovered[id] {
			removed = append(removed, record)
		}
	}
	m.mu.Unlock()
	for _, record := range removed {
		if err := m.stop(record, false); err != nil {
			return result, err
		}
		m.closeStaticView(record.manifest.ID)
		m.closeStaticView("overlay:" + record.manifest.ID)
		m.mu.Lock()
		delete(m.records, record.manifest.ID)
		m.mu.Unlock()
	}
	m.mu.Lock()
	for _, record := range m.records {
		manifest := clone(record.manifest)
		if manifest.Banner != "" {
			path, err := confinedPath(record.dir, manifest.Banner)
			if err != nil {
				manifest.Banner = ""
			} else {
				data, err := os.ReadFile(path)
				if err != nil || len(data) > 8*1024*1024 {
					manifest.Banner = ""
				} else {
					manifest.Banner = bannerDataURL(path, data)
				}
			}
		}
		result.Modules = append(result.Modules, Snapshot{manifest, clone(record.state), record.revision})
	}
	m.mu.Unlock()
	sort.Slice(result.Modules, func(i, j int) bool { return result.Modules[i].Manifest.Name < result.Modules[j].Manifest.Name })
	return result, nil
}
func (m *Manager) lookup(id string) (*record, error) {
	if m.closed {
		return nil, errors.New("module manager is shutting down")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	record := m.records[id]
	if record == nil {
		return nil, fmt.Errorf("unknown module %q", id)
	}
	return record, nil
}
func (m *Manager) SaveConfig(id string, config map[string]any) error {
	m.operations.Lock()
	defer m.operations.Unlock()
	record, err := m.lookup(id)
	if err != nil {
		return err
	}
	data, err := json.Marshal(config)
	if err != nil {
		return err
	}
	var normalized map[string]any
	if err := json.Unmarshal(data, &normalized); err != nil {
		return err
	}
	if normalized == nil {
		return errors.New("config must be an object")
	}
	for _, field := range record.manifest.SettingsSchema {
		if _, ok := normalized[field.Key]; !ok {
			normalized[field.Key] = clone(field.Default)
		}
		if err := validateValue(field, normalized[field.Key]); err != nil {
			return err
		}
	}
	m.mu.Lock()
	actionBusy := record.action != nil
	restart := record.service != nil
	m.mu.Unlock()
	if actionBusy {
		return errors.New("wait for the current action before saving settings")
	}
	if restart {
		if err := m.stop(record, true); err != nil {
			return err
		}
	}
	if err := writeConfig(record.dir, normalized); err != nil {
		if restart {
			_ = m.start(record, nil)
		}
		return err
	}
	m.mu.Lock()
	record.state.Settings = normalized
	m.publishStateLocked(record)
	m.mu.Unlock()
	if restart {
		return m.start(record, nil)
	}
	return nil
}
func (m *Manager) StartService(id string) error {
	m.operations.Lock()
	defer m.operations.Unlock()
	record, err := m.lookup(id)
	if err != nil {
		return err
	}
	if record.manifest.Type != "service" && record.manifest.Type != "hybrid" {
		return errors.New("utility modules expose actions, not a service")
	}
	return m.start(record, nil)
}
func (m *Manager) StopService(id string) error {
	m.operations.Lock()
	defer m.operations.Unlock()
	record, err := m.lookup(id)
	if err != nil {
		return err
	}
	return m.stop(record, true)
}
func (m *Manager) RunAction(id, actionID string) error {
	m.operations.Lock()
	defer m.operations.Unlock()
	record, err := m.lookup(id)
	if err != nil {
		return err
	}
	for _, action := range record.manifest.Actions {
		if action.ID == actionID {
			return m.start(record, &action)
		}
	}
	return fmt.Errorf("unknown action %q", actionID)
}
func (m *Manager) Shutdown() error {
	m.operations.Lock()
	defer m.operations.Unlock()
	m.closed = true
	for id := range m.views {
		m.closeStaticView(id)
	}
	m.mu.Lock()
	records := make([]*record, 0, len(m.records))
	for _, record := range m.records {
		records = append(records, record)
	}
	m.mu.Unlock()
	var errs []error
	for _, record := range records {
		if err := m.stop(record, false); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
func readConfig(dir string, manifest Manifest) (map[string]any, error) {
	config := map[string]any{}
	data, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if err == nil {
		if err := json.Unmarshal(data, &config); err != nil {
			return nil, err
		}
		if config == nil {
			return nil, errors.New("config must be an object")
		}
	}
	for _, field := range manifest.SettingsSchema {
		if _, exists := config[field.Key]; !exists {
			config[field.Key] = clone(field.Default)
		}
		if err := validateValue(field, config[field.Key]); err != nil {
			return nil, err
		}
	}
	if os.IsNotExist(err) {
		if err := writeConfig(dir, config); err != nil {
			return nil, err
		}
	}
	return config, nil
}
func writeConfig(dir string, config map[string]any) error {
	return writeJSONFile(dir, "config.json", config)
}
func writeJSONFile(dir, target string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if err := file.Chmod(0600); err != nil {
		file.Close()
		return err
	}
	if _, err := file.Write(append(data, '\n')); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(name, filepath.Join(dir, target))
}
func confinedPath(dir, relative string) (string, error) {
	if filepath.IsAbs(relative) {
		return "", errors.New("expected a module-relative path")
	}
	path, err := filepath.EvalSymlinks(filepath.Join(dir, relative))
	if err != nil {
		return "", err
	}
	base, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(base, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("path escapes module directory")
	}
	return path, nil
}

func (m *Manager) ClearLogs(id string) error {
	m.operations.Lock()
	defer m.operations.Unlock()
	record, err := m.lookup(id)
	if err != nil {
		return err
	}
	m.mu.Lock()
	record.state.Logs = []Log{}
	m.publishStateLocked(record)
	m.mu.Unlock()
	return nil
}
