package main

import (
	"embed"
	"log"

	"changeme/internal/modules"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	application.RegisterEvent[modules.Event]("module:event")
}

func main() {
	root, err := moduleRoot()
	if err != nil {
		log.Fatal(err)
	}
	if err = installBundledModules(root); err != nil {
		log.Fatal(err)
	}
	manager := &ModuleManager{}
	manager.core, err = modules.New(root, func(event modules.Event) {
		manager.app.Event.Emit("module:event", event)
	})
	if err != nil {
		log.Fatal(err)
	}

	overlay, err := newOverlayService(manager.core)
	if err != nil {
		log.Fatal(err)
	}
	notifier := notifications.New()
	app := application.New(application.Options{
		Name:        "Rune Toolbox",
		Description: "Personal module toolbox",
		Services:    []application.Service{application.NewService(manager), application.NewService(notifier), application.NewService(overlay)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
	})
	manager.app = app
	overlay.app = app
	overlay.notify = notifier
	overlay.createMain()
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Rune Toolbox",
		Name:  "main",
		Width: 960, Height: 640,
		MinWidth: 760, MinHeight: 520,
		Frameless: true,
		// Let Windows hit-test the full resize border, including over embedded module UIs.
		Windows:          application.WindowsWindow{WebView2CompositionHosting: true},
		BackgroundColour: application.NewRGB(14, 14, 17),
		URL:              "/",
	})
	manager.window = window
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		event.Cancel()
		window.Hide()
	})
	show := func() {
		window.Show()
		window.Restore()
		window.Focus()
	}
	tray := app.SystemTray.New()
	tray.SetIcon(trayIcon())
	tray.SetDarkModeIcon(trayIconDark())
	tray.SetTooltip("Rune Toolbox")
	tray.OnClick(func() {
		if window.IsVisible() && !window.IsMinimised() {
			window.Hide()
		} else {
			show()
		}
	})
	menu := app.NewMenu()
	menu.Add("Open Rune Toolbox").OnClick(func(*application.Context) { show() })
	menu.Add("Open Overlay").OnClick(func(*application.Context) { overlay.Show() })
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) { app.Quit() })
	tray.SetMenu(menu)
	tray.OnRightClick(func() { tray.OpenMenu() })
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
