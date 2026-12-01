package commands

import "github.com/urfave/cli/v2"

var Vault = &cli.Command{
	Name:        "vault",
	Description: "manage configured vaults",
	Usage:       "manage configured vaults",
	Subcommands: resourceCommands("vault"),
}
