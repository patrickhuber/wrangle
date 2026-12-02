package install_test

import (
	"fmt"
	"testing"

	"github.com/patrickhuber/go-cross"
	"github.com/patrickhuber/go-cross/arch"
	"github.com/patrickhuber/go-cross/platform"
	"github.com/patrickhuber/go-log"
	"github.com/patrickhuber/wrangle/internal/actions"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	toolsv1 "github.com/patrickhuber/wrangle/internal/api/tools/v1"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/patrickhuber/wrangle/internal/feed"
	feedmemory "github.com/patrickhuber/wrangle/internal/feed/memory"
	"github.com/patrickhuber/wrangle/internal/fixtures"
	"github.com/patrickhuber/wrangle/internal/global"
	"github.com/patrickhuber/wrangle/internal/install"
	"github.com/patrickhuber/wrangle/internal/oldfile"
	"github.com/patrickhuber/wrangle/internal/restore"
	"github.com/patrickhuber/wrangle/internal/shim"
	"github.com/stretchr/testify/require"
)

func TestInstall(t *testing.T) {
	type toolTest struct {
		name    string
		version string
	}
	type fileTest struct {
		platform platform.Platform
	}
	files := []fileTest{
		{
			platform: platform.Windows,
		},
		{
			platform: platform.Linux,
		},
		{
			platform: platform.Darwin,
		},
	}
	tools := []toolTest{
		{
			name:    "test",
			version: "latest",
		},
		{
			name:    "test",
			version: "1.0.0",
		},
	}
	for _, f := range files {
		for _, p := range tools {
			t.Run(fmt.Sprintf("%s_%s_%s", f.platform.String(), p.name, p.version), func(t *testing.T) {
				RunInstallTest(t, p.name, p.version, f.platform)
			})
		}
	}
}

func RunInstallTest(t *testing.T,
	toolName string,
	toolVersion string,
	plat platform.Platform) {

	target := cross.NewTest(plat, arch.AMD64)
	err := fixtures.Apply(target.OS(), target.FS(), target.Env())
	require.NoError(t, err)

	root, err := config.GetRoot(target.Env(), target.Path(), plat)
	require.NoError(t, err)

	toolsDir := config.GetDefaultToolsPath(target.Path(), root)
	appName, err := config.GetAppName("test", plat)
	require.NoError(t, err)

	actualToolVersion := toolVersion
	if actualToolVersion == "latest" {
		actualToolVersion = "1.0.0"
	}

	cfg := configv1.Config{
		Spec: configv1.Spec{
			Environment: map[string]string{
				global.EnvTools: toolsDir,
			},
			Feeds: []configv1.Feed{
				{
					Name: feedmemory.ProviderType,
					Type: feedmemory.ProviderType,
				},
			},
		},
	}

	metadataProvider := actions.NewMetadataProvider(target.Path())
	logger := log.Default(log.WithLevel(log.DebugLevel))
	configuration := config.NewMock(cfg)
	oldFiles := oldfile.NewManager(target.FS(), target.Path())
	shimService := shim.NewService(target.FS(), target.Path(), configuration, oldFiles, logger)

	service := install.NewService(
		target.FS(),
		feed.NewServiceFactory(feedmemory.NewProvider(logger, []*feed.Item{
			{
				State: &feed.State{
					LatestVersion: actualToolVersion,
				},
				Tool: &toolsv1.Tool{
					Name: toolName,
					Versions: []*toolsv1.Version{
						{
							Version: actualToolVersion,
							Manifest: &toolsv1.Manifest{
								Tool: &toolsv1.ManifestTool{
									Name:    toolName,
									Version: actualToolVersion,
									Targets: []*toolsv1.ManifestTarget{
										{
											Platform:     plat,
											Architecture: arch.AMD64,
											Steps: []*toolsv1.ManifestStep{
												{
													Action: "move",
													With: map[string]any{
														"source":      appName,
														"destination": appName,
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		}...)),
		actions.NewRunner(
			actions.NewFactory(
				actions.NewMoveProvider(target.FS(), target.Path(), logger),
			)),
		target.OS(),
		configuration,
		metadataProvider,
		target.Path(),
		oldFiles,
		shimService,
		target.Console(),
		logger)

	req := &install.Request{
		Tool:    toolName,
		Version: toolVersion,
	}

	// write out tool file
	metadata := metadataProvider.Get(&cfg, toolName, actualToolVersion)
	toolVersionFileLocation := target.Path().Join(metadata.ToolVersionPath, appName)
	target.FS().WriteFile(toolVersionFileLocation, []byte("test"), 0644)

	err = service.Execute(req)
	require.NoError(t, err)

	fs := target.FS()

	ok, err := fs.Exists(toolVersionFileLocation)
	require.NoError(t, err)
	require.True(t, ok, "file '%s' not found", toolVersionFileLocation)
}

func TestInstallWithForce(t *testing.T) {
	type test struct {
		name     string
		platform platform.Platform
		force    bool
	}
	tests := []test{
		{
			name:     "Windows_NoForce",
			platform: platform.Windows,
			force:    false,
		},
		{
			name:     "Windows_WithForce",
			platform: platform.Windows,
			force:    true,
		},
		{
			name:     "Linux_NoForce",
			platform: platform.Linux,
			force:    false,
		},
		{
			name:     "Linux_WithForce",
			platform: platform.Linux,
			force:    true,
		},
		{
			name:     "Darwin_NoForce",
			platform: platform.Darwin,
			force:    false,
		},
		{
			name:     "Darwin_WithForce",
			platform: platform.Darwin,
			force:    true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			RunInstallWithForceTest(t, test.platform, test.force)
		})
	}
}

func RunInstallWithForceTest(t *testing.T, plat platform.Platform, force bool) {
	toolName := "test"
	toolVersion := "1.0.0"

	target := cross.NewTest(plat, arch.AMD64)
	err := fixtures.Apply(target.OS(), target.FS(), target.Env())
	require.NoError(t, err)

	root, err := config.GetRoot(target.Env(), target.Path(), plat)
	require.NoError(t, err)

	toolsDir := config.GetDefaultToolsPath(target.Path(), root)
	appName, err := config.GetAppName("test", plat)
	require.NoError(t, err)

	cfg := configv1.Config{
		Spec: configv1.Spec{
			Environment: map[string]string{
				global.EnvTools: toolsDir,
			},
			Feeds: []configv1.Feed{
				{
					Name: feedmemory.ProviderType,
					Type: feedmemory.ProviderType,
				},
			},
		},
	}

	metadataProvider := actions.NewMetadataProvider(target.Path())
	logger := log.Default(log.WithLevel(log.DebugLevel))
	configuration := config.NewMock(cfg)
	oldFiles := oldfile.NewManager(target.FS(), target.Path())
	shimService := shim.NewService(target.FS(), target.Path(), configuration, oldFiles, logger)

	service := install.NewService(
		target.FS(),
		feed.NewServiceFactory(feedmemory.NewProvider(logger, []*feed.Item{
			{
				State: &feed.State{
					LatestVersion: toolVersion,
				},
				Tool: &toolsv1.Tool{
					Name: toolName,
					Versions: []*toolsv1.Version{
						{
							Version: toolVersion,
							Manifest: &toolsv1.Manifest{
								Tool: &toolsv1.ManifestTool{
									Name:    toolName,
									Version: toolVersion,
									Targets: []*toolsv1.ManifestTarget{
										{
											Platform:     plat,
											Architecture: arch.AMD64,
											Steps: []*toolsv1.ManifestStep{
												{
													Action: "move",
													With: map[string]any{
														"source":      appName,
														"destination": appName,
													},
												},
											},
											Executables: []string{appName},
										},
									},
								},
							},
						},
					},
				},
			},
		}...)),
		actions.NewRunner(
			actions.NewFactory(
				actions.NewMoveProvider(target.FS(), target.Path(), logger),
			)),
		target.OS(),
		configuration,
		metadataProvider,
		target.Path(),
		oldFiles,
		shimService,
		target.Console(),
		logger)

	// First installation - create the tool version directory and file
	metadata := metadataProvider.Get(&cfg, toolName, toolVersion)
	toolVersionFileLocation := target.Path().Join(metadata.ToolVersionPath, appName)

	// Create the directory structure
	err = target.FS().MkdirAll(metadata.ToolVersionPath, 0755)
	require.NoError(t, err)

	// Write initial file
	err = target.FS().WriteFile(toolVersionFileLocation, []byte("initial content"), 0644)
	require.NoError(t, err)

	// Second installation attempt
	req := &install.Request{
		Tool:    toolName,
		Version: toolVersion,
		Force:   force,
	}

	err = service.Execute(req)
	require.NoError(t, err)

	// Verify file still exists
	ok, err := target.FS().Exists(toolVersionFileLocation)
	require.NoError(t, err)
	require.True(t, ok, "file '%s' not found", toolVersionFileLocation)
}

func TestInstallDoesNotUpdateLocalConfig(t *testing.T) {
	platforms := []platform.Platform{
		platform.Linux,
		platform.Darwin,
		platform.Windows,
	}
	for _, plat := range platforms {
		t.Run(plat.String(), func(t *testing.T) {
			runInstallDoesNotUpdateLocalConfigTest(t, plat)
		})
	}
}

func runInstallDoesNotUpdateLocalConfigTest(t *testing.T, plat platform.Platform) {
	toolName := "test"
	toolVersion := "1.0.0"

	target := cross.NewTest(plat, arch.AMD64)
	err := fixtures.Apply(target.OS(), target.FS(), target.Env())
	require.NoError(t, err)

	root, err := config.GetRoot(target.Env(), target.Path(), plat)
	require.NoError(t, err)

	toolsDir := config.GetDefaultToolsPath(target.Path(), root)
	appName, err := config.GetAppName("test", plat)
	require.NoError(t, err)

	cfg := configv1.Config{
		Spec: configv1.Spec{
			Environment: map[string]string{
				global.EnvTools: toolsDir,
			},
			Feeds: []configv1.Feed{
				{
					Name: feedmemory.ProviderType,
					Type: feedmemory.ProviderType,
				},
			},
		},
	}

	metadataProvider := actions.NewMetadataProvider(target.Path())
	logger := log.Default(log.WithLevel(log.DebugLevel))
	configuration := config.NewMock(cfg)
	oldFiles := oldfile.NewManager(target.FS(), target.Path())
	shimService := shim.NewService(target.FS(), target.Path(), configuration, oldFiles, logger)

	service := install.NewService(
		target.FS(),
		feed.NewServiceFactory(feedmemory.NewProvider(logger, []*feed.Item{
			{
				State: &feed.State{
					LatestVersion: toolVersion,
				},
				Tool: &toolsv1.Tool{
					Name: toolName,
					Versions: []*toolsv1.Version{
						{
							Version: toolVersion,
							Manifest: &toolsv1.Manifest{
								Tool: &toolsv1.ManifestTool{
									Name:    toolName,
									Version: toolVersion,
									Targets: []*toolsv1.ManifestTarget{
										{
											Platform:     plat,
											Architecture: arch.AMD64,
											Steps: []*toolsv1.ManifestStep{
												{
													Action: "move",
													With: map[string]any{
														"source":      appName,
														"destination": appName,
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		}...)),
		actions.NewRunner(
			actions.NewFactory(
				actions.NewMoveProvider(target.FS(), target.Path(), logger),
			)),
		target.OS(),
		configuration,
		metadataProvider,
		target.Path(),
		oldFiles,
		shimService,
		target.Console(),
		logger)

	// write out tool file
	metadata := metadataProvider.Get(&cfg, toolName, toolVersion)
	toolVersionFileLocation := target.Path().Join(metadata.ToolVersionPath, appName)
	target.FS().WriteFile(toolVersionFileLocation, []byte("test"), 0644)

	// write out a local wrangle config file in the working directory
	workDir, err := target.OS().WorkingDirectory()
	require.NoError(t, err)
	localConfigFile := target.Path().Join(workDir, global.LocalConfigurationFileName)
	localCfg := configv1.Config{
		ApiVersion: configv1.ApiVersion,
		Kind:       configv1.Kind,
		Spec: configv1.Spec{
			Tools: []configv1.Tool{{Name: toolName, Version: "latest"}},
		},
	}
	err = config.WriteFile(target.FS(), localConfigFile, localCfg)
	require.NoError(t, err)
	before, err := target.FS().ReadFile(localConfigFile)
	require.NoError(t, err)

	req := &install.Request{
		Tool:    toolName,
		Version: toolVersion,
		Force:   true,
	}
	err = service.Execute(req)
	require.NoError(t, err)

	after, err := target.FS().ReadFile(localConfigFile)
	require.NoError(t, err)
	require.Equal(t, before, after)

	cfg.Spec.Tools = []configv1.Tool{{Name: toolName, Version: "latest"}}
	restoreService := restore.NewService(config.NewMock(cfg), service, logger)
	require.NoError(t, restoreService.Execute(&restore.Request{Force: true}))
	after, err = target.FS().ReadFile(localConfigFile)
	require.NoError(t, err)
	require.Equal(t, before, after)
}
