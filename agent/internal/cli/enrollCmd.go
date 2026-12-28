package cli

import (
	"agent/internal/config"
	"agent/internal/service/agentcore"
	"fmt"
	"log"

	"github.com/nougght/monitoring-system/pkg/cert_store"
	"github.com/spf13/cobra"
)

const (
	commandNameEnroll = "enroll"
)

func newEnrollCmd(a *args) *cobra.Command {
	var runCmd = &cobra.Command{
		Use:   commandNameEnroll,
		Short: "enroll monitoring agent",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if *a.setupConfigPath == flags.setupConfig.DefaultValue {
				log.Println("setup config flag not set")
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if a.setupConfigPath == nil {
				return fmt.Errorf("enroll command didn't get receive setup config path")
			}

			cfg, err := config.LoadSetupConfig(*a.setupConfigPath)
			if err != nil {
				return fmt.Errorf("failed to load setup config: %w", err)
			}
			if err := agentcore.EnrollAgent(cmd.Context(), cfg,
				cert_store.NewCertStore(cfg.CertPath, cfg.KeyPath, cfg.CaPath)); err != nil {
				return fmt.Errorf("enroll agent error: %w", err)
			}

			// default run after enrollment

			return setupAndRun(cfg, a)
		},
	}
	return runCmd
}
