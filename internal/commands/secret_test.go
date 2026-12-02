package commands_test

import (
	"testing"

	"github.com/patrickhuber/go-cross/console"
	"github.com/patrickhuber/go-di"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/commands"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/patrickhuber/wrangle/internal/global"
	"github.com/patrickhuber/wrangle/internal/secret"
	"github.com/patrickhuber/wrangle/internal/vaults"
	"github.com/patrickhuber/wrangle/internal/vaults/memory"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"
)

func TestSecretCommandsUseVaultFlag(t *testing.T) {
	cfg := configv1.Empty()
	cfg.Spec.Vaults = []configv1.Vault{{Name: "test", Type: "memory", Properties: map[string]any{}}}
	registry := vaults.NewRegistry([]vaults.Factory{memory.NewFactory()})
	service := secret.NewService(vaults.NewService(config.NewMock(cfg), registry))
	output := console.NewMemory()
	container := di.NewContainer()
	di.RegisterInstance(container, service)
	di.RegisterInstance[console.Console](container, output)

	run := func(args ...string) error {
		app := cli.NewApp()
		app.Metadata = map[string]any{global.MetadataDependencyInjection: container}
		app.Commands = []*cli.Command{commands.Secret}
		return app.Run(append([]string{"wrangle"}, args...))
	}

	require.NoError(t, run("secret", "set", "--vault", "test", "--key", "token", "--value", "value"))
	require.NoError(t, run("secret", "get", "--vault", "test", "--key", "token"))
	require.Contains(t, output.OutBuffer().String(), "value")
	require.Error(t, run("secret", "get", "--store", "test", "--key", "token"))
}
