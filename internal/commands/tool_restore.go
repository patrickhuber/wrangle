package commands

import (
	"fmt"

	"github.com/patrickhuber/go-di"
	"github.com/patrickhuber/wrangle/internal/app"
	"github.com/patrickhuber/wrangle/internal/restore"
	"github.com/urfave/cli/v2"
)

var ToolRestore = &cli.Command{
	Name:        "restore",
	Action:      ToolRestoreAction,
	Description: "Restores all tools defined in the configuration",
	Usage:       "restore tools from configuration",
	Flags: []cli.Flag{
		&cli.BoolFlag{
			Name:    "force",
			Aliases: []string{"f"},
			Usage:   "force reinstall if already installed",
			Value:   false,
		},
	},
}

type ToolRestoreCommand struct {
	Restore restore.Service    `inject:""`
	Options ToolRestoreOptions `options:""`
}

type ToolRestoreOptions struct {
	Force bool `flag:"force"`
}

func (cmd *ToolRestoreCommand) Execute() error {
	request := &restore.Request{
		Force: cmd.Options.Force,
	}
	return cmd.Restore.Execute(request)
}

func ToolRestoreAction(ctx *cli.Context) error {
	resolver, err := app.GetResolver(ctx)
	if err != nil {
		return fmt.Errorf("invalid restore configuration. %w", err)
	}

	cmd := &ToolRestoreCommand{
		Options: ToolRestoreOptions{
			Force: ctx.Bool("force"),
		},
	}

	err = di.Inject(resolver, cmd)
	if err != nil {
		return err
	}

	return cmd.Execute()
}
