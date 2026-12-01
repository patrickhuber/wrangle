package commands

import (
	"fmt"

	"github.com/patrickhuber/go-cross/console"
	"github.com/patrickhuber/go-di"
	"github.com/patrickhuber/wrangle/internal/app"
	"github.com/patrickhuber/wrangle/internal/feed"
	"github.com/patrickhuber/wrangle/internal/structio"
	"github.com/urfave/cli/v2"
)

var ToolSearch = &cli.Command{
	Name: "search",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name: "output",
		},
	},
	Action:      ToolSearchAction,
	Description: "search available tools",
	Usage:       "search available tools",
}

type ToolSearchCommand struct {
	Service feed.ListTools     `inject:""`
	Console console.Console    `inject:""`
	Options *ToolSearchOptions `options:""`
}

type ToolSearchOptions struct {
	Output string `flag:"output"`
}

func ToolSearchAction(ctx *cli.Context) error {
	resolver, err := app.GetResolver(ctx)
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	cmd := &ToolSearchCommand{
		Options: &ToolSearchOptions{
			Output: ctx.String("output"),
		},
	}
	err = di.Inject(resolver, cmd)
	if err != nil {
		return err
	}
	return cmd.Execute()
}

func (cmd *ToolSearchCommand) Execute() error {
	request := &feed.ListToolsRequest{}
	response, err := cmd.Service.Execute(request)
	if err != nil {
		return err
	}
	w := cmd.Console.Out()
	writer := structio.NewWriter(w, cmd.Options.Output)
	return writer.Write(response.Items)
}
