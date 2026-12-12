//go:build !windows

package main

import "github.com/wailsapp/wails/v3/pkg/application"

func overlayAppearance(window *application.WebviewWindow, clickThrough bool) error {
	window.SetIgnoreMouseEvents(clickThrough)
	return nil
}
func overlayCaptureFocus() uintptr                                { return 0 }
func overlayShowPassive(window *application.WebviewWindow)        { window.Show() }
func overlayRestoreFocus(_ *application.WebviewWindow, _ uintptr) {}
func overlayMonitor(app *application.App) *application.Screen     { return app.Screen.GetPrimary() }
