package modules

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type process struct {
	cmd            *exec.Cmd
	tree           *processTree
	done           chan struct{}
	stopping       bool
	statusReceived bool
}

func (m *Manager) start(record *record, action *Action, payload ...string) error {
	m.mu.Lock()
	if action == nil && record.service != nil {
		m.mu.Unlock()
		return nil
	}
	if action != nil && record.action != nil {
		m.mu.Unlock()
		return errors.New("an action is already running")
	}
	settings := clone(record.state.Settings)
	m.mu.Unlock()
	command := record.manifest.Command
	if strings.ContainsAny(command, "/\\") || fileExists(filepath.Join(record.dir, command)) {
		var err error
		command, err = confinedPath(record.dir, command)
		if err != nil {
			return err
		}
	}
	args := append([]string{}, record.manifest.DefaultArgs...)
	if action != nil {
		args = append(args, action.Args...)
	}
	cmd := exec.Command(command, args...)
	cmd.Dir = record.dir
	configPath := filepath.Join(record.dataDirectory(), "config.json")
	if err := writeConfig(record.dataDirectory(), settings); err != nil {
		return err
	}
	cmd.Env = append(moduleEnvironment(os.Environ(), record.dir, configPath), "TOOLBOX_DATA_DIR="+record.dataDirectory())
	if len(payload) > 0 {
		cmd.Env = append(cmd.Env, "TOOLBOX_PAYLOAD="+payload[0])
	}
	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		return err
	}
	stderrR, stderrW, err := os.Pipe()
	if err != nil {
		stdoutR.Close()
		stdoutW.Close()
		return err
	}
	cmd.Stdout, cmd.Stderr = stdoutW, stderrW
	tree, err := newProcessTree(cmd)
	if err != nil {
		stdoutR.Close()
		stdoutW.Close()
		stderrR.Close()
		stderrW.Close()
		return err
	}
	run := &process{cmd: cmd, tree: tree, done: make(chan struct{})}
	err = cmd.Start()
	stdoutW.Close()
	stderrW.Close()
	if err == nil {
		err = tree.attach(cmd)
	}
	if err != nil {
		_ = tree.kill()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
		stdoutR.Close()
		stderrR.Close()
		m.mu.Lock()
		record.state.Status = Status{"err", "Ошибка запуска"}
		m.logLocked(record, "ERROR", "Запуск: "+err.Error())
		m.publishStateLocked(record)
		m.mu.Unlock()
		return err
	}
	m.mu.Lock()
	if action == nil {
		record.service = run
		record.state.Running = true
		record.state.Status = Status{"ok", "Работает"}
		if ui := record.manifest.UI; ui != nil && ui.Type != "static" {
			record.state.Status = Status{"warn", "Запускается"}
		}
	} else {
		record.action = run
		record.state.ActionRunning = true
		record.state.Progress = &Progress{Message: action.Label, Running: true}
		record.state.Status = Status{"warn", "Выполняется"}
	}
	m.publishStateLocked(record)
	m.mu.Unlock()
	var readers sync.WaitGroup
	readers.Add(2)
	go m.readOutput(record, run, stdoutR, false, &readers)
	go m.readOutput(record, run, stderrR, true, &readers)
	go func() {
		err := cmd.Wait()
		_ = tree.kill()
		readers.Wait()
		m.mu.Lock()
		if action == nil {
			record.service = nil
			record.state.Running = false
		} else {
			record.action = nil
			record.state.ActionRunning = false
		}
		if record.state.Progress != nil && (action != nil || record.action == nil) {
			record.state.Progress.Running = false
		}
		switch {
		case run.stopping:
			if record.service != nil {
				record.state.Status = Status{"ok", "Работает"}
			} else {
				record.state.Status = Status{"idle", "Остановлен"}
			}
		case err != nil:
			if !run.statusReceived || record.state.Status.State != "err" {
				record.state.Status = Status{"err", "Ошибка выполнения"}
			}
			if record.state.Progress != nil {
				record.state.Progress.Message = "Ошибка выполнения: " + err.Error()
			}
			m.logLocked(record, "ERROR", err.Error())
		case action == nil && (!run.statusReceived || record.state.Status.State != "err"):
			record.state.Status = Status{"idle", "Остановлен"}
		case !run.statusReceived:
			if record.service != nil {
				record.state.Status = Status{"ok", "Работает"}
			} else {
				record.state.Status = Status{"ok", "Завершено"}
			}
		}
		m.publishStateLocked(record)
		m.mu.Unlock()
		close(run.done)
	}()
	return nil
}
func (m *Manager) readOutput(record *record, run *process, stream *os.File, stderr bool, readers *sync.WaitGroup) {
	defer readers.Done()
	defer stream.Close()
	reader := bufio.NewReaderSize(stream, 64*1024)
	const maximumLine = 4 * 1024 * 1024
	var line strings.Builder
	truncated := false
	for {
		fragment, err := reader.ReadSlice('\n')
		available := maximumLine - line.Len()
		if len(fragment) > available {
			line.Write(fragment[:available])
			truncated = true
		} else {
			line.Write(fragment)
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if line.Len() > 0 {
			text := strings.TrimSuffix(strings.TrimSuffix(line.String(), "\n"), "\r")
			if truncated {
				m.mu.Lock()
				m.logLocked(record, "WARN", "Output line exceeded 4 MiB and was truncated")
				m.logLocked(record, "INFO", text)
				m.mu.Unlock()
			} else {
				m.consume(record, run, text, stderr)
			}
		}
		line.Reset()
		truncated = false
		if err != nil {
			if !errors.Is(err, io.EOF) && !errors.Is(err, os.ErrClosed) {
				m.mu.Lock()
				m.logLocked(record, "ERROR", "Чтение вывода: "+err.Error())
				m.mu.Unlock()
			}
			return
		}
	}
}
func (m *Manager) stop(record *record, serviceOnly bool) error {
	m.mu.Lock()
	runs := []*process{}
	if record.service != nil {
		record.service.stopping = true
		runs = append(runs, record.service)
	}
	if !serviceOnly && record.action != nil {
		record.action.stopping = true
		runs = append(runs, record.action)
	}
	m.mu.Unlock()
	for _, run := range runs {
		_ = run.tree.terminate(run.cmd)
	}
	var errs []error
	for _, run := range runs {
		select {
		case <-run.done:
		case <-time.After(2 * time.Second):
			if err := run.tree.kill(); err != nil {
				errs = append(errs, fmt.Errorf("terminate module tree: %w", err))
			}
			select {
			case <-run.done:
			case <-time.After(3 * time.Second):
				errs = append(errs, errors.New("module did not stop"))
			}
		}
	}
	return errors.Join(errs...)
}
func fileExists(path string) bool { info, err := os.Stat(path); return err == nil && !info.IsDir() }
func moduleEnvironment(base []string, dir, config string) []string {
	result := make([]string, 0, len(base)+2)
	for _, item := range base {
		key, _, _ := strings.Cut(item, "=")
		if !strings.EqualFold(key, "TOOLBOX_CONFIG") && !strings.EqualFold(key, "TOOLBOX_MODULE_DIR") && !strings.EqualFold(key, "TOOLBOX_DATA_DIR") && !strings.EqualFold(key, "TOOLBOX_PAYLOAD") {
			result = append(result, item)
		}
	}
	return append(result, "TOOLBOX_CONFIG="+config, "TOOLBOX_MODULE_DIR="+dir)
}
