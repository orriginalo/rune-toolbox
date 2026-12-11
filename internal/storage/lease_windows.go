//go:build windows

package storage

import (
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
)

// Shared leases allow development and production, but block recovery replacement.
func (l Layout) Lease(exclusive ...bool) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(l.Root, ".host.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	flags := uint32(windows.LOCKFILE_FAIL_IMMEDIATELY)
	if len(exclusive) > 0 && exclusive[0] {
		flags |= windows.LOCKFILE_EXCLUSIVE_LOCK
	}
	err = windows.LockFileEx(windows.Handle(f.Fd()), flags, 0, 1, 0, &windows.Overlapped{})
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
