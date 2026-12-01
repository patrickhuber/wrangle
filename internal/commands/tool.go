package commands

import "github.com/urfave/cli/v2"

// Tool is the parent command for all tool operations
var Tool = &cli.Command{
	Name:        "tool",
	Description: "manage tools",
	Usage:       "manage tools",
	Subcommands: []*cli.Command{ToolList, ToolInstall, ToolRestore, ToolAdd},
}
