package window

import "github.com/wailsapp/wails/v3/pkg/application"

type (
	BaseOptions struct {
		App        *application.App
		BaseTitle  string
		Url        string
		Width      int
		Height     int
		MinWidth   int
		MinHeight  int
		StartState application.WindowState
	}
)

func DefaultBaseOptions(app *application.App) *BaseOptions {
	return &BaseOptions{
		App:        app,
		BaseTitle:  "Vigil local",
		Url:        "/index.html",
		Width:      1000,
		Height:     618,
		MinWidth:   400,
		MinHeight:  300,
		StartState: application.WindowStateNormal,
	}
}
