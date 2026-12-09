//go:build !windows

package modules

import (
	"errors"
	"os/exec"
	"sync"
	"syscall"
)

type processTree struct {
	mu  sync.Mutex
	pid int
}

func newProcessTree(cmd *exec.Cmd) (*processTree, error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return &processTree{}, nil
}
func (tree *processTree) attach(cmd *exec.Cmd) error { tree.pid = cmd.Process.Pid; return nil }
func (tree *processTree) terminate(cmd *exec.Cmd) error {
	err := syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}
func (tree *processTree) kill() error {
	tree.mu.Lock()
	defer tree.mu.Unlock()
	if tree.pid == 0 {
		return nil
	}
	err := syscall.Kill(-tree.pid, syscall.SIGKILL)
	tree.pid = 0
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}
