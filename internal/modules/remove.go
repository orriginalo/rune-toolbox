package modules

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// WasUninstalled prevents bundled/legacy bootstrap from resurrecting an explicit removal.
func WasUninstalled(root, id string) bool {
	if !validID.MatchString(id) {
		return false
	}
	info, err := os.Stat(filepath.Join(root, ".uninstalled", id))
	return err == nil && info.IsDir()
}

// RemoveModule retires runtime files outside the active catalog, preserving shared data.
// Retired code remains under .uninstalled/<id>/ for manual recovery, like installer .previous-*.
func (m *Manager) RemoveModule(id string) error {
	m.operations.Lock()
	defer m.operations.Unlock()
	if m.closed {
		return errors.New("module manager is shutting down")
	}
	if !validID.MatchString(id) {
		return errors.New("недопустимый ID модуля")
	}
	m.mu.Lock()
	r := m.records[id]
	busy := r != nil && r.action != nil
	m.mu.Unlock()
	if r == nil {
		return errors.New("модуль не найден")
	}
	if busy {
		return errors.New("дождитесь завершения действия модуля")
	}
	target := filepath.Join(m.root, id)
	if filepath.Clean(r.dir) != target {
		return errors.New("модуль находится вне каталога установки")
	}
	info, err := os.Lstat(target)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("нельзя удалить модуль через символическую ссылку")
	}
	if _, err = os.Stat(filepath.Join(target, ".git")); err == nil {
		return errors.New("нельзя удалить исходный Git-репозиторий через Toolbox")
	}
	retired := filepath.Join(m.root, ".uninstalled", id)
	if err = os.MkdirAll(retired, 0700); err != nil {
		return err
	}
	resolvedRoot, err := filepath.EvalSymlinks(m.root)
	if err != nil {
		return err
	}
	resolvedRetired, err := filepath.EvalSymlinks(retired)
	if err != nil {
		return err
	}
	relative, err := filepath.Rel(resolvedRoot, resolvedRetired)
	if err != nil || filepath.IsAbs(relative) || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return errors.New("каталог удаления находится вне папки модулей")
	}
	if err = m.stop(r, false); err != nil {
		return err
	}
	m.closeStaticView(id)
	m.closeStaticView("overlay:" + id)
	m.closeStaticView("fx:" + id)
	stage, err := os.MkdirTemp(retired, "runtime-*")
	if err != nil {
		return err
	}
	if err = os.Remove(stage); err != nil {
		return err
	}
	if err = renameModuleDirectory(target, stage); err != nil {
		return fmt.Errorf("не удалось удалить модуль: %w", err)
	}
	m.mu.Lock()
	delete(m.records, id)
	m.mu.Unlock()
	return nil
}
