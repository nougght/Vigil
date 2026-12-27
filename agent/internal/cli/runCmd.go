package cli

import (
	"agent/internal/app"
	"agent/internal/config"
	"agent/internal/model"
	"agent/internal/utils/environment"
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/nougght/monitoring-system/pkg/util"
	"github.com/spf13/cobra"
)

func newRunCmd(a *args) *cobra.Command {
	var runCmd = &cobra.Command{
		Use:   "run",
		Short: "run monitoring agent",
		RunE: func(cmd *cobra.Command, args []string) error {
			if a.setupConfigPath == nil {
				return fmt.Errorf("run command didn't get receive setup config path")
			}

			cfg, err := config.LoadSetupConfig(*a.setupConfigPath)
			if err != nil {
				return fmt.Errorf("failed to load setup config: %w", err)
			}

			if cfg.EnrollmentKey != model.EnrollmentKeyUsed {
				return fmt.Errorf(`agent is not enrolled, use 'agent enroll --setupconfig="/path/to/setup/config"`)
			}

			return setupAndRun(cfg, a)
		},
	}
	return runCmd
}

func setupAndRun(cfg *config.SetupConfig, a *args) error {
	rootCtx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	envInfo, err := environment.Check(rootCtx)
	if err != nil {
		return fmt.Errorf("failed to check environment: %w", err)
	}

	envInfo.Print()
	if util.UnPtr(a.enableDesktop) {
		if !util.UnPtr(envInfo.GUIAvailable) ||
			!util.UnPtr(envInfo.TrayAvailable) ||
			!util.UnPtr(envInfo.NotificationsAvailable) {
			return fmt.Errorf("can not enable desktop app: GUI, tray and notifications must be available\n" +
				"Not use --desktop(-d) or disable it manually --desktop=false to run without GUI")
		}

		go func() {
			time.Sleep(300 * time.Millisecond)
			log.Println("starting desktop app")
			app.RunDesktop(rootCtx)
		}()
	}

	if err := app.RunAgent(rootCtx, cfg, envInfo); err != nil {
		return fmt.Errorf("run agent error: %w", err)
	}

	return nil
}
