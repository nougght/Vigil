package cli

import (
	"agent/internal/model"
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"
)

type args struct {
	setupConfigPath *string
	enableDesktop   *bool
}

var rootArgs = struct {
	setupConfig model.ArgInfo[string]
	desktop     model.ArgInfo[bool]
}{
	setupConfig: model.ArgInfo[string]{
		Name:         "setupconfig",
		Short:        "c",
		DefaultValue: "",
		Description:  "agent setup config path",
		Required:     true,
	},
	desktop: model.ArgInfo[bool]{
		Name:         "desktop",
		Short:        "d",
		DefaultValue: false,
		Description:  "enable agent desktop app",
		Required:     false,
	},
}

type CLI struct {
	rootCmd *cobra.Command
	args    args
}

func New() *CLI {
	cli := &CLI{
		args: args{
			setupConfigPath: new(string),
			enableDesktop:   new(bool),
		},
	}
	cli.rootCmd = cli.newRootCmd()
	cli.rootCmd.AddCommand(newRunCmd(&cli.args))
	cli.rootCmd.AddCommand(newEnrollCmd(&cli.args))
	return cli
}

func (c *CLI) Execute() int {
	if err := c.rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func (c *CLI) newRootCmd() *cobra.Command {
	var rootCmd = &cobra.Command{
		Use:   "agent",
		Short: "Monitoring agent",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if *c.args.setupConfigPath == rootArgs.setupConfig.DefaultValue {
				log.Println("setup config flag not set")
			}

			return nil
		},
	}

	rootCmd.PersistentFlags().StringVarP(
		c.args.setupConfigPath,
		rootArgs.setupConfig.Name,
		rootArgs.setupConfig.Short,
		rootArgs.setupConfig.DefaultValue,
		rootArgs.setupConfig.Description,
	)

	rootCmd.PersistentFlags().BoolVarP(
		c.args.enableDesktop,
		rootArgs.desktop.Name,
		rootArgs.desktop.Short,
		rootArgs.desktop.DefaultValue,
		rootArgs.desktop.Description,
	)

	return rootCmd
}
