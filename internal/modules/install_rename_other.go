//go:build !windows

package modules

import "os"

func renameModuleDirectory(from, to string) error { return os.Rename(from, to) }
