package modules

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (m *Manager) InstallationRoot() string { return m.root }
func (m *Manager) InstallDirectory(stage, id string) error {
	data, err := os.ReadFile(filepath.Join(stage, "manifest.json"))
	if err != nil {
		return err
	}
	var manifest Manifest
	if err = json.Unmarshal(data, &manifest); err != nil {
		return err
	}
	if err = validateManifest(&manifest); err != nil {
		return err
	}
	if manifest.ID != id {
		return errors.New("module id changed during build")
	}
	if strings.ContainsAny(manifest.Command, "/\\") {
		if _, err = confinedPath(stage, manifest.Command); err != nil {
			return fmt.Errorf("не найден исполняемый файл модуля %s; нужен собранный архив: %w", manifest.Command, err)
		}
	}
	if manifest.UI != nil && manifest.UI.Type == "static" {
		if _, err = confinedPath(stage, manifest.UI.Entry); err != nil {
			return fmt.Errorf("не найден интерфейс модуля: %w", err)
		}
	}
	if manifest.Overlay != nil && manifest.Overlay.Entry != "" {
		if _, err = confinedPath(stage, manifest.Overlay.Entry); err != nil {
			return fmt.Errorf("не найден виджет модуля: %w", err)
		}
	}
	if manifest.Overlay != nil && manifest.Overlay.FX != "" {
		if _, err = confinedPath(stage, manifest.Overlay.FX); err != nil {
			return fmt.Errorf("не найден FX интерфейс модуля: %w", err)
		}
	}

	m.operations.Lock()
	if m.closed {
		m.operations.Unlock()
		return errors.New("module manager is shutting down")
	}
	target := filepath.Join(m.root, id)
	if _, err = os.Stat(filepath.Join(target, ".git")); err == nil {
		m.operations.Unlock()
		return errors.New("исходный Git-репозиторий не заменяется установщиком; используйте production Toolbox")
	}
	m.mu.Lock()
	r := m.records[id]
	running := r != nil && r.service != nil
	busy := r != nil && r.action != nil
	m.mu.Unlock()
	if busy {
		m.operations.Unlock()
		return errors.New("модуль занят действием")
	}
	if running {
		if err = m.stop(r, true); err != nil {
			m.operations.Unlock()
			return err
		}
	}
	m.closeStaticView(id)
	m.closeStaticView("overlay:" + id)
	m.closeStaticView("fx:" + id)
	old, err := os.MkdirTemp(m.root, ".previous-*")
	if err != nil {
		m.operations.Unlock()
		return err
	}
	os.Remove(old)
	hadOld := false
	if _, err = os.Stat(target); err == nil {
		if err = renameModuleDirectory(target, old); err != nil {
			m.operations.Unlock()
			if running {
				_ = m.StartService(id)
			}
			return err
		}
		hadOld = true
	}
	if err = renameModuleDirectory(stage, target); err != nil {
		if hadOld {
			if rollbackErr := renameModuleDirectory(old, target); rollbackErr != nil {
				err = errors.Join(err, fmt.Errorf("не удалось вернуть прежний модуль из %s: %w", old, rollbackErr))
			}
		}
		m.operations.Unlock()
		if running {
			_ = m.StartService(id)
		}
		return err
	}
	m.operations.Unlock()
	result, err := m.ScanModules()
	if err == nil {
		for _, issue := range result.Issues {
			if len(issue) > len(id) && issue[:len(id)+1] == id+":" {
				err = errors.New(issue)
				break
			}
		}
	}
	if err != nil {
		m.operations.Lock()
		if moveErr := renameModuleDirectory(target, stage); moveErr != nil {
			err = errors.Join(err, fmt.Errorf("не удалось убрать новую версию при откате: %w", moveErr))
		} else if hadOld {
			if rollbackErr := renameModuleDirectory(old, target); rollbackErr != nil {
				err = errors.Join(err, fmt.Errorf("прежняя версия сохранена в %s, но откат не завершён: %w", old, rollbackErr))
			}
		}
		m.operations.Unlock()
		_, _ = m.ScanModules()
	}
	if running {
		startErr := m.StartService(id)
		if err == nil && startErr != nil && hadOld {
			m.operations.Lock()
			if moveErr := renameModuleDirectory(target, stage); moveErr != nil {
				startErr = errors.Join(startErr, fmt.Errorf("не удалось убрать новую версию при откате: %w", moveErr))
			} else if rollbackErr := renameModuleDirectory(old, target); rollbackErr != nil {
				startErr = errors.Join(startErr, fmt.Errorf("прежняя версия сохранена в %s, но откат не завершён: %w", old, rollbackErr))
			}
			m.operations.Unlock()
			_, _ = m.ScanModules()
			_ = m.StartService(id)
		}
		err = errors.Join(err, startErr)
	}
	// Old code is retained in .previous-* for manual rollback; data stays separate.
	return err
}
