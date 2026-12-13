package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"

	"changeme/internal/modules"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// ModuleManager is the desktop API exposed to Vue through generated bindings.
type ModuleManager struct {
	orderMu sync.Mutex
	install moduleInstall
	overlay *OverlayService
	notices *NotificationCenter
	core    *modules.Manager
	app     *application.App
	window  *application.WebviewWindow
}

func (m *ModuleManager) ServiceStartup(context.Context, application.ServiceOptions) error {
	_, err := m.core.ScanModules()
	if err != nil {
		return err
	}
	for _, id := range strings.Split(os.Getenv("RUNE_RESUME_MODULES"), ",") {
		if id = strings.TrimSpace(id); id != "" {
			if err = m.core.StartService(id); err != nil {
				return err
			}
		}
	}
	return nil
}
func (m *ModuleManager) ServiceShutdown() error {
	m.install.mu.Lock()
	m.install.closed = true
	if m.install.cancel != nil {
		m.install.cancel()
	}
	m.install.mu.Unlock()
	m.install.work.Wait()
	return m.core.Shutdown()
}
func (m *ModuleManager) ScanModules() (modules.ScanResult, error) { return m.core.ScanModules() }
func (m *ModuleManager) SaveConfig(moduleID string, configMap map[string]any) error {
	return m.core.SaveConfig(moduleID, configMap)
}
func (m *ModuleManager) StartService(moduleID string) error { return m.core.StartService(moduleID) }
func (m *ModuleManager) StopService(moduleID string) error  { return m.core.StopService(moduleID) }
func (m *ModuleManager) RunAction(moduleID, actionID string) error {
	return m.core.RunAction(moduleID, actionID)
}
func (m *ModuleManager) PickPath(mode string) (string, error) {
	if mode != "file" && mode != "dir" {
		return "", fmt.Errorf("unknown picker mode %q", mode)
	}
	title := "Выбрать файл"
	if mode == "dir" {
		title = "Выбрать папку"
	}
	dialog := m.app.Dialog.OpenFile().
		SetTitle(title).
		CanChooseDirectories(mode == "dir").
		CanChooseFiles(mode == "file").
		AttachToWindow(m.window)
	return dialog.PromptForSingleSelection()
}

func (m *ModuleManager) ClearLogs(moduleID string) error { return m.core.ClearLogs(moduleID) }

func (m *ModuleManager) GetModuleView(ctx context.Context, moduleID string) (modules.ViewInfo, error) {
	return m.core.GetModuleView(ctx, moduleID)
}

func (m *ModuleManager) SetAutostart(moduleID string, enabled bool) error {
	return m.core.SetAutostart(moduleID, enabled)
}
