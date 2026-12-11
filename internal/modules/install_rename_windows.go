//go:build windows

package modules

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

// Newly written executables can remain open briefly in Windows file scanners.
// Retry only sharing/access failures; never delete the destination to force a move.
func renameModuleDirectory(from, to string) error {
	deadline := time.Now().Add(5 * time.Second)
	for {
		err := os.Rename(from, to)
		if err == nil {
			return nil
		}
		transient := errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_LOCK_VIOLATION)
		if !transient || !time.Now().Before(deadline) {
			return err
		}
		time.Sleep(150 * time.Millisecond)
	}
}
