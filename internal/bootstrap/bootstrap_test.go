package bootstrap_test

import (
	"testing"

	"github.com/patrickhuber/go-cross/env"
	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/go-cross/fs"
	"github.com/patrickhuber/go-cross/os"
	"github.com/patrickhuber/go-cross/platform"
	"github.com/patrickhuber/go-di"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/bootstrap"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/patrickhuber/wrangle/internal/global"
	"github.com/patrickhuber/wrangle/internal/host"
	"github.com/stretchr/testify/require"
)

func TestBootstrap(t *testing.T) {
	type test struct {
		name              string
		plat              platform.Platform
		binDirectory      string
		globalConfigFile  string
		versionedToolPath string
	}
	tests := []test{
		{
			name:              "Linux",
			plat:              platform.Linux,
			globalConfigFile:  "/opt/wrangle/config/config.yml",
			binDirectory:      "/opt/wrangle/bin",
			versionedToolPath: "/opt/wrangle/tools/wrangle/1.0.0/wrangle",
		},
		{
			name:              "Darwin",
			plat:              platform.Darwin,
			globalConfigFile:  "/opt/wrangle/config/config.yml",
			binDirectory:      "/opt/wrangle/bin",
			versionedToolPath: "/opt/wrangle/tools/wrangle/1.0.0/wrangle",
		},
		{
			name:              "Windows",
			plat:              platform.Windows,
			globalConfigFile:  "C:/ProgramData/wrangle/config/config.yml",
			binDirectory:      "C:/ProgramData/wrangle/bin",
			versionedToolPath: "C:/ProgramData/wrangle/tools/wrangle/1.0.0/wrangle.exe",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			RunBootstrapTest(t, test.plat, test.globalConfigFile, test.versionedToolPath, test.binDirectory)
		})
	}
}

func TestBootstrapCreatesOnlyMissingFiles(t *testing.T) {
	h := host.NewTest(platform.Linux, nil, nil)
	defer h.Close()
	container := h.Container()
	environment, err := di.Resolve[env.Environment](container)
	require.NoError(t, err)
	require.NoError(t, environment.Set(global.EnvRoot, "/custom-wrangle"))
	repository, err := di.Resolve[*config.Repository](container)
	require.NoError(t, err)
	options, err := repository.Options()
	require.NoError(t, err)
	filesystem, err := di.Resolve[fs.FS](container)
	require.NoError(t, err)
	paths, err := di.Resolve[filepath.Provider](container)
	require.NoError(t, err)
	opsys, err := di.Resolve[os.OS](container)
	require.NoError(t, err)
	working, err := opsys.WorkingDirectory()
	require.NoError(t, err)
	local := configv1.Empty()
	local.Spec.Tools = []configv1.Tool{{Name: "test", Version: "1.0.0"}}
	require.NoError(t, config.WriteFile(filesystem, paths.Join(working, ".wrangle.yml"), local))
	svc, err := di.Resolve[bootstrap.Service](container)
	require.NoError(t, err)
	require.NoError(t, svc.Execute(&bootstrap.Request{}))
	installed, err := filesystem.Exists("/custom-wrangle/tools/test/1.0.0/test")
	require.NoError(t, err)
	require.True(t, installed)

	user, err := config.ReadFile(filesystem, options.UserFile)
	require.NoError(t, err)
	user.Spec.Environment["PRESERVED"] = "value"
	require.NoError(t, config.WriteFile(filesystem, options.UserFile, user))
	require.NoError(t, svc.Execute(&bootstrap.Request{}))
	user, err = config.ReadFile(filesystem, options.UserFile)
	require.NoError(t, err)
	require.Equal(t, "value", user.Spec.Environment["PRESERVED"])
	exists, err := filesystem.Exists(options.SystemFile)
	require.NoError(t, err)
	require.True(t, exists)
}

func RunBootstrapTest(
	t *testing.T,
	plat platform.Platform,
	globalConfigFile string,
	versionedToolPath string,
	binDirectory string) {

	host := host.NewTest(plat, nil, nil)
	container := host.Container()
	defer func() {
		err := host.Close()
		require.NoError(t, err)
	}()

	req := &bootstrap.Request{
		Force: true,
	}

	bootstrap, err := di.Resolve[bootstrap.Service](container)
	require.NoError(t, err)

	err = bootstrap.Execute(req)
	require.NoError(t, err)

	fs, err := di.Resolve[fs.FS](container)
	require.NoError(t, err)

	ok, err := fs.Exists(globalConfigFile)
	require.NoError(t, err)
	require.True(t, ok, globalConfigFile+" does not exist")

	ok, err = fs.Exists(versionedToolPath)
	require.NoError(t, err)
	require.True(t, ok, "versioned tool path: "+versionedToolPath+" does not exist")

	ok, err = fs.Exists(binDirectory)
	require.NoError(t, err)
	require.True(t, ok, binDirectory+" does not exist")
}

type FakeCliContext struct {
	stringMap map[string]string
}

func NewFakeCliContext(m map[string]string) config.CliContext {
	return &FakeCliContext{
		stringMap: m,
	}
}

func (f FakeCliContext) String(key string) string {
	return f.stringMap[key]
}

func (f FakeCliContext) IsSet(key string) bool {
	_, ok := f.stringMap[key]
	return ok
}
