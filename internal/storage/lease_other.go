//go:build !windows

package storage

import (
	"os"
	"path/filepath"
	"syscall"
)

func (l Layout) Lease(exclusive ...bool) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(l.Root, ".host.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	flags := syscall.LOCK_SH | syscall.LOCK_NB
	if len(exclusive) > 0 && exclusive[0] {
		flags = syscall.LOCK_EX | syscall.LOCK_NB
	}
	err = syscall.Flock(int(f.Fd()), flags)
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
