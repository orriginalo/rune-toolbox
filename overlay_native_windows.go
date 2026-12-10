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
			style |= w32.WS_EX_TRANSPARENT
		} else {
			style &^= w32.WS_EX_TRANSPARENT
		}
		w32.SetWindowLongPtr(hwnd, w32.GWL_EXSTYLE, style)
		if !w32.SetLayeredWindowAttributes(hwnd, 0, byte(opacity*255), w32.LWA_ALPHA) {
			result = fmt.Errorf("Windows could not change widget opacity")
		}
	})
	return result
}
