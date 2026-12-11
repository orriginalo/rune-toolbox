//go:build !windows

package installer

import "os/exec"

func hide(*exec.Cmd) {}
