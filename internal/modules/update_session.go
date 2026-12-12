package modules

import (
	"fmt"
	"sort"
)

// UpdateSession snapshots the services to resume and refuses to interrupt actions.
func (m *Manager) UpdateSession() ([]string, error) {
	m.operations.Lock()
	defer m.operations.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	var running []string
	for id, r := range m.records {
		if r.action != nil {
			return nil, fmt.Errorf("дождитесь завершения действия модуля %s", r.manifest.Name)
		}
		if r.service != nil {
			running = append(running, id)
		}
	}
	sort.Strings(running)
	return running, nil
}
