package commands_test

import (
	"testing"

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

func TestToolAddCLI(t *testing.T) {
	h := host.NewTest(platform.Linux, nil, nil)
	defer h.Close()
	container := h.Container()
	app := cli.NewApp()
	app.Metadata = map[string]any{global.MetadataDependencyInjection: container}
	app.Commands = []*cli.Command{commands.Tool}
	require.NoError(t, app.Run([]string{"wrangle", "tool", "add", "--scope", "local", "--name", "jq"}))

	filesystem, err := di.Resolve[fs.FS](container)
	require.NoError(t, err)
	opsys, err := di.Resolve[os.OS](container)
	require.NoError(t, err)
	workDir, err := opsys.WorkingDirectory()
	require.NoError(t, err)
	data, err := filesystem.ReadFile(workDir + "/" + global.LocalConfigurationFileName)
	require.NoError(t, err)
	require.Contains(t, string(data), "[[spec.tools]]")
	require.NotContains(t, string(data), "spec.packages")
}

func TestToolAdd(t *testing.T) {
	t.Run("adds tool to local config", func(t *testing.T) {
		h := host.NewTest(platform.Linux, nil, []string{})
		container := h.Container()

		bootstrapService, err := di.Resolve[bootstrap.Service](container)
		require.NoError(t, err)

		err = bootstrapService.Execute(&bootstrap.Request{})
		require.NoError(t, err)

		cmd := &commands.ToolAddCommand{
			Options: commands.ToolAddOptions{
				Tool:    "test",
				Version: "1.0.0",
				Scope:   "local",
			},
		}

		err = di.Inject(container, cmd)
		require.NoError(t, err)

		err = cmd.Execute()
		require.NoError(t, err)

		// verify the local config file was created and contains the tool
		opsys, err := di.Resolve[os.OS](container)
		require.NoError(t, err)

		workDir, err := opsys.WorkingDirectory()
		require.NoError(t, err)

		filesystem, err := di.Resolve[fs.FS](container)
		require.NoError(t, err)

		path, err := di.Resolve[config.Service](container)
		require.NoError(t, err)
		require.NotNil(t, path)

		localFile := workDir + "/" + global.LocalConfigurationFileName
		exists, err := filesystem.Exists(localFile)
		require.NoError(t, err)
		require.True(t, exists, "local config file should exist")

		cfg, err := config.ReadFile(filesystem, localFile)
		require.NoError(t, err)
		require.Len(t, cfg.Spec.Tools, 1)
		require.Equal(t, "test", cfg.Spec.Tools[0].Name)
		require.Equal(t, "1.0.0", cfg.Spec.Tools[0].Version)
	})

	t.Run("updates existing tool version", func(t *testing.T) {
		h := host.NewTest(platform.Linux, nil, []string{})
		container := h.Container()

		bootstrapService, err := di.Resolve[bootstrap.Service](container)
		require.NoError(t, err)

		err = bootstrapService.Execute(&bootstrap.Request{})
		require.NoError(t, err)

		// add first version
		cmd := &commands.ToolAddCommand{
			Options: commands.ToolAddOptions{
				Tool:    "test",
				Version: "1.0.0",
				Scope:   "local",
			},
		}

		err = di.Inject(container, cmd)
		require.NoError(t, err)

		err = cmd.Execute()
		require.NoError(t, err)

		// update to new version
		cmd2 := &commands.ToolAddCommand{
			Options: commands.ToolAddOptions{
				Tool:    "test",
				Version: "2.0.0",
				Scope:   "local",
			},
		}

		err = di.Inject(container, cmd2)
		require.NoError(t, err)

		err = cmd2.Execute()
		require.NoError(t, err)

		// verify the version was updated, not duplicated
		opsys, err := di.Resolve[os.OS](container)
		require.NoError(t, err)

		workDir, err := opsys.WorkingDirectory()
		require.NoError(t, err)

		filesystem, err := di.Resolve[fs.FS](container)
		require.NoError(t, err)

		localFile := workDir + "/" + global.LocalConfigurationFileName
		cfg, err := config.ReadFile(filesystem, localFile)
		require.NoError(t, err)
		require.Len(t, cfg.Spec.Tools, 1)
		require.Equal(t, "test", cfg.Spec.Tools[0].Name)
		require.Equal(t, "2.0.0", cfg.Spec.Tools[0].Version)
	})

	t.Run("adds multiple tools", func(t *testing.T) {
		h := host.NewTest(platform.Linux, nil, []string{})
		container := h.Container()

		bootstrapService, err := di.Resolve[bootstrap.Service](container)
		require.NoError(t, err)

		err = bootstrapService.Execute(&bootstrap.Request{})
		require.NoError(t, err)

		// add first tool
		cmd := &commands.ToolAddCommand{
			Options: commands.ToolAddOptions{
				Tool:    "test",
				Version: "1.0.0",
				Scope:   "local",
			},
		}

		err = di.Inject(container, cmd)
		require.NoError(t, err)

		err = cmd.Execute()
		require.NoError(t, err)

		// add second tool
		cmd2 := &commands.ToolAddCommand{
			Options: commands.ToolAddOptions{
				Tool:    "wrangle",
				Version: "0.9.0",
				Scope:   "local",
			},
		}

		err = di.Inject(container, cmd2)
		require.NoError(t, err)

		err = cmd2.Execute()
		require.NoError(t, err)

		// verify both tools exist
		opsys, err := di.Resolve[os.OS](container)
		require.NoError(t, err)

		workDir, err := opsys.WorkingDirectory()
		require.NoError(t, err)

		filesystem, err := di.Resolve[fs.FS](container)
		require.NoError(t, err)

		localFile := workDir + "/" + global.LocalConfigurationFileName
		cfg, err := config.ReadFile(filesystem, localFile)
		require.NoError(t, err)
		require.Len(t, cfg.Spec.Tools, 2)
		require.Equal(t, "test", cfg.Spec.Tools[0].Name)
		require.Equal(t, "wrangle", cfg.Spec.Tools[1].Name)
	})
}
