package commands_test

import (
	"testing"

	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/go-cross/fs"
	"github.com/patrickhuber/go-cross/os"
	"github.com/patrickhuber/go-cross/platform"
	"github.com/patrickhuber/go-di"
	"github.com/patrickhuber/wrangle/internal/bootstrap"
	"github.com/patrickhuber/wrangle/internal/commands"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/patrickhuber/wrangle/internal/host"
	"github.com/stretchr/testify/require"
)

func TestRestoreIncludesLocalPackages(t *testing.T) {
	h := host.NewTest(platform.Linux, nil, nil)
	defer h.Close()
	container := h.Container()
	bootstrapService, err := di.Resolve[bootstrap.Service](container)
	require.NoError(t, err)
	require.NoError(t, bootstrapService.Execute(&bootstrap.Request{}))
	filesystem, err := di.Resolve[fs.FS](container)
	require.NoError(t, err)
	path, err := di.Resolve[filepath.Provider](container)
	require.NoError(t, err)
	opsys, err := di.Resolve[os.OS](container)
	require.NoError(t, err)
	working, err := opsys.WorkingDirectory()
	require.NoError(t, err)
	local := config.Empty()
	local.Spec.Packages = []config.Package{{Name: "test", Version: "1.0.0"}}
	require.NoError(t, config.WriteFile(filesystem, path.Join(working, ".wrangle.yml"), local))
	cmd := &commands.PackageRestoreCommand{}
	require.NoError(t, di.Inject(container, cmd))
	require.NoError(t, cmd.Execute())
	exists, err := filesystem.Exists("/opt/wrangle/packages/test/1.0.0/test")
	require.NoError(t, err)
	require.True(t, exists)
}

func TestPackageRestore(t *testing.T) {
	t.Run("restores packages from configuration", func(t *testing.T) {
		h := host.NewTest(platform.Linux, nil, []string{})
		container := h.Container()

		bootstrapService, err := di.Resolve[bootstrap.Service](container)
		require.NoError(t, err)

		err = bootstrapService.Execute(&bootstrap.Request{})
		require.NoError(t, err)

		cmd := &commands.PackageRestoreCommand{
			Options: commands.PackageRestoreOptions{
				Force: false,
			},
		}

		err = di.Inject(container, cmd)
		require.NoError(t, err)

		err = cmd.Execute()
		require.NoError(t, err)
	})

	t.Run("restores packages with force", func(t *testing.T) {
		h := host.NewTest(platform.Linux, nil, []string{})
		container := h.Container()

		bootstrapService, err := di.Resolve[bootstrap.Service](container)
		require.NoError(t, err)

		err = bootstrapService.Execute(&bootstrap.Request{})
		require.NoError(t, err)

		cmd := &commands.PackageRestoreCommand{
			Options: commands.PackageRestoreOptions{
				Force: true,
			},
		}

		err = di.Inject(container, cmd)
		require.NoError(t, err)

		err = cmd.Execute()
		require.NoError(t, err)
	})
}
