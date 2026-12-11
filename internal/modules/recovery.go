package modules

import (
	"changeme/internal/storage"
	"errors"
	"path/filepath"
)

// SnapshotData pauses managed writers (especially SQLite), copies a consistent
// module data tree, then restores precisely the services that were running.
func (m *Manager) SnapshotData(destination string) (result error) {
	m.operations.Lock()
	defer m.operations.Unlock()
	if m.dataRoot == "" {
		return errors.New("shared storage is unavailable")
	}
	m.mu.Lock()
	var running []*record
	for _, r := range m.records {
		if r.action != nil {
			m.mu.Unlock()
			return errors.New("дождитесь завершения действий модулей")
		}
		if r.service != nil && r.manifest.ID != "rune-backup" {
			running = append(running, r)
		}
	}
	m.mu.Unlock()
	stopped := []*record{}
	defer func() {
		for _, r := range stopped {
			result = errors.Join(result, m.start(r, nil))
		}
	}()
	for _, r := range running {
		if err := m.stop(r, true); err != nil {
			return err
		}
		stopped = append(stopped, r)
	}
	return storage.CopyDataSnapshot(m.dataRoot, filepath.Clean(destination))
}
