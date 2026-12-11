//go:build windows

package installer

import (
	"os/exec"
	"strconv"
	"syscall"
)

func hide(c *exec.Cmd) {
	c.Cancel = func() error {
		kill := exec.Command("taskkill.exe", "/PID", strconv.Itoa(c.Process.Pid), "/T", "/F")
		kill.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		return kill.Run()
	}
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
