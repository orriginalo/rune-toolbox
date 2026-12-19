//go:build windows

package main

import (
	"errors"
	"os"
	"unicode/utf16"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	hubRunKey   = `Software\Microsoft\Windows\CurrentVersion\Run`
	hubRunValue = "Rune Toolbox"
)

func (m *ModuleManager) GetHubAutostart() (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, hubRunKey, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer key.Close()
	_, _, err = key.GetStringValue(hubRunValue)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (m *ModuleManager) SetHubAutostart(enabled bool) error {
	if !enabled {
		key, err := registry.OpenKey(registry.CURRENT_USER, hubRunKey, registry.SET_VALUE|registry.WOW64_64KEY)
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer key.Close()
		err = key.DeleteValue(hubRunValue)
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}

	exe, err := recoveryExecutable()
	if err != nil {
		return err
	}
	info, err := os.Stat(exe)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("Сначала установите Rune Toolbox")
	}
	command := windows.ComposeCommandLine([]string{exe, startInTrayFlag})
	if len(utf16.Encode([]rune(command))) > 260 {
		return errors.New("Путь к Rune Toolbox слишком длинный для автозапуска")
	}
	key, _, err := registry.CreateKey(registry.CURRENT_USER, hubRunKey, registry.SET_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetStringValue(hubRunValue, command)
}
