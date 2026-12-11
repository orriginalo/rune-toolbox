//go:build windows

package main

import (
	"math"
	"unsafe"

	"golang.org/x/sys/windows"
)

var dropShell = windows.NewLazySystemDLL("shell32.dll")
var dropAccept = dropShell.NewProc("DragAcceptFiles")
var dropQueryFile = dropShell.NewProc("DragQueryFileW")
var dropQueryPoint = dropShell.NewProc("DragQueryPoint")
var dropFinish = dropShell.NewProc("DragFinish")
var dropDPI = windows.NewLazySystemDLL("user32.dll").NewProc("GetDpiForWindow")

// Composition-hosted windows need an explicit shell file receiver.
// Accept shell HDROP messages and route them through Wails' existing DOM hit-test.
func (m *ModuleManager) enableShellDrop() {
	m.registerExplorerDrop()
	if m.window != nil {
		hwnd := uintptr(m.window.NativeWindow())
		if hwnd != 0 {
			dropAccept.Call(hwnd, 1)
		}
	}
}
func (m *ModuleManager) interceptShellDrop(hwnd uintptr, msg uint32, wParam, lParam uintptr) (uintptr, bool) {
	if msg != 0x0233 || m.window == nil || hwnd != uintptr(m.window.NativeWindow()) {
		return 0, false
	}
	defer dropFinish.Call(wParam)
	var point struct{ X, Y int32 }
	client, _, _ := dropQueryPoint.Call(wParam, uintptr(unsafe.Pointer(&point)))
	if client == 0 {
		return 0, true
	}
	files := shellDropFiles(wParam)
	dpi, _, _ := dropDPI.Call(hwnd)
	if dpi == 0 {
		dpi = 96
	}
	x, y := dropCSSPoint(point.X, point.Y, uint32(dpi))
	m.window.InitiateFrontendDropProcessing(files, x, y)
	return 0, true
}
func dropCSSPoint(x, y int32, dpi uint32) (int, int) {
	if dpi == 0 {
		dpi = 96
	}
	scale := 96 / float64(dpi)
	return int(math.Round(float64(x) * scale)), int(math.Round(float64(y) * scale))
}

func shellDropFiles(handle uintptr) []string {
	count, _, _ := dropQueryFile.Call(handle, 0xffffffff, 0, 0)
	if count == 0 {
		return nil
	}
	files := make([]string, 0, min(count, 128))
	if count > 128 {
		files = []string{"", ""}
	} else {
		for index := uintptr(0); index < count; index++ {
			length, _, _ := dropQueryFile.Call(handle, index, 0, 0)
			if length == 0 || length > 32768 {
				continue
			}
			buffer := make([]uint16, length+1)
			n, _, _ := dropQueryFile.Call(handle, index, uintptr(unsafe.Pointer(&buffer[0])), length+1)
			if n != 0 {
				files = append(files, windows.UTF16ToString(buffer))
			}
		}
	}
	return files
}
