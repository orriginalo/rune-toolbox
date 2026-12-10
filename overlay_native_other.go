//go:build !windows

package main

import "github.com/wailsapp/wails/v3/pkg/application"

func overlayAppearance(window *application.WebviewWindow, opacity float64, clickThrough bool) error {
	window.SetIgnoreMouseEvents(clickThrough)
	return nil
}
