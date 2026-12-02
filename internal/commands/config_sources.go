package commands

import (
	"fmt"

	"github.com/patrickhuber/go-cross/console"
	"github.com/patrickhuber/go-di"
	"github.com/patrickhuber/wrangle/internal/app"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/urfave/cli/v2"
)

var ConfigSources = &cli.Command{
	Name:        "sources",
	Action:      ConfigSourcesAction,
	Description: "List configuration files in loading order",
	Usage:       "list configuration files in loading order",
}

type ConfigSourcesCommand struct {
	Repository *config.Repository `inject:""`
	Console    console.Console    `inject:""`
}

func ConfigSourcesAction(ctx *cli.Context) error {
	resolver, err := app.GetResolver(ctx)
	if err != nil {
		return fmt.Errorf("invalid configuration sources command: %w", err)
	}
	cmd := &ConfigSourcesCommand{}
	if err := di.Inject(resolver, cmd); err != nil {
		return err
	}
	return cmd.Execute()
}

func (cmd *ConfigSourcesCommand) Execute() error {
	sources, err := cmd.Repository.Sources()
	if err != nil {
		return err
	}
	for _, source := range sources {
		status := "found"
		if !source.Exists {
			status = "missing"
		}
		if _, err := fmt.Fprintf(cmd.Console.Out(), "%s\t%s\t%s\n", source.Scope, status, source.Path); err != nil {
			return err
		}
	}
	return nil
}
