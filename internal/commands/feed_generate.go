package commands

import (
	"fmt"
	"os"

	"github.com/patrickhuber/go-di"
	"github.com/patrickhuber/wrangle/internal/app"
	"github.com/patrickhuber/wrangle/internal/feed"
	"github.com/urfave/cli/v2"
)

var FeedGenerate = &cli.Command{
	Name:        "generate",
	Action:      FeedGenerateAction,
	Description: "generate feed tools in a local tools directory",
	Usage:       "generate feed tools in a local tools directory",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:        "directory",
			Aliases:     []string{"d"},
			Usage:       "tools repository directory (defaults to the current directory)",
			DefaultText: "current directory",
		},
		&cli.StringFlag{Name: "tool", Usage: "generate only this tool"},
	},
}

type FeedGenerateCommand struct {
	UpdateTools feed.UpdateTools `inject:""`
}

func (cmd *FeedGenerateCommand) Execute(directory string, tool string) error {
	_, err := cmd.UpdateTools.Execute(&feed.UpdateToolsRequest{
		Directory: directory,
		Tool:      tool,
	})
	return err
}

func FeedGenerateAction(ctx *cli.Context) error {
	directory := ctx.String("directory")
	if directory == "" {
		var err error
		directory, err = os.Getwd()
		if err != nil {
			return fmt.Errorf("get current directory: %w", err)
		}
	}

	resolver, err := app.GetResolver(ctx)
	if err != nil {
		return fmt.Errorf("resolve feed generation dependencies: %w", err)
	}
	cmd := &FeedGenerateCommand{}
	err = di.Inject(resolver, cmd)
	if err != nil {
		return err
	}
	return cmd.Execute(directory, ctx.String("tool"))
}
