package commands_test

import (
	"testing"

	"github.com/patrickhuber/go-cross/console"
	"github.com/patrickhuber/go-cross/fs"
	"github.com/patrickhuber/go-cross/os"
	"github.com/patrickhuber/go-cross/platform"
	"github.com/patrickhuber/go-di"
	"github.com/patrickhuber/wrangle/internal/bootstrap"
	"github.com/patrickhuber/wrangle/internal/commands"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/patrickhuber/wrangle/internal/global"
	"github.com/patrickhuber/wrangle/internal/host"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"
)

func TestConfiguredResourceCommands(t *testing.T) {
	h := host.NewTest(platform.Linux, nil, nil)
	defer h.Close()
	container := h.Container()
	bootstrapService, err := di.Resolve[bootstrap.Service](container)
	require.NoError(t, err)
	require.NoError(t, bootstrapService.Execute(&bootstrap.Request{}))
	filesystem, err := di.Resolve[fs.FS](container)
	require.NoError(t, err)
	opsys, err := di.Resolve[os.OS](container)
	require.NoError(t, err)
	work, err := opsys.WorkingDirectory()
	require.NoError(t, err)
	con, err := di.Resolve[console.Console](container)
	require.NoError(t, err)

	run := func(args ...string) error {
		app := cli.NewApp()
		app.Metadata = map[string]any{global.MetadataDependencyInjection: container}
		app.Commands = []*cli.Command{commands.Init, commands.Tool, commands.Feed, commands.Vault, commands.Variable}
		return app.Run(append([]string{"wrangle"}, args...))
	}
	require.NoError(t, run("initialize"))
	require.NoError(t, run("init", "--force"))
	require.NoError(t, run("tool", "search", "--output", "json"))
	require.NoError(t, run("tool", "install", "--name", "test", "--version", "1.0.0"))
	require.NoError(t, run("tool", "add", "--name", "jq", "--version", "1.0", "--scope", "local"))
	require.NoError(t, run("tool", "update", "--name", "jq", "--version", "2.0", "--scope", "local"))
	require.NoError(t, run("feed", "add", "--name", "example", "--uri", "https://example.invalid/feed", "--branch", "preview", "--scope", "local"))
	require.NoError(t, run("feed", "update", "--name", "example", "--uri", "https://example.invalid/new", "--scope", "local"))
	require.NoError(t, run("vault", "add", "--name", "env", "--type", "env", "--property", `include=["TOKEN"]`, "--scope", "local"))
	require.NoError(t, run("vault", "update", "--property", "exclude=DEBUG", "--scope", "local", "env"))
	require.NoError(t, run("variable", "add", "--name", "password", "--type", "password", "--option", "length=32", "--scope", "local"))
	require.NoError(t, run("variable", "update", "--name", "password", "--option", "length=64", "--scope", "local"))
	cfg, err := config.ReadFile(filesystem, work+"/"+global.LocalConfigurationFileName)
	require.NoError(t, err)
	require.Equal(t, "2.0", cfg.Spec.Tools[0].Version)
	require.Equal(t, "git", cfg.Spec.Feeds[0].Type)
	require.Equal(t, "https://example.invalid/new", cfg.Spec.Feeds[0].URI)
	require.Equal(t, "preview", cfg.Spec.Feeds[0].Branch)
	require.NoError(t, run("feed", "update", "--name", "example", "--branch", "next", "--scope", "local"))
	cfg, err = config.ReadFile(filesystem, work+"/"+global.LocalConfigurationFileName)
	require.NoError(t, err)
	require.Equal(t, "next", cfg.Spec.Feeds[0].Branch)
	require.NoError(t, run("feed", "update", "--name", "example", "--branch", "", "--scope", "local"))
	cfg, err = config.ReadFile(filesystem, work+"/"+global.LocalConfigurationFileName)
	require.NoError(t, err)
	require.Empty(t, cfg.Spec.Feeds[0].Branch)
	require.Equal(t, []any{"TOKEN"}, cfg.Spec.Vaults[0].Properties["include"])
	require.Equal(t, "DEBUG", cfg.Spec.Vaults[0].Properties["exclude"])
	require.Equal(t, int64(64), cfg.Spec.Variables[0].Options["length"])

	for _, kind := range []string{"tool", "feed", "vault", "variable"} {
		require.NoError(t, run(kind, "list", "--output", "json"))
	}
	require.NoError(t, run("vault", "show", "--name", "env", "--output", "json"))
	require.Contains(t, con.(console.Memory).OutBuffer().String(), `"env"`)
	require.ErrorContains(t, run("vault", "add", "--name", "env", "--type", "env", "--scope", "local"), "already exists")
	require.ErrorContains(t, run("feed", "update", "--name", "missing", "--uri", "new", "--scope", "local"), "not found")
	require.ErrorContains(t, run("tool", "add", "--name", "jq", "other"), "does not accept positional arguments")
	require.ErrorContains(t, run("variable", "add", "--name", "bad", "--type", "password", "--option", "invalid", "--scope", "local"), "key=value")
	require.ErrorContains(t, run("vault", "update", "--name", "env", "--property", "include=[", "--scope", "local"), "invalid JSON")
	require.ErrorContains(t, run("tool", "remove", "--name", "wrangle", "--scope", "local"), "not found")
	for _, pair := range [][2]string{{"tool", "jq"}, {"feed", "example"}, {"vault", "env"}, {"variable", "password"}} {
		require.NoError(t, run(pair[0], "remove", "--name", pair[1], "--scope", "local"))
		require.ErrorContains(t, run(pair[0], "remove", "--name", pair[1], "--scope", "local"), "not found")
	}
}
