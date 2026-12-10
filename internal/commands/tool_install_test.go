package commands_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/go-cross/fs"
	"github.com/patrickhuber/go-cross/os"
	"github.com/patrickhuber/go-cross/platform"
	"github.com/patrickhuber/go-di"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/bootstrap"
	"github.com/patrickhuber/wrangle/internal/commands"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/patrickhuber/wrangle/internal/global"
	"github.com/patrickhuber/wrangle/internal/host"
	"github.com/patrickhuber/wrangle/internal/install"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"
)

type fakeInstaller struct {
	called bool
	err    error
}

func TestToolAddAndInstallRequireNameFlag(t *testing.T) {
	h := host.NewTest(platform.Linux, nil, nil)
	defer h.Close()
	container := h.Container()
	bootstrapService, err := di.Resolve[bootstrap.Service](container)
	require.NoError(t, err)
	require.NoError(t, bootstrapService.Execute(&bootstrap.Request{}))

	run := func(args ...string) error {
		app := cli.NewApp()
		app.Writer = io.Discard
		app.ErrWriter = io.Discard
		app.ExitErrHandler = func(*cli.Context, error) {}
		app.Metadata = map[string]any{global.MetadataDependencyInjection: container}
		app.Commands = []*cli.Command{commands.Tool}
		return app.Run(append([]string{"wrangle", "tool"}, args...))
	}

	for _, action := range []string{"add", "install"} {
		t.Run(action, func(t *testing.T) {
			require.Error(t, run(action))
			require.Error(t, run(action, "test"))
			require.ErrorContains(t, run(action, "--name", "test", "extra"), "does not accept positional arguments")
			require.ErrorContains(t, run(action, "--name", " "), "tool name is required")
			require.NoError(t, run(action, "--name", "test"))
		})
	}
}

func TestToolInstallInvalidNameShowsHelp(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		err  string
	}{
		{name: "missing", err: "tool name is required"},
		{name: "positional", args: []string{"wrangle"}, err: "does not accept positional arguments"},
		{name: "blank", args: []string{"--name", " "}, err: "tool name is required"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			app := cli.NewApp()
			app.Writer = &output
			app.ErrWriter = io.Discard
			app.ExitErrHandler = func(*cli.Context, error) {}
			app.Commands = []*cli.Command{commands.Tool}

			err := app.Run(append([]string{"wrangle", "tool", "install"}, tc.args...))
			require.ErrorContains(t, err, tc.err)
			require.Contains(t, output.String(), "USAGE:")
			require.Contains(t, output.String(), "--name")
		})
	}
}

func TestInstallAlreadyInstalledWithScope(t *testing.T) {
	h := host.NewTest(platform.Linux, nil, nil)
	defer h.Close()
	container := h.Container()
	filesystem, err := di.Resolve[fs.FS](container)
	require.NoError(t, err)
	path, err := di.Resolve[filepath.Provider](container)
	require.NoError(t, err)
	opsys, err := di.Resolve[os.OS](container)
	require.NoError(t, err)
	work, err := opsys.WorkingDirectory()
	require.NoError(t, err)
	local := path.Join(work, ".wrangle.toml")
	require.NoError(t, config.WriteFile(filesystem, local, configv1.Config{ApiVersion: configv1.ApiVersion, Kind: configv1.Kind}))
	before, err := filesystem.ReadFile(local)
	require.NoError(t, err)

	bootstrapService, err := di.Resolve[bootstrap.Service](container)
	require.NoError(t, err)
	require.NoError(t, bootstrapService.Execute(&bootstrap.Request{}))
	after, err := filesystem.ReadFile(local)
	require.NoError(t, err)
	require.Equal(t, before, after)

	cmd := &commands.ToolInstallCommand{Options: commands.ToolInstallOptions{Tool: "wrangle"}}
	require.NoError(t, di.Inject(container, cmd))
	require.NoError(t, cmd.Execute())
	after, err = filesystem.ReadFile(local)
	require.NoError(t, err)
	require.Equal(t, before, after)

	cmd.Options.Scope = "local"
	require.NoError(t, cmd.Execute())
	cfg, err := config.ReadFile(filesystem, local)
	require.NoError(t, err)
	require.Equal(t, []configv1.Tool{{Name: "wrangle", Version: "latest"}}, cfg.Spec.Tools)
}

func (f *fakeInstaller) Execute(_ *install.Request) error {
	f.called = true
	return f.err
}

type fakeAdder struct {
	called  bool
	scope   config.Scope
	name    string
	version string
}

func (f *fakeAdder) AddTool(scope config.Scope, name, version string) error {
	f.called = true
	f.scope, f.name, f.version = scope, name, version
	return nil
}

func TestInstallConfigScope(t *testing.T) {
	for _, tc := range []struct {
		name        string
		scope       string
		version     string
		installErr  error
		wantInstall bool
		wantAdd     bool
		wantError   bool
	}{
		{name: "default does not edit", wantInstall: true},
		{name: "scoped latest", scope: "user", wantInstall: true, wantAdd: true},
		{name: "scoped explicit version", scope: "local", version: "1.2.3", wantInstall: true, wantAdd: true},
		{name: "failed install does not edit", scope: "system", installErr: errors.New("install failed"), wantInstall: true, wantError: true},
		{name: "invalid scope does not install", scope: "invalid", wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			installer, adder := &fakeInstaller{err: tc.installErr}, &fakeAdder{}
			cmd := commands.ToolInstallCommand{
				Install: installer, Editor: adder,
				Options: commands.ToolInstallOptions{Tool: "test", Version: tc.version, Scope: tc.scope},
			}
			err := cmd.Execute()
			if tc.wantError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tc.wantInstall, installer.called)
			if tc.wantAdd {
				require.True(t, adder.called)
				require.Equal(t, config.Scope(tc.scope), adder.scope)
				require.Equal(t, "test", adder.name)
				require.Equal(t, tc.version, adder.version)
			} else {
				require.False(t, adder.called)
			}
		})
	}
}
