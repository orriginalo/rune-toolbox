package main

import (
	"changeme/internal/storage"
	"crypto/sha256"
	"embed"
	"fmt"
	"log"
	"os"

	"changeme/internal/modules"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	application.RegisterEvent[modules.Event]("module:event")
}

func main() {
	updater.HandleHelperMode()
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println(appVersion())
		return
	}
	layout, err := storage.Open()
	if err != nil {
		log.Fatal(err)
	}
	lease, err := layout.Lease()
	if err != nil {
		log.Fatal(err)
	}
	defer lease.Close()
	root, err := moduleRoot()
	if err != nil {
		log.Fatal(err)
	}
	if err = installBundledModules(root); err != nil {
		log.Fatal(err)
	}

	exe, _ := recoveryExecutable()
	os.Setenv("TOOLBOX_EXECUTABLE", exe)
	manager := &ModuleManager{}
	var overlay *OverlayService
	notifier, err := newNotificationCenter(layout.Module("rune-toolbox"))
	if err != nil {
		log.Fatal(err)
	}
	manager.core, err = modules.NewWithData(root, layout.Data(), func(event modules.Event) {
		manager.app.Event.Emit("module:event", event)
		if event.Kind == "fx" && overlay != nil {
			if err := overlay.enqueueFX(event.ModuleID, event.Data); err != nil {
				manager.app.Logger.Warn("FX event", "module", event.ModuleID, "error", err)
			}
		}
		notifier.handle(event)
	})
	if err != nil {
		log.Fatal(err)
	}

	if err = manager.startSnapshotServer(); err != nil {
		log.Fatal(err)
	}
	overlay, err = newOverlayService(manager.core)
	if err != nil {
		log.Fatal(err)
	}
	updates := newUpdateService(layout.Module("rune-toolbox"))
	manager.overlay = overlay
	updates.core = manager.core
	updates.notices = notifier
	instanceKey := sha256.Sum256([]byte(layout.Root))
	app := application.New(application.Options{
		SingleInstance: &application.SingleInstanceOptions{UniqueID: fmt.Sprintf("io.runedeluxe.toolbox.h%x", instanceKey[:12]), OnSecondInstanceLaunch: func(application.SecondInstanceData) {
			if manager.window != nil {
				manager.window.Show()
				manager.window.Restore()
				manager.window.Focus()
			}
		}},
		Windows:     application.WindowsOptions{WndProcInterceptor: manager.interceptShellDrop},
		Name:        "Rune Toolbox",
		Description: "Personal module toolbox",
		Services:    []application.Service{application.NewService(manager), application.NewService(notifier), application.NewService(overlay), application.NewService(updates)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
	})
	manager.app = app
	updates.app = app
	overlay.app = app
	notifier.app = app
	manager.notices = notifier
	notifier.overlay = overlay
	overlay.notices = notifier
	overlay.createMain()
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Hidden: len(os.Args) == 2 && os.Args[1] == startInTrayFlag,
		Title:  "Rune Toolbox",
		Name:   "main",
		Width:  960, Height: 640,
		MinWidth: 760, MinHeight: 520,
		Frameless:      true,
		EnableFileDrop: true,
		// Let Windows hit-test the full resize border, including over embedded module UIs.
		Windows:          application.WindowsWindow{WebView2CompositionHosting: true},
		BackgroundColour: application.NewRGB(14, 14, 17),
		URL:              "/",
	})
	manager.window = window
	window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) { manager.enableShellDrop() })
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		target := event.Context().DropTargetDetails()
		if target != nil && (target.ElementID == "module-archive-drop" || target.ElementID == "module-sidebar-drop") {
			manager.acceptArchiveDrop(event.Context().DroppedFiles())
			app.Event.Emit("module:archive-drop")
		}
	})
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
