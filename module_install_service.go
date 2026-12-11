package main

import (
	"changeme/internal/installer"
	"changeme/internal/storage"
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type InstallSnapshot struct {
	Busy  bool            `json:"busy"`
	Phase string          `json:"phase"`
	Log   string          `json:"log"`
	Error string          `json:"error"`
	Plan  *installer.Plan `json:"plan"`
}
type moduleInstall struct {
	mu     sync.Mutex
	work   sync.WaitGroup
	closed bool
	state  InstallSnapshot
	cancel context.CancelFunc
}

func (m *ModuleManager) GetModuleInstall() InstallSnapshot {
	m.install.mu.Lock()
	defer m.install.mu.Unlock()
	return m.install.state
}
func (m *ModuleManager) installLog(line string) {
	m.install.mu.Lock()
	defer m.install.mu.Unlock()
	m.install.state.Log += line + "\n"
	if len(m.install.state.Log) > 128<<10 {
		m.install.state.Log = m.install.state.Log[len(m.install.state.Log)-(128<<10):]
	}
}
func (m *ModuleManager) PrepareModuleInstall(repository string) error {
	m.install.mu.Lock()
	if m.install.closed || m.install.state.Busy {
		m.install.mu.Unlock()
		return errors.New("установка уже выполняется")
	}
	old := m.install.state.Plan
	m.install.state = InstallSnapshot{Busy: true, Phase: "Проверка репозитория"}
	ctx, cancel := context.WithCancel(context.Background())
	m.install.cancel = cancel
	m.install.work.Add(1)
	m.install.mu.Unlock()
	go func() {
		defer m.install.work.Done()
		defer cancel()
		if old != nil {
			os.RemoveAll(old.Directory)
		}
		layout, err := storage.Open()
		var plan *installer.Plan
		if err == nil {
			plan, err = installer.Prepare(ctx, filepath.Join(layout.Root, "cache", "builds"), repository, m.installLog)
		}
		m.install.mu.Lock()
		defer m.install.mu.Unlock()
		m.install.state.Busy = false
		m.install.state.Plan = plan
		if err != nil {
			m.install.state.Error = err.Error()
			m.install.state.Phase = "Проверка не завершена"
		} else {
			m.install.state.Phase = "Готов к установке"
		}
	}()
	return nil
}
func (m *ModuleManager) InstallPreparedModule() error {
	m.install.mu.Lock()
	plan := m.install.state.Plan
	if m.install.closed || m.install.state.Busy || plan == nil {
		m.install.mu.Unlock()
		return errors.New("сначала проверьте репозиторий")
	}
	m.install.state.Busy = true
	m.install.state.Error = ""
	m.install.state.Phase = "Сборка и установка"
	ctx, cancel := context.WithCancel(context.Background())
	m.install.cancel = cancel
	m.install.work.Add(1)
	m.install.mu.Unlock()
	go func() {
		defer m.install.work.Done()
		defer cancel()
		stage, err := os.MkdirTemp(m.core.InstallationRoot(), ".install-*")
		if err == nil {
			defer os.RemoveAll(stage)
			err = installer.Build(ctx, plan, stage, m.installLog)
			if err == nil {
				err = m.core.InstallDirectory(stage, plan.ID)
			}
		}
		m.install.mu.Lock()
		defer m.install.mu.Unlock()
		m.install.state.Busy = false
		if err != nil {
			m.install.state.Error = err.Error()
			m.install.state.Phase = "Установка не завершена"
		} else {
			m.install.state.Phase = "Установлен"
			os.RemoveAll(plan.Directory)
			m.install.state.Plan = nil
		}
	}()
	return nil
}
func (m *ModuleManager) CancelModuleInstall() {
	m.install.mu.Lock()
	defer m.install.mu.Unlock()
	if m.install.cancel != nil {
		m.install.cancel()
	}
}
