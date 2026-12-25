package feed_test

import (
	"testing"

	"github.com/patrickhuber/go-cross"
	"github.com/patrickhuber/go-cross/arch"
	"github.com/patrickhuber/go-cross/env"
	"github.com/patrickhuber/go-cross/platform"
	"github.com/patrickhuber/go-log"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/patrickhuber/wrangle/internal/feed"
	feedfs "github.com/patrickhuber/wrangle/internal/feed/fs"
	"github.com/patrickhuber/wrangle/internal/interpolate"
	"github.com/patrickhuber/wrangle/internal/resource"
	"github.com/patrickhuber/wrangle/internal/resource/githubrelease"
	"github.com/patrickhuber/wrangle/internal/vaults"
	environmentvault "github.com/patrickhuber/wrangle/internal/vaults/environment"
	"github.com/stretchr/testify/require"
)

func TestUpdateTools(t *testing.T) {
	t.Run("generates jq manifest from prefixed release tag", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs, path := h.FS(), h.Path()
		logger := log.Memory()
		root := "/opt/wrangle"
		dir := path.Join(root, "feed", "jq")
		require.NoError(t, fs.MkdirAll(dir, 0755))
		require.NoError(t, fs.WriteFile(path.Join(dir, "resource.yml"), []byte(`resource:
  name: github-release
  type: github-release
  source:
    owner: jqlang
    repository: jq
    version_regex: '[0-9]+\.[0-9]+(\.[0-9]+)?'
`), 0644))
		require.NoError(t, fs.WriteFile(path.Join(dir, "state.yml"), []byte("version: \"1.6\"\n"), 0644))
		require.NoError(t, fs.WriteFile(path.Join(dir, "platforms.yml"), []byte("platforms:\n- platform: linux\n  architectures: [amd64]\n"), 0644))
		require.NoError(t, fs.WriteFile(path.Join(dir, "template.yml"), []byte(`tool:
  name: jq
  version: "{{ .version }}"
  targets:
  - platform: linux
    architecture: amd64
    executables: [jq]
    steps:
    - action: download
      with:
        url: https://github.com/jqlang/jq/releases/download/jq-{{ .version }}/jq-linux64
        out: jq
`), 0644))
		oldTag, newTag := "jq-1.6", "jq-1.8.1"
		assetURL := "https://github.com/jqlang/jq/releases/download/jq-1.8.1/jq-linux64"
		digest := "sha256:0123456789abcdef"
		client := &githubrelease.FakeGitHub{Releases: []*githubrelease.Release{
			{TagName: oldTag},
			{TagName: newTag, Assets: []githubrelease.Asset{{
				Name:   "jq-linux64",
				URL:    assetURL,
				Digest: digest,
			}}},
		}}
		provider := githubrelease.NewProviderWithClientFactory(func(string) githubrelease.GitHub {
			return client
		}, logger)
		updater := feed.NewUpdateTools(
			feedfs.NewLocalServiceFactory(fs, path, logger),
			resource.NewFactory(provider),
			newInterpolator(h.Env(), configv1.Config{}),
			logger,
		)
		response, err := updater.Execute(&feed.UpdateToolsRequest{Directory: root, Tool: "jq"})
		require.NoError(t, err)
		require.Equal(t, 1, response.Updated)
		manifest, err := fs.ReadFile(path.Join(dir, "1.8.1", "tool.yml"))
		require.NoError(t, err)
		require.Contains(t, string(manifest), "releases/download/jq-1.8.1/jq-linux64")
		require.Contains(t, string(manifest), "sha256:0123456789abcdef")
		state, err := fs.ReadFile(path.Join(dir, "state.yml"))
		require.NoError(t, err)
		require.Contains(t, string(state), "1.8.1")
		exists, err := fs.Exists(path.Join(dir, "1.6.0", "tool.yml"))
		require.NoError(t, err)
		require.False(t, exists)
	})

	t.Run("generates new version from github release", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()
		path := h.Path()
		logger := log.Memory()
		rootDir := "/opt/wrangle"
		workDir := path.Join(rootDir, "feed")
		// Set up an item with resource config, state and template
		itemName := "testpkg"
		itemDir := workDir + "/" + itemName

		require.NoError(t, fs.MkdirAll(itemDir, 0755))
		require.NoError(t, fs.MkdirAll(path.Join(itemDir, "0.6"), 0755))
		require.NoError(t, fs.WriteFile(itemDir+"/resource.yml", []byte(`resource:
  name: github-release
  type: github-release
  source:
    owner: testowner
    repository: testrepo
    version_regex: '[0-9]+\.[0-9]+\.[0-9]+'
    access_token: ((GITHUB_TOKEN))
`), 0644))
		require.NoError(t, h.Env().Set("GITHUB_TOKEN", "test-token"))
		require.NoError(t, fs.WriteFile(itemDir+"/template.yml", []byte(`tool:
  name: testpkg
  version: {{ .version }}
  targets:
  {{ range .platforms -}}
  - platform: {{ .platform }}
    architecture: {{ index .architectures 0 }}
    steps:
    - action: download
      with:
        url: https://example.com/testpkg-{{ $.version }}.tar.gz
  {{ end -}}
`), 0644))
		require.NoError(t, fs.WriteFile(itemDir+"/platforms.yml", []byte(`platforms:
- platform: linux
  architectures:
  - amd64
`), 0644))

		// Set up fake GitHub releases (v1.0.0 already exists, v1.1.0 is new)
		v100 := "v1.0.0"
		v110 := "v1.1.0"
		fakeReleases := []*githubrelease.Release{
			{TagName: v110},
			{TagName: v100},
		}
		fakeGH := &githubrelease.FakeGitHub{Releases: fakeReleases}

		factory := feedfs.NewLocalServiceFactory(fs, path, logger)

		// Use a fake GitHub client factory that returns our fake client
		ghProvider := githubrelease.NewProviderWithClientFactory(func(token string) githubrelease.GitHub {
			require.Equal(t, "test-token", token)
			return fakeGH
		}, logger)
		resourceFactory := resource.NewFactory(ghProvider)

		interpolator := newInterpolator(h.Env(), configv1.Config{Spec: configv1.Spec{
			Vaults: []configv1.Vault{{Name: "env", Type: "env"}},
		}})
		updateSvc := feed.NewUpdateTools(factory, resourceFactory, interpolator, logger)

		otherDir := workDir + "/other"
		require.NoError(t, fs.MkdirAll(otherDir, 0755))
		require.NoError(t, fs.WriteFile(otherDir+"/resource.yml", []byte(`resource:
  name: github-release
  type: github-release
  source:
    access_token: ((MISSING_GITHUB_TOKEN))
`), 0644))
		template, err := fs.ReadFile(itemDir + "/template.yml")
		require.NoError(t, err)
		require.NoError(t, fs.WriteFile(otherDir+"/template.yml", template, 0644))
		platforms, err := fs.ReadFile(itemDir + "/platforms.yml")
		require.NoError(t, err)
		require.NoError(t, fs.WriteFile(otherDir+"/platforms.yml", platforms, 0644))

		resp, err := updateSvc.Execute(&feed.UpdateToolsRequest{Directory: rootDir, Tool: "testpkg"})
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.Equal(t, 1, resp.Updated)

		// Verify the new version file was created
		versionFile := workDir + "/testpkg/1.1.0/tool.yml"
		exists, err := fs.Exists(versionFile)
		require.NoError(t, err)
		require.True(t, exists, "version file should exist at %s", versionFile)
		exists, err = fs.Exists(workDir + "/other/1.1.0/tool.yml")
		require.NoError(t, err)
		require.False(t, exists)
		_, err = updateSvc.Execute(&feed.UpdateToolsRequest{Directory: rootDir, Tool: "missing"})
		require.ErrorContains(t, err, "not found")
		exists, err = fs.Exists(workDir + "/testpkg/1.0.0/tool.yml")
		require.NoError(t, err)
		require.False(t, exists, "only the latest version should be generated without state")

		// Verify state was updated
		stateData, err := fs.ReadFile(itemDir + "/state.yml")
		require.NoError(t, err)
		require.Contains(t, string(stateData), "1.1.0")

		require.NoError(t, fs.WriteFile(itemDir+"/resource.yml", []byte(`resource:
  name: github-release
  type: github-release
  source:
    owner: testowner
    repository: testrepo
    version_regex: '[0-9]+\.[0-9]+\.[0-9]+'
    access_token: ((MISSING_GITHUB_TOKEN))
`), 0644))
		_, err = updateSvc.Execute(&feed.UpdateToolsRequest{Directory: rootDir, Tool: "testpkg"})
		require.ErrorContains(t, err, "MISSING_GITHUB_TOKEN")
	})

	t.Run("uses the registered resource provider", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()
		path := h.Path()
		logger := log.Memory()
		rootDir := "/opt/wrangle"
		workDir := path.Join(rootDir, "feed")
		itemDir := workDir + "/testpkg"

		require.NoError(t, fs.MkdirAll(itemDir, 0755))
		require.NoError(t, fs.WriteFile(itemDir+"/resource.yml", []byte(`resource:
  name: test-resource
  type: test-resource
  source: {}
`), 0644))
		require.NoError(t, fs.WriteFile(itemDir+"/state.yml", []byte("version: 1.0.0\n"), 0644))
		require.NoError(t, fs.WriteFile(itemDir+"/template.yml", []byte(`tool:
  name: testpkg
  version: {{ .version }}
  targets:
  {{ range .platforms -}}
  - platform: {{ .platform }}
    architecture: {{ index .architectures 0 }}
  {{ end -}}
`), 0644))
		require.NoError(t, fs.WriteFile(itemDir+"/platforms.yml", []byte(`platforms:
- platform: linux
  architectures:
  - amd64
`), 0644))

		feedFactory := feedfs.NewLocalServiceFactory(fs, path, logger)
		resourceFactory := resource.NewFactory(fakeResourceProvider{})
		updateSvc := feed.NewUpdateTools(feedFactory, resourceFactory, newInterpolator(h.Env(), configv1.Config{}), logger)

		resp, err := updateSvc.Execute(&feed.UpdateToolsRequest{Directory: rootDir})
		require.NoError(t, err)
		require.Equal(t, 1, resp.Updated)

		exists, err := fs.Exists(itemDir + "/1.1.0/tool.yml")
		require.NoError(t, err)
		require.True(t, exists)
	})

	t.Run("skips item without resource config", func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := h.FS()
		path := h.Path()
		logger := log.Memory()
		rootDir := "/opt/wrangle"
		workDir := path.Join(rootDir, "feed")
		// Set up an item without a resource config
		itemName := "noresource"
		itemDir := workDir + "/" + itemName
		require.NoError(t, fs.MkdirAll(itemDir, 0755))
		require.NoError(t, fs.WriteFile(itemDir+"/state.yml", []byte("version: 1.0.0\n"), 0644))
		require.NoError(t, fs.WriteFile(itemDir+"/template.yml", []byte(""), 0644))
		require.NoError(t, fs.WriteFile(itemDir+"/platforms.yml", []byte(""), 0644))

		factory := feedfs.NewLocalServiceFactory(fs, path, logger)
		resourceFactory := resource.NewFactory()

		updateSvc := feed.NewUpdateTools(factory, resourceFactory, newInterpolator(h.Env(), configv1.Config{}), logger)
		resp, err := updateSvc.Execute(&feed.UpdateToolsRequest{Directory: rootDir})
		require.NoError(t, err)
		require.Equal(t, 0, resp.Updated)
	})
}

func newInterpolator(environment env.Environment, cfg configv1.Config) interpolate.Service {
	configuration := config.NewMock(cfg)
	registry := vaults.NewRegistry([]vaults.Factory{
		environmentvault.NewFactory(environment),
	})
	return interpolate.NewService(configuration, vaults.NewService(configuration, registry))
}

type fakeResourceProvider struct{}

func (fakeResourceProvider) Type() string {
	return "test-resource"
}

func (fakeResourceProvider) Create(resource.Config) (resource.Resource, error) {
	return fakeResource{}, nil
}

type fakeResource struct{}

func (fakeResource) Type() string {
	return "test-resource"
}

func (fakeResource) Name() string {
	return "test-resource"
}

func (fakeResource) Versions(string) ([]string, error) {
	return []string{"1.0.0", "1.1.0"}, nil
}
