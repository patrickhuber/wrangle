package commands

import (
	"fmt"

	"github.com/patrickhuber/go-cross/console"
	"github.com/patrickhuber/go-di"
	"github.com/patrickhuber/wrangle/internal/app"
	"github.com/patrickhuber/wrangle/internal/secret"
	"github.com/urfave/cli/v2"
)

// SecretGet is the get subcommand for secret operations
var SecretGet = &cli.Command{
	Name:        "get",
	Action:      SecretGetAction,
	Description: "get the specified secret",
	Usage:       "get the specified secret",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:    "key",
			Aliases: []string{"k"},
		},
		&cli.StringFlag{
			Name:    "vault",
			Aliases: []string{"s"},
		},
	},
}

type SecretGetCommand struct {
	Secret  secret.Service  `inject:""`
	Console console.Console `inject:""`
	Options SecretGetOptions
}

type SecretGetOptions struct {
	Key   string
	Vault string
}

func SecretGetAction(ctx *cli.Context) error {
	resolver, err := app.GetResolver(ctx)
	if err != nil {
		return err
	}
	cmd := &SecretGetCommand{
		Options: SecretGetOptions{
			Key:   ctx.String("key"),
			Vault: ctx.String("vault"),
		},
	}
	err = di.Inject(resolver, cmd)
	if err != nil {
		return err
	}
	return cmd.Execute()
}

func (cmd *SecretGetCommand) Execute() error {
	err := validate(SecretSetOptionVaultName, cmd.Options.Vault)
	if err != nil {
		return err
	}
	err = validate(SecretSetOptionKeyName, cmd.Options.Key)
	if err != nil {
		return err
	}
	value, err := cmd.Secret.Get(cmd.Options.Vault, cmd.Options.Key)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(cmd.Console.Out(), value)
	return err
}
