//go:build windows

package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/w32"
	"unsafe"
)

func overlayAppearance(window *application.WebviewWindow, clickThrough bool) error {
	var result error
	application.InvokeSync(func() {
		hwnd := w32.HWND(uintptr(window.NativeWindow()))
		if hwnd == 0 {
			return
		}
		// DWM's show/hide transition composites the entire transparent window
		// before the web content, producing a bright fullscreen veil on hotkey.
		// The HUD should appear immediately; do not change system-wide animations.
		disabled := w32.BOOL(1)
		if hr := w32.DwmSetWindowAttribute(hwnd, w32.DWMWA_TRANSITIONS_FORCEDISABLED, unsafe.Pointer(&disabled), unsafe.Sizeof(disabled)); hr < 0 {
			result = fmt.Errorf("disable HUD window transition: HRESULT 0x%08x", uint32(hr))
		}
		previous := w32.GetWindowLongPtr(hwnd, w32.GWL_EXSTYLE)
		style := previous | w32.WS_EX_LAYERED
		if clickThrough {
			style |= w32.WS_EX_TRANSPARENT | w32.WS_EX_NOACTIVATE
		} else {
			style &^= w32.WS_EX_TRANSPARENT | w32.WS_EX_NOACTIVATE
		}
		if style != previous {
			w32.SetWindowLongPtr(hwnd, w32.GWL_EXSTYLE, style)
		}
		// Per-widget opacity is CSS. Initialise native alpha once; repeatedly
		// resetting it on every state event invalidates the composition surface.
		if previous&w32.WS_EX_LAYERED == 0 && !w32.SetLayeredWindowAttributes(hwnd, 0, 255, w32.LWA_ALPHA) {
			result = fmt.Errorf("Windows could not change widget opacity")
		}
	})
	return result
}

func overlayCaptureFocus() uintptr { return uintptr(w32.GetForegroundWindow()) }
func overlayShowPassive(window *application.WebviewWindow) {
	application.InvokeSync(func() {
		// NOACTIVATE is set by overlayAppearance. Wails.Show also restores the
		// WebView2 controller; a bare ShowWindow leaves it hidden after Hide().
		window.Show()
		w32.ShowWindow(w32.HWND(uintptr(window.NativeWindow())), w32.SW_SHOWNOACTIVATE)
	})
}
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
