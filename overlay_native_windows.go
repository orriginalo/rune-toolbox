//go:build windows

package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

func overlayAppearance(window *application.WebviewWindow, opacity float64, clickThrough bool) error {
	var result error
	application.InvokeSync(func() {
		hwnd := w32.HWND(uintptr(window.NativeWindow()))
		if hwnd == 0 {
			return
		}
		style := w32.GetWindowLongPtr(hwnd, w32.GWL_EXSTYLE) | w32.WS_EX_LAYERED
		if clickThrough {
			style |= w32.WS_EX_TRANSPARENT | w32.WS_EX_NOACTIVATE
		} else {
			style &^= w32.WS_EX_TRANSPARENT | w32.WS_EX_NOACTIVATE
		}
		w32.SetWindowLongPtr(hwnd, w32.GWL_EXSTYLE, style)
		if !w32.SetLayeredWindowAttributes(hwnd, 0, byte(opacity*255), w32.LWA_ALPHA) {
			result = fmt.Errorf("Windows could not change widget opacity")
		}
	})
	return result
}

func overlayCaptureFocus() uintptr { return uintptr(w32.GetForegroundWindow()) }
func overlayRestoreFocus(window *application.WebviewWindow, target uintptr) {
	if target == 0 {
		return
	}
	application.InvokeSync(func() {
		if w32.GetForegroundWindow() == w32.HWND(uintptr(window.NativeWindow())) {
			w32.SetForegroundWindow(w32.HWND(target))
		}
	})
}
func overlayMonitor(app *application.App) *application.Screen {
	if info := w32.GetMonitorInfoForWindow(w32.GetForegroundWindow()); info != nil {
		for _, screen := range app.Screen.GetAll() {
			b := screen.PhysicalBounds
			if b.X == int(info.RcMonitor.Left) && b.Y == int(info.RcMonitor.Top) {
				return screen
			}
		}
	}
	if x, y, ok := w32.GetCursorPos(); ok {
		for _, screen := range app.Screen.GetAll() {
			b := screen.PhysicalBounds
			if x >= b.X && x < b.X+b.Width && y >= b.Y && y < b.Y+b.Height {
				return screen
			}
		}
	}
	return app.Screen.GetPrimary()
}
