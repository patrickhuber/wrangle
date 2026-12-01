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

var ToolList = &cli.Command{
	Name: "list",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name: "output",
		},
	},
	Action:      ToolListAction,
	Description: "list available tools",
	Usage:       "list available tools",
}

type ToolListCommand struct {
	Service feed.ListTools   `inject:""`
	Console console.Console  `inject:""`
	Options *ToolListOptions `options:""`
}

type ToolListOptions struct {
	Output string `flag:"output"`
}

func ToolListAction(ctx *cli.Context) error {
	resolver, err := app.GetResolver(ctx)
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	cmd := &ToolListCommand{
		Options: &ToolListOptions{
			Output: ctx.String("output"),
		},
	}
	err = di.Inject(resolver, cmd)
	if err != nil {
		return err
	}
	return cmd.Execute()
}

func (cmd *ToolListCommand) Execute() error {
	request := &feed.ListToolsRequest{}
	response, err := cmd.Service.Execute(request)
	if err != nil {
		return err
	}
	w := cmd.Console.Out()
	writer := structio.NewWriter(w, cmd.Options.Output)
	return writer.Write(response.Items)
}
