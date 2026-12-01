package commands

import (
	"fmt"

	"github.com/patrickhuber/go-di"
	"github.com/patrickhuber/wrangle/internal/app"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/urfave/cli/v2"
)

var ToolAdd = &cli.Command{
	Name:        "add",
	Action:      ToolAddAction,
	Description: "Adds a tool to configuration without installing it",
	Usage:       "add a tool to configuration",
	Flags: []cli.Flag{
		&cli.StringFlag{Name: "name", Usage: "tool name", Required: true},
		&cli.StringFlag{
			Name:    "version",
			Aliases: []string{"v"},
			Usage:   "version of the tool to add (default: latest)",
			Value:   "",
		},
		&cli.StringFlag{
			Name:  "scope",
			Usage: "configuration scope: nearest, local, user, or system (default: nearest)",
		},
	},
}

type ToolAddCommand struct {
	Editor  config.ToolEditor `inject:""`
	Options ToolAddOptions    `options:""`
}

type ToolAddOptions struct {
	Tool    string `flag:"name"`
	Version string `flag:"version"`
	Scope   string `flag:"scope"`
}

func (cmd *ToolAddCommand) Execute() error {
	return cmd.Editor.AddTool(config.Scope(cmd.Options.Scope), cmd.Options.Tool, cmd.Options.Version)
}

func ToolAddAction(ctx *cli.Context) error {
	tool, err := optionOnlyName(ctx)
	if err != nil {
		return err
	}

	resolver, err := app.GetResolver(ctx)
	if err != nil {
		return fmt.Errorf("invalid add configuration. %w", err)
	}

	cmd := &ToolAddCommand{
		Options: ToolAddOptions{
			Tool:    tool,
			Version: ctx.String("version"),
			Scope:   ctx.String("scope"),
		},
	}

	err = di.Inject(resolver, cmd)
	if err != nil {
		return err
	}

	return cmd.Execute()
}
