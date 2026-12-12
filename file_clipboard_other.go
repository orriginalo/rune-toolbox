//go:build !windows

package main

import "fmt"

func copyFileToClipboard(_ uintptr, _ string) error {
	return fmt.Errorf("копирование файлов в буфер обмена пока поддерживается только в Windows")
}
