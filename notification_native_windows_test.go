//go:build windows

package main

import (
	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
	"runtime"
	"testing"
	"unsafe"
)

func TestPassiveNativeShowDoesNotActivateAfterRepeatedHide(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	user := windows.NewLazySystemDLL("user32.dll")
	name, _ := windows.UTF16PtrFromString("STATIC")
	title, _ := windows.UTF16PtrFromString("Rune passive notification test")
	pos := int32(-10000)
	hwnd, _, err := user.NewProc("CreateWindowExW").Call(uintptr(w32.WS_EX_TOOLWINDOW), uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(title)), 0x80000000, uintptr(pos), uintptr(pos), 1, 1, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	defer user.NewProc("DestroyWindow").Call(hwnd)
	w32.SetWindowLongPtr(w32.HWND(hwnd), w32.GWL_EXSTYLE, w32.GetWindowLongPtr(w32.HWND(hwnd), w32.GWL_EXSTYLE)|w32.WS_EX_NOACTIVATE|w32.WS_EX_TRANSPARENT|w32.WS_EX_LAYERED)
	before := w32.GetForegroundWindow()
	for i := 0; i < 3; i++ {
		w32.ShowWindow(w32.HWND(hwnd), w32.SW_SHOW)
		if w32.GetForegroundWindow() != before {
			t.Fatal("NOACTIVATE foreground changed during Wails show")
		}
		w32.ShowWindow(w32.HWND(hwnd), w32.SW_SHOWNOACTIVATE)
		if w32.GetForegroundWindow() != before {
			t.Fatal("passive show changed foreground")
		}
		w32.ShowWindow(w32.HWND(hwnd), w32.SW_HIDE)
	}
}
