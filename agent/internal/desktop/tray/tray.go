package tray

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type (
	AgentTray struct {
		app  *application.App
		tray *application.SystemTray

		openWindowHandler func() error
	}
	TrayOptions struct {
		App               *application.App
		Icon              []byte
		Name              string
		OpenWindowHandler func() error
	}
)

func NewTray(opt *TrayOptions) *AgentTray {
	t := opt.App.SystemTray.New()

	if opt.Icon != nil {
		t.SetIcon(opt.Icon)
	}
	t.SetLabel(opt.Name)

	agentTray := &AgentTray{
		app:               opt.App,
		tray:              t,
		openWindowHandler: opt.OpenWindowHandler,
	}

	agentTray.SetupMenu()

	return agentTray
}

func (t *AgentTray) SetupMenu() {
	menu := t.app.NewMenu()
	menu.Add("Открыть приложение").
		OnClick(func(context *application.Context) {
			err := t.openWindowHandler()
			if err != nil {
				log.Printf("open window handler err: %s", err.Error())
			}
		})
	t.tray.SetMenu(menu)
}
