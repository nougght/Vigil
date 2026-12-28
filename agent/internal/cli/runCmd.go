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

	"github.com/nougght/monitoring-system/pkg/util"
	"github.com/spf13/cobra"
)

const (
	commandNameRun = "run"
)

func newRunCmd(a *args) *cobra.Command {
	var runCmd = &cobra.Command{
		Use:   commandNameRun,
		Short: "run monitoring agent",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if *a.setupConfigPath == flags.setupConfig.DefaultValue {
				log.Println("setup config flag not set")
			}

			return nil
		},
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

		_, err := runCommandInProcess(rootCtx, commandNameDesktop)
		if err != nil {
			return fmt.Errorf("failed to run desktop app process: %w", err)
		}

		//go func() {
		//	// Wails requires running on single OS thread
		//	runtime.LockOSThread()
		//	defer runtime.UnlockOSThread()
		//
		//	r, _, _ := w32.Ole32CoInitializeEx.Call(0, uintptr(w32.COINIT_APARTMENTTHREADED))
		//	if int(r) < 0 {
		//		log.Printf("Warning: CoInitializeEx call failed: E=%08x", r)
		//	}
		//	time.Sleep(300 * time.Millisecond)
		//	log.Println("starting desktop app")
		//	app.RunDesktop(rootCtx)
		//}()
	}

	if err := app.RunAgent(rootCtx, cfg, envInfo); err != nil {
		return fmt.Errorf("run agent error: %w", err)
	}

	return nil
}
