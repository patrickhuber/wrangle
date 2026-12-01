package config_test

import (
	"errors"
	"io/fs"
	"testing"

	cross "github.com/patrickhuber/go-cross"
	"github.com/patrickhuber/go-cross/arch"
	"github.com/patrickhuber/go-cross/platform"
	"github.com/stretchr/testify/require"

	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/patrickhuber/wrangle/internal/fixtures"
	"github.com/patrickhuber/wrangle/internal/global"
	"github.com/urfave/cli/v2"
)

func TestDefaultConfiguration_LoadsLocalConfigFromParent(t *testing.T) {
	t.Parallel()

	target := cross.NewTest(platform.Linux, arch.AMD64)
	fs := target.FS()
	env := target.Env()
	path := target.Path()
	os := target.OS()

	root := "/workspace"
	child := path.Join(root, "sub")

	err := fs.MkdirAll(child, 0o755)
	require.NoError(t, err)

	localConfigPath := path.Join(root, "project.wrangle.yml")
	localConfig := []byte("spec:\n  env:\n    TEST: TEST\n")
	err = fs.WriteFile(localConfigPath, localConfig, 0o644)
	require.NoError(t, err)

	defaultRoot, err := config.GetRoot(env, path, os.Platform())
	require.NoError(t, err)

	systemConfigPath := config.GetDefaultSystemConfigPath(path, defaultRoot)
	err = fs.MkdirAll(path.Dir(systemConfigPath), 0o755)
	require.NoError(t, err)
	err = config.WriteFile(fs, systemConfigPath, config.Config{ApiVersion: config.ApiVersion, Kind: config.Kind})
	require.NoError(t, err)

	home, err := os.Home()
	require.NoError(t, err)
	userConfigPath := config.GetDefaultUserConfigPath(path, home)
	err = fs.MkdirAll(path.Dir(userConfigPath), 0o755)
	require.NoError(t, err)
	err = config.WriteFile(fs, userConfigPath, config.Config{ApiVersion: config.ApiVersion, Kind: config.Kind})
	require.NoError(t, err)

	err = os.ChangeDirectory(child)
	require.NoError(t, err)

	cfgSvc := config.NewRepository(env, fs, path, os, config.NewMockCliContext(nil))

	cfg, err := cfgSvc.Get()
	require.NoError(t, err)

	require.Equal(t, "TEST", cfg.Spec.Environment["TEST"])
}

func TestRepositoryUsesExplicitCLIFlagsNotCLIDefaults(t *testing.T) {
	target := cross.NewTest(platform.Linux, arch.AMD64)
	require.NoError(t, fixtures.Apply(target.OS(), target.FS(), target.Env()))
	require.NoError(t, target.Env().Set(global.EnvRoot, "/environment"))
	app := cli.NewApp()
	app.Flags = []cli.Flag{
		&cli.StringFlag{Name: global.FlagRoot, Value: "/cli-default"},
		&cli.StringFlag{Name: global.FlagPackages, Value: "/cli-packages-default"},
	}
	app.Action = func(ctx *cli.Context) error {
		repository := config.NewRepository(target.Env(), target.FS(), target.Path(), target.OS(), ctx)
		options, err := repository.Options()
		if err != nil {
			return err
		}
		require.Equal(t, "/environment", options.Root)
		require.Equal(t, "/chosen-packages", options.Packages)
		return nil
	}
	require.NoError(t, app.Run([]string{"wrangle", "--packages", "/chosen-packages"}))
}

func TestRepositoryOptions(t *testing.T) {
	target := cross.NewTest(platform.Linux, arch.AMD64)
	require.NoError(t, fixtures.Apply(target.OS(), target.FS(), target.Env()))
	require.NoError(t, target.Env().Set(global.EnvRoot, "/env-root"))
	require.NoError(t, target.Env().Set(global.EnvBin, "/env-bin"))
	require.NoError(t, target.Env().Set(global.EnvPackages, "/env-packages"))
	require.NoError(t, target.Env().Set(global.EnvUserConfig, "/env-user.yml"))
	cli := config.NewMockCliContext(map[string]string{
		global.FlagRoot:         "/flag-root",
		global.FlagPackages:     "/flag-packages",
		global.FlagSystemConfig: "/flag-system.yml",
	})
	repository := config.NewRepository(target.Env(), target.FS(), target.Path(), target.OS(), cli)
	options, err := repository.Options()
	require.NoError(t, err)
	require.Equal(t, config.Options{
		Root: "/flag-root", Bin: "/env-bin", Packages: "/flag-packages",
		SystemFile: "/flag-system.yml", UserFile: "/env-user.yml",
	}, options)

	require.NoError(t, target.Env().Set(global.EnvBin, ""))
	options, err = repository.Options()
	require.NoError(t, err)
	require.Equal(t, "/flag-root/bin", options.Bin)
}

func TestRepositoryLoadIsReadOnly(t *testing.T) {
	target := cross.NewTest(platform.Linux, arch.AMD64)
	require.NoError(t, fixtures.Apply(target.OS(), target.FS(), target.Env()))
	repository := config.NewRepository(target.Env(), target.FS(), target.Path(), target.OS(), config.NewMockCliContext(nil))
	options, err := repository.Options()
	require.NoError(t, err)

	_, err = repository.Get()
	require.True(t, errors.Is(err, fs.ErrNotExist))
	exists, err := target.FS().Exists(options.SystemFile)
	require.NoError(t, err)
	require.False(t, exists)

	require.NoError(t, target.FS().MkdirAll(target.Path().Dir(options.SystemFile), 0755))
	require.NoError(t, config.WriteFile(target.FS(), options.SystemFile, config.Empty()))
	_, err = repository.Get()
	require.True(t, errors.Is(err, fs.ErrNotExist))
	exists, err = target.FS().Exists(options.UserFile)
	require.NoError(t, err)
	require.False(t, exists)
}

func TestRepositoryMergesAndRediscoversLayers(t *testing.T) {
	for _, plat := range []platform.Platform{platform.Linux, platform.Windows} {
		t.Run(plat.String(), func(t *testing.T) {
			target := cross.NewTest(plat, arch.AMD64)
			require.NoError(t, fixtures.Apply(target.OS(), target.FS(), target.Env()))
			fileSystem, path := target.FS(), target.Path()
			repository := config.NewRepository(target.Env(), fileSystem, path, target.OS(), config.NewMockCliContext(nil))
			options, err := repository.Options()
			require.NoError(t, err)
			working, err := target.OS().WorkingDirectory()
			require.NoError(t, err)
			parent := path.Join(working, "project")
			child := path.Join(parent, "child")
			require.NoError(t, fileSystem.MkdirAll(child, 0755))
			require.NoError(t, target.OS().ChangeDirectory(child))
			files := []string{options.SystemFile, options.UserFile, path.Join(child, ".wrangle.yml"), path.Join(parent, ".wrangle.toml")}
			for i, file := range files {
				require.NoError(t, fileSystem.MkdirAll(path.Dir(file), 0755))
				layer := config.Empty()
				name := []string{"system", "user", "child", "parent"}[i]
				layer.Spec.Environment["SHARED"] = name
				layer.Spec.Environment[name] = name
				layer.Spec.Packages = []config.Package{{Name: name, Version: "1"}}
				layer.Spec.Feeds = []config.Feed{{Name: name}}
				layer.Spec.Stores = []config.Store{{Name: name}}
				layer.Spec.Variables = []config.Variable{{Name: name}}
				require.NoError(t, config.WriteFile(fileSystem, file, layer))
			}

			cfg, err := repository.Get()
			require.NoError(t, err)
			require.Equal(t, "system", cfg.Spec.Environment["SHARED"])
			require.Equal(t, "child", cfg.Spec.Environment["child"])
			require.Equal(t, []config.Package{
				{Name: "parent", Version: "1"}, {Name: "child", Version: "1"},
				{Name: "user", Version: "1"}, {Name: "system", Version: "1"},
			}, cfg.Spec.Packages)
			require.Equal(t, []config.Feed{{Name: "parent"}, {Name: "child"}, {Name: "user"}, {Name: "system"}}, cfg.Spec.Feeds)
			require.Len(t, cfg.Spec.Stores, 4)
			require.Len(t, cfg.Spec.Variables, 4)
			for i, name := range []string{"parent", "child", "user", "system"} {
				require.Equal(t, name, cfg.Spec.Stores[i].Name)
				require.Equal(t, name, cfg.Spec.Variables[i].Name)
			}
			require.Equal(t, options.Root, cfg.Spec.Environment[global.EnvRoot])

			require.NoError(t, fileSystem.Remove(files[2]))
			cfg, err = repository.Get()
			require.NoError(t, err)
			require.NotContains(t, cfg.Spec.Environment, "child")
			base, err := repository.LoadBase()
			require.NoError(t, err)
			require.NotContains(t, base.Spec.Environment, "parent")
		})
	}
}

func TestLocalDiscoveryIsSharedWithEditing(t *testing.T) {
	target := cross.NewTest(platform.Linux, arch.AMD64)
	require.NoError(t, fixtures.Apply(target.OS(), target.FS(), target.Env()))
	path, filesystem := target.Path(), target.FS()
	working, err := target.OS().WorkingDirectory()
	require.NoError(t, err)
	for _, name := range []string{"a.wrangle.yml", "b.wrangle.json", "ignored.wrangle.txt"} {
		require.NoError(t, filesystem.WriteFile(path.Join(working, name), []byte("{}"), 0644))
	}
	repository := config.NewRepository(target.Env(), filesystem, path, target.OS(), config.NewMockCliContext(nil))
	files, err := repository.LocalFiles()
	require.NoError(t, err)
	require.Equal(t, []string{path.Join(working, "a.wrangle.yml"), path.Join(working, "b.wrangle.json")}, files)
	_, err = repository.Target(config.ScopeNearest)
	require.ErrorContains(t, err, "multiple local config files")
	require.NoError(t, filesystem.Remove(files[0]))
	require.NoError(t, filesystem.Remove(files[1]))
	dotenv := path.Join(working, ".wrangle.env")
	require.NoError(t, filesystem.WriteFile(dotenv, []byte("TEST=value\n"), 0644))
	files, err = repository.LocalFiles()
	require.NoError(t, err)
	require.Equal(t, []string{dotenv}, files)
	_, err = repository.Target(config.ScopeLocal)
	require.ErrorContains(t, err, ".env format is not supported")
}
