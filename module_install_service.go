package main

import (
	"changeme/internal/installer"
	"changeme/internal/notice"
	"changeme/internal/storage"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type InstallSnapshot struct {
	Source         string          `json:"source"`
	ProcessedBytes uint64          `json:"processed_bytes"`
	TotalBytes     uint64          `json:"total_bytes"`
	OperationID    string          `json:"operation_id"`
	Busy           bool            `json:"busy"`
	Phase          string          `json:"phase"`
	Log            string          `json:"log"`
	Error          string          `json:"error"`
	Plan           *installer.Plan `json:"plan"`
}

func (m *ModuleManager) ImportModuleArchive(filename string) error {
	if !strings.EqualFold(filepath.Ext(filename), ".zip") {
		return errors.New("выберите архив модуля в формате ZIP")
	}
	absolute, err := filepath.Abs(filename)
	if err != nil {
		return err
	}
	m.install.mu.Lock()
	if m.install.closed || m.install.state.Busy {
		m.install.mu.Unlock()
		return errors.New("установка уже выполняется")
	}
	old := m.install.state.Plan
	m.install.state = InstallSnapshot{OperationID: m.install.nextID(), Busy: true, Phase: "Распаковка архива", Source: filepath.Base(filename)}
	ctx, cancel := context.WithCancel(context.Background())
	m.install.cancel = cancel
	m.install.work.Add(1)
	m.install.mu.Unlock()
	go func() {
		defer m.install.work.Done()
		defer cancel()
		defer m.publishInstallResult()
		if old != nil {
			os.RemoveAll(old.Directory)
		}
		stage, err := os.MkdirTemp(m.core.InstallationRoot(), ".import-*")
		if err == nil {
			defer os.RemoveAll(stage)
			var imported installer.ArchiveModule
			last := time.Time{}
			imported, err = installer.ExtractArchive(ctx, absolute, stage, m.installLog, func(done, total uint64) {
				if done != total && time.Since(last) < 100*time.Millisecond {
					return
				}
				last = time.Now()
				m.install.mu.Lock()
				m.install.state.ProcessedBytes = done
				m.install.state.TotalBytes = total
				m.install.mu.Unlock()
			})
			if err == nil {
				if err = ctx.Err(); err == nil {
					m.install.mu.Lock()
					m.install.state.Phase = "Подключение модуля"
					m.install.mu.Unlock()
					err = m.core.InstallDirectory(stage, imported.ID)
				}
			}
		}
		m.install.mu.Lock()
		defer m.install.mu.Unlock()
		m.install.state.Busy = false
		if err != nil {
			m.install.state.Error = err.Error()
			m.install.state.Phase = "Импорт не завершён"
		} else {
			m.install.state.Error = ""
			m.install.state.Phase = "Установлен"
		}
	}()
	return nil
}

func (m *ModuleManager) acceptArchiveDrop(files []string) {
	var err error
	if len(files) != 1 {
		err = errors.New("перетащите один ZIP-архив модуля")
	} else {
		err = m.ImportModuleArchive(files[0])
	}
	if err != nil {
		m.install.mu.Lock()
		defer m.install.mu.Unlock()
		m.install.state.Error = err.Error()
	}
}

type moduleInstall struct {
	sequence uint64
	mu       sync.Mutex
	work     sync.WaitGroup
	closed   bool
	state    InstallSnapshot
	cancel   context.CancelFunc
}

func (i *moduleInstall) nextID() string { i.sequence++; return strconv.FormatUint(i.sequence, 10) }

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
	m.install.state = InstallSnapshot{OperationID: m.install.nextID(), Busy: true, Phase: "Проверка репозитория", Source: repository}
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
			m.install.state.Error = ""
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
	m.install.state.ProcessedBytes = 0
	m.install.state.TotalBytes = 0
	m.install.state.Error = ""
	m.install.state.Phase = "Сборка и установка"
	m.install.state.OperationID = m.install.nextID()
	ctx, cancel := context.WithCancel(context.Background())
	m.install.cancel = cancel
	m.install.work.Add(1)
	m.install.mu.Unlock()
	go func() {
		defer m.install.work.Done()
		defer cancel()
		defer m.publishInstallResult()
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
			m.install.state.Error = ""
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

func (m *ModuleManager) publishInstallResult() {
	if m.notices == nil {
		return
	}
	s := m.GetModuleInstall()
	n := notice.Item{ID: "system:install:" + s.OperationID, ModuleName: "Система", Icon: "package", Title: "Модуль установлен", Body: s.Source, Level: "success"}
	if s.Error != "" {
		n.Title = "Не удалось установить модуль"
		n.Body = s.Error
		n.Level = "error"
	} else if s.Phase != "Установлен" {
		return
	}
	m.notices.publish(n)
}
