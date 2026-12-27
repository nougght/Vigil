package window

import "github.com/wailsapp/wails/v3/pkg/application"

const (
	MainWindowName = "main_window"
)

func SetupMainWindow(opts *BaseOptions) *application.WebviewWindow {
	return opts.App.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:       MainWindowName,
		Title:      opts.BaseTitle,
		URL:        opts.Url,
		Width:      opts.Width,
		Height:     opts.Height,
		MinWidth:   opts.MinWidth,
		MinHeight:  opts.MinHeight,
		StartState: opts.StartState,

		//Mac: application.MacWindow{
		//	InvisibleTitleBarHeight: 50,
		//	Backdrop:                application.MacBackdropTranslucent,
		//	TitleBar:                application.MacTitleBarHiddenInset,
		//},
		BackgroundColour: application.NewRGB(255, 255, 255),
	})
}
