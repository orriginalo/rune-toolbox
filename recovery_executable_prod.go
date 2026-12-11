//go:build production

package main

import "os"

func recoveryExecutable() (string, error) { return os.Executable() }
