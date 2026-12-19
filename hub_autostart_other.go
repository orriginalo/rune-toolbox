//go:build !windows

package main

import "errors"

func (m *ModuleManager) GetHubAutostart() (bool, error) {
	return false, errors.New("Автозапуск доступен только в Windows")
}

func (m *ModuleManager) SetHubAutostart(bool) error {
	return errors.New("Автозапуск доступен только в Windows")
}
