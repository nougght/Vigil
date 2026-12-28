package cli

import (
	"agent/internal/app"
	"context"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

const (
	commandNameDesktop = "desktop"
)

func newDesktopCmd(a *args) *cobra.Command {
	var desktopCmd = &cobra.Command{
		Use:   commandNameDesktop,
		Short: "run monitoring agent desktop application",
		RunE: func(cmd *cobra.Command, args []string) error {
			rootCtx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
			defer cancel()

			return app.RunDesktop(rootCtx)
		},
	}
	return desktopCmd
}
