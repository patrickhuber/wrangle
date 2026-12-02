package commands_test

import (
	"testing"

	"github.com/patrickhuber/go-cross/console"
	"github.com/patrickhuber/go-cross/fs"
	"github.com/patrickhuber/go-cross/os"
	"github.com/patrickhuber/go-cross/platform"
	"github.com/patrickhuber/go-di"
	"github.com/patrickhuber/wrangle/internal/commands"
	"github.com/patrickhuber/wrangle/internal/global"
	"github.com/patrickhuber/wrangle/internal/host"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"
)

func TestConfigSourcesListsPathsWithoutValues(t *testing.T) {
	h := host.NewTest(platform.Linux, nil, nil)
	defer h.Close()
	container := h.Container()
	filesystem, err := di.Resolve[fs.FS](container)
	require.NoError(t, err)
	opsys, err := di.Resolve[os.OS](container)
	require.NoError(t, err)
	working, err := opsys.WorkingDirectory()
	require.NoError(t, err)
	require.NoError(t, filesystem.WriteFile(working+"/.wrangle.yml", []byte("spec:\n  env:\n    SECRET: hidden-value\n"), 0644))
	app := cli.NewApp()
	app.Metadata = map[string]any{global.MetadataDependencyInjection: container}
	app.Commands = []*cli.Command{commands.Config}
	require.NoError(t, app.Run([]string{"wrangle", "config", "sources"}))
	con, err := di.Resolve[console.Console](container)
	require.NoError(t, err)
	output := con.(console.Memory).OutBuffer().String()
	require.Contains(t, output, "system\tmissing\t")
	require.Contains(t, output, "user\tmissing\t")
	require.Contains(t, output, "local\tfound\t"+working+"/.wrangle.yml")
	require.NotContains(t, output, "hidden-value")
}
