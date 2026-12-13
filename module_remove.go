package main

import (
	state "changeme/internal/overlay"
	"errors"
	"strings"
)

func (m *ModuleManager) RemoveModule(id string) error {
	m.install.mu.Lock()
	defer m.install.mu.Unlock()
	if m.install.closed || m.install.state.Busy {
		return errors.New("дождитесь завершения установки модулей")
	}
	if err := m.core.RemoveModule(id); err != nil {
		return err
	}
	if m.overlay != nil {
		m.overlay.fx.Remove(id)
		m.overlay.mu.Lock()
		for key, timer := range m.overlay.timers {
			if strings.HasPrefix(key, id+":") {
				timer.Stop()
				delete(m.overlay.timers, key)
			}
		}
		m.overlay.mu.Unlock()
		if err := m.overlay.store.Update(func(s *state.State) error {
			for key, a := range s.Alarms {
				if a.ModuleID == id {
					delete(s.Alarms, key)
				}
			}
			return nil
		}); err != nil && m.app != nil {
			m.app.Logger.Warn("Remove module alarms", "error", err)
		}
		if err := m.overlay.RefreshWidgets(); err != nil && m.app != nil {
			m.app.Logger.Warn("Refresh overlay after removal", "error", err)
		}
		m.overlay.wakeFX()
	}
	if m.app != nil {
		m.app.Event.Emit("modules:changed")
	}
	return nil
}
