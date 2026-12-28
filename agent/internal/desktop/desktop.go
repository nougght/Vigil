package desktop

import (
	"agent/internal/desktop/tray"
	"agent/internal/desktop/window"
	"agent/static"
	"embed"
	"errors"
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type (
	App struct {
		wailsApp *application.App
		tray     *tray.AgentTray
	}
	DesktopService struct{}
)

//go:embed build-wails/appicon.png
var appIcon []byte

//go:embed build-wails/icon.png
var trayIcon []byte

func init() {
	// Register a custom event whose associated data type is string.
	// This is not required, but the binding generator will pick up registered events
	// and provide a strongly typed JS/TS API for them.
	application.RegisterEvent[string]("time")
}

func New(assets *embed.FS) *App {
	if assets == nil {
		assets = &static.StaticFiles
	}

	// Create a new Wails application by providing the necessary options.
	// Variables 'Name' and 'Description' are for application metadata.
	// 'Assets' configures the asset server with the 'FS' variable pointing to the frontend files.
	// 'Bind' is a list of Go struct instances. The frontend has access to the methods of these instances.
	// 'Mac' options tailor the application when running an macOS.
	wailsApp := application.New(application.Options{
		Name:        "desktop",
		Description: "A demo of using raw HTML & CSS",
		Icon:        appIcon,

		Services: []application.Service{
			application.NewService(&DesktopService{}),
		},

		// frontend static files
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: true,
		},
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: true,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	})

	app := &App{
		wailsApp: wailsApp,
	}
	app.SetupTray(trayIcon)

	return app
}

func (a *App) Run() error {
	err := a.wailsApp.Run()
	if err != nil {
		return fmt.Errorf("failed run wails app: %w", err)
	}
	return nil
}

func (a *App) Shutdown() {
	a.wailsApp.Quit()
}

func (a *App) SetupWindows() {
	a.CreateMainWindow()
}

func (a *App) SetupTray(icon []byte) {
	t := tray.NewTray(&tray.TrayOptions{
		App:               a.wailsApp,
		Name:              "Vigil agent",
		Icon:              icon,
		OpenWindowHandler: a.ShowOrCreateMain,
	})
	a.tray = t
}

func (a *App) ShowOrCreateMain() error {
	w, ok := a.wailsApp.Window.Get(window.MainWindowName)
	if !ok {
		w = a.CreateMainWindow()
	}
	if w == nil {
		return errors.New("cannot create main window")
	}

	w.Show()
	return nil
}

func (a *App) CreateMainWindow() *application.WebviewWindow {
	return window.SetupMainWindow(window.DefaultBaseOptions(a.wailsApp))
}
