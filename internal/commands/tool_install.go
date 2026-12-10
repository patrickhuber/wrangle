package commands

import (
	"fmt"

	"github.com/patrickhuber/go-di"
	"github.com/patrickhuber/wrangle/internal/app"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/patrickhuber/wrangle/internal/install"

	"github.com/urfave/cli/v2"
)

// install subcommand
var ToolInstall = &cli.Command{
	Name:        "install",
	Action:      ToolInstallAction,
	Description: "Installs the specified tool",
	Usage:       "install the specified tool",
	Flags: []cli.Flag{
		&cli.StringFlag{Name: "name", Usage: "tool name (required)"},
		&cli.StringFlag{
			Name:    "version",
			Aliases: []string{"v"},
			Usage:   "version of the tool to install (default: latest)",
			Value:   "",
		},
		&cli.StringFlag{
			Name:  "scope",
			Usage: "also add to configuration: nearest, local, user, or system",
		},
		&cli.BoolFlag{
			Name:    "force",
			Aliases: []string{"f"},
			Usage:   "force reinstall if already installed",
			Value:   false,
		},
	},
}

type ToolInstallCommand struct {
	Install install.Service    `inject:""`
	Editor  config.ToolEditor  `inject:""`
	Options ToolInstallOptions `options:""`
}

type ToolInstallOptions struct {
	Tool    string `flag:"name"`
	Version string `flag:"version"`
	Force   bool   `flag:"force"`
	Scope   string `flag:"scope"`
}

func (cmd *ToolInstallCommand) Execute() error {
	if cmd.Options.Scope != "" {
		if err := config.ValidateScope(config.Scope(cmd.Options.Scope)); err != nil {
			return err
		}
	}
	request := &install.Request{
		Tool:    cmd.Options.Tool,
		Version: cmd.Options.Version,
		Force:   cmd.Options.Force,
	}
	if err := cmd.Install.Execute(request); err != nil {
		return err
	}
	if cmd.Options.Scope != "" {
		return cmd.Editor.AddTool(config.Scope(cmd.Options.Scope), cmd.Options.Tool, cmd.Options.Version)
	}
	return nil
}

func ToolInstallAction(ctx *cli.Context) error {

	tool, err := optionOnlyName(ctx)
	if err != nil {
		cli.HelpPrinter(ctx.App.Writer, cli.CommandHelpTemplate, ctx.Command)
		return err
	}

	resolver, err := app.GetResolver(ctx)
	if err != nil {
		return fmt.Errorf("invalid install configuration. %w", err)
	}

	cmd := &ToolInstallCommand{
		Options: ToolInstallOptions{
			Tool:    tool,
			Version: ctx.String("version"),
			Force:   ctx.Bool("force"),
			Scope:   ctx.String("scope"),
		},
	}

	err = di.Inject(resolver, cmd)
	if err != nil {
		return err
	}

	return cmd.Execute()
}
