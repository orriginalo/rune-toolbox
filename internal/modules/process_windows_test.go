//go:build windows

package modules

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func readPID(t *testing.T, path string) int {
	t.Helper()
	var pid int
	waitFor(t, func() bool {
		data, _ := os.ReadFile(path)
		pid, _ = strconv.Atoi(strings.TrimSpace(string(data)))
		return pid > 0
	})
	return pid
}
func exited(pid int) bool {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return true
	}
	defer windows.CloseHandle(handle)
	var code uint32
	return windows.GetExitCodeProcess(handle, &code) == nil && code != 259
}
func TestWindowsProcessTreeCleanup(t *testing.T) {
	manager, dir, _, _ := fixture(t, "service")
	if err := manager.StartService("fixture"); err != nil {
		t.Fatal(err)
	}
	child := readPID(t, filepath.Join(dir, "child.pid"))
	parent := readPID(t, filepath.Join(dir, "parent.pid"))
	if err := manager.StopService("fixture"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return exited(child) && exited(parent) })
	_ = os.Remove(filepath.Join(dir, "child.pid"))
	_ = os.Remove(filepath.Join(dir, "parent.pid"))
	if err := manager.StartService("fixture"); err != nil {
		t.Fatal(err)
	}
	child = readPID(t, filepath.Join(dir, "child.pid"))
	parent = readPID(t, filepath.Join(dir, "parent.pid"))
	if err := manager.Shutdown(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return exited(child) && exited(parent) })
}
