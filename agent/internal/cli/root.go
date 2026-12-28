package cli

import (
	"agent/internal/model"
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/inconshreveable/mousetrap"
	"github.com/spf13/cobra"
)

type args struct {
	startedByClick  bool
	setupConfigPath *string
	enableDesktop   *bool
}

var flags = struct {
	setupConfig model.ArgInfo[string]
	desktop     model.ArgInfo[bool]
}{
	setupConfig: model.ArgInfo[string]{
		Name:         "setupconfig",
		Short:        "c",
		DefaultValue: "",
		Description:  "agent setup config path",
	},
	desktop: model.ArgInfo[bool]{
		Name:         "desktop",
		Short:        "d",
		DefaultValue: false,
		Description:  "enable agent desktop app",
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
	cli.rootCmd.AddCommand(newDesktopCmd(&cli.args))
	return cli
}

func (c *CLI) Execute() int {
	cobra.MousetrapHelpText = ""
	if len(os.Args) == 1 && mousetrap.StartedByExplorer() {
		c.rootCmd.SetArgs([]string{"desktop"})
	}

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
	}

	rootCmd.PersistentFlags().StringVarP(
		c.args.setupConfigPath,
		flags.setupConfig.Name,
		flags.setupConfig.Short,
		flags.setupConfig.DefaultValue,
		flags.setupConfig.Description,
	)

	rootCmd.PersistentFlags().BoolVarP(
		c.args.enableDesktop,
		flags.desktop.Name,
		flags.desktop.Short,
		flags.desktop.DefaultValue,
		flags.desktop.Description,
	)

	return rootCmd
}

// runCommandInProcess runs provided command of current exe with flags.
// Uses derived context for command and returns cancel func
func runCommandInProcess(ctx context.Context, cmd string, flags ...model.Arg[any]) (cancel func(), err error) {
	// get current exe
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("failed get executable: %w", err)
	}

	processCtx, cancel := context.WithCancel(ctx)
	args := make([]string, 0, 1+2*len(flags))
	// provide cmd first and flags
	args = append(append(args, cmd), makeFlagsSlice(flags)...)

	process := exec.CommandContext(processCtx, exe, args...)

	var stdout, stderr bytes.Buffer
	process.Stdout = &stdout
	process.Stderr = &stderr

	if err := process.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to start command in process: %w", err)
	}

	go func() {
		defer cancel()
		if err := process.Wait(); err != nil {
			log.Printf("command process exit: %v", err)
			log.Println(stderr.String())
		}
	}()

	return cancel, nil
}

func makeFlagsSlice(flags []model.Arg[any]) []string {
	res := make([]string, 2*len(flags))
	for _, f := range flags {
		res = append(res, f.Name, fmt.Sprintf("%v", f.Value))
	}
	return res
}
