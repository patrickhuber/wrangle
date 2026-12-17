package feed_test

import (
	"bytes"
	"testing"

	"github.com/google/go-github/v62/github"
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
		client := &githubrelease.FakeGitHub{Releases: []*github.RepositoryRelease{
			{TagName: &oldTag}, {TagName: &newTag},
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
		fakeReleases := []*github.RepositoryRelease{
			{TagName: &v110},
			{TagName: &v100},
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

func TestUpdateToolsPrereleases(t *testing.T) {
	tests := []struct {
		name        string
		state       string
		setting     string
		releases    []*github.RepositoryRelease
		existing    map[string]string
		wantState   string
		wantCreated []string
		wantMissing []string
		wantWarning string
	}{
		{
			name:  "default includes prereleases without changing latest",
			state: "1.0.0",
			releases: []*github.RepositoryRelease{
				{TagName: github.String("v1.1.0")},
				{TagName: github.String("v2.0.0-rc.1")},
				{TagName: github.String("v1.2.0"), Prerelease: github.Bool(true)},
			},
			wantState:   "1.1.0",
			wantCreated: []string{"1.1.0", "2.0.0-rc.1", "1.2.0"},
		},
		{
			name:    "exclusion respects both prerelease signals and preserves existing manifests",
			state:   "1.0.0",
			setting: "  include_prereleases: false\n",
			releases: []*github.RepositoryRelease{
				{TagName: github.String("v1.1.0+build.1")},
				{TagName: github.String("v2.0.0-rc.1")},
				{TagName: github.String("v1.2.0"), Prerelease: github.Bool(true)},
			},
			existing:    map[string]string{"2.0.0-rc.1": "existing prerelease"},
			wantState:   "1.1.0+build.1",
			wantCreated: []string{"1.1.0+build.1"},
			wantMissing: []string{"1.2.0"},
		},
		{
			name:    "migrates prerelease state to an older stable release",
			state:   "2.0.0-rc.1",
			setting: "  include_prereleases: false\n",
			releases: []*github.RepositoryRelease{
				{TagName: github.String("v1.9.0")},
				{TagName: github.String("v2.0.0-rc.1")},
			},
			wantState:   "1.9.0",
			wantCreated: []string{"1.9.0"},
			wantMissing: []string{"2.0.0-rc.1"},
		},
		{
			name:  "migrates state flagged prerelease by github",
			state: "2.0",
			releases: []*github.RepositoryRelease{
				{TagName: github.String("v1.9.0")},
				{TagName: github.String("v2.0.0"), Prerelease: github.Bool(true)},
			},
			existing:    map[string]string{"2.0.0": "existing prerelease"},
			wantState:   "1.9.0",
			wantCreated: []string{"1.9.0"},
		},
		{
			name:  "first run creates latest stable only",
			state: "",
			releases: []*github.RepositoryRelease{
				{TagName: github.String("v1.0.0")},
				{TagName: github.String("v1.1.0")},
				{TagName: github.String("v2.0.0-rc.1")},
			},
			wantState:   "1.1.0",
			wantCreated: []string{"1.1.0"},
			wantMissing: []string{"1.0.0", "2.0.0-rc.1"},
		},
		{
			name:        "prerelease-only repository leaves existing state intact",
			state:       "2.0.0-rc.1",
			releases:    []*github.RepositoryRelease{{TagName: github.String("v2.0.0-rc.1")}},
			wantState:   "2.0.0-rc.1",
			wantMissing: []string{"2.0.0-rc.1"},
			wantWarning: "no stable matching release",
		},
		{
			name:        "prerelease-only first run does not create state",
			releases:    []*github.RepositoryRelease{{TagName: github.String("v0.0.0-alpha")}},
			wantMissing: []string{"0.0.0-alpha"},
			wantWarning: "no stable matching release",
		},
	}

	testProgressAndPromotion := func(t *testing.T) {
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs, path := h.FS(), h.Path()
		logger := log.Memory()
		root := "/opt/wrangle"
		dir := path.Join(root, "feed", "testpkg")
		require.NoError(t, fs.MkdirAll(dir, 0755))
		require.NoError(t, fs.WriteFile(path.Join(dir, "resource.yml"), []byte("resource:\n  name: github-release\n  type: github-release\n  source:\n    owner: test\n    repository: test\n"), 0644))
		require.NoError(t, fs.WriteFile(path.Join(dir, "platforms.yml"), []byte("platforms: []\n"), 0644))
		require.NoError(t, fs.WriteFile(path.Join(dir, "template.yml"), []byte("tool:\n  name: testpkg\n  version: '{{ .version }}'\n"), 0644))
		require.NoError(t, fs.WriteFile(path.Join(dir, "state.yml"), []byte("version: 1.9.0\n"), 0644))
		preview := &github.RepositoryRelease{TagName: github.String("v2.0.0"), Prerelease: github.Bool(true)}
		client := &githubrelease.FakeGitHub{Releases: []*github.RepositoryRelease{
			{TagName: github.String("v1.9.0")}, preview,
		}}
		provider := githubrelease.NewProviderWithClientFactory(func(string) githubrelease.GitHub { return client }, logger)
		updater := feed.NewUpdateTools(feedfs.NewLocalServiceFactory(fs, path, logger), resource.NewFactory(provider), newInterpolator(h.Env(), configv1.Config{}), logger)
		request := &feed.UpdateToolsRequest{Directory: root}

		response, err := updater.Execute(request)
		require.NoError(t, err)
		require.Equal(t, 2, response.Updated) // repairs the missing stable manifest and adds the preview
		previewPath := path.Join(dir, "2.0.0", "tool.yml")
		require.NoError(t, fs.WriteFile(previewPath, []byte("preserve existing manifest"), 0644))
		response, err = updater.Execute(request)
		require.NoError(t, err)
		require.Zero(t, response.Updated)

		client.Releases = append(client.Releases, &github.RepositoryRelease{TagName: github.String("v1.9.1")})
		response, err = updater.Execute(request)
		require.NoError(t, err)
		require.Equal(t, 1, response.Updated)
		state, err := fs.ReadFile(path.Join(dir, "state.yml"))
		require.NoError(t, err)
		require.Contains(t, string(state), "1.9.1")

		preview.Prerelease = github.Bool(false)
		response, err = updater.Execute(request)
		require.NoError(t, err)
		require.Zero(t, response.Updated)
		state, err = fs.ReadFile(path.Join(dir, "state.yml"))
		require.NoError(t, err)
		require.Contains(t, string(state), "2.0.0")
		manifest, err := fs.ReadFile(previewPath)
		require.NoError(t, err)
		require.Equal(t, "preserve existing manifest", string(manifest))

		resourcePath := path.Join(dir, "resource.yml")
		require.NoError(t, fs.WriteFile(resourcePath, []byte("resource:\n  name: github-release\n  type: github-release\n  include_prereleases: false\n  source:\n    owner: test\n    repository: test\n"), 0644))
		client.Releases = append(client.Releases,
			&github.RepositoryRelease{TagName: github.String("v1.99.0-rc.1")},
			&github.RepositoryRelease{TagName: github.String("v2.1.0-rc.1")},
		)
		response, err = updater.Execute(request)
		require.NoError(t, err)
		require.Zero(t, response.Updated)

		require.NoError(t, fs.WriteFile(resourcePath, []byte("resource:\n  name: github-release\n  type: github-release\n  include_prereleases: true\n  source:\n    owner: test\n    repository: test\n"), 0644))
		response, err = updater.Execute(request)
		require.NoError(t, err)
		require.Equal(t, 1, response.Updated)
		exists, err := fs.Exists(path.Join(dir, "2.1.0-rc.1", "tool.yml"))
		require.NoError(t, err)
		require.True(t, exists)
		exists, err = fs.Exists(path.Join(dir, "1.99.0-rc.1", "tool.yml"))
		require.NoError(t, err)
		require.False(t, exists)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := cross.NewTest(platform.Linux, arch.AMD64)
			fs, path := h.FS(), h.Path()
			var logs bytes.Buffer
			logger := log.MemoryWith(&logs, log.WithLevel(log.TraceLevel))
			root := "/opt/wrangle"
			dir := path.Join(root, "feed", "testpkg")
			require.NoError(t, fs.MkdirAll(dir, 0755))
			require.NoError(t, fs.WriteFile(path.Join(dir, "resource.yml"), []byte("resource:\n  name: github-release\n  type: github-release\n"+tt.setting+"  source:\n    owner: test\n    repository: test\n"), 0644))
			require.NoError(t, fs.WriteFile(path.Join(dir, "platforms.yml"), []byte("platforms: []\n"), 0644))
			require.NoError(t, fs.WriteFile(path.Join(dir, "template.yml"), []byte("tool:\n  name: testpkg\n  version: '{{ .version }}'\n"), 0644))
			if tt.state != "" {
				require.NoError(t, fs.WriteFile(path.Join(dir, "state.yml"), []byte("version: '"+tt.state+"'\n"), 0644))
			}
			for version, content := range tt.existing {
				require.NoError(t, fs.MkdirAll(path.Join(dir, version), 0755))
				require.NoError(t, fs.WriteFile(path.Join(dir, version, "tool.yml"), []byte(content), 0644))
			}
			client := &githubrelease.FakeGitHub{Releases: tt.releases}
			provider := githubrelease.NewProviderWithClientFactory(func(string) githubrelease.GitHub { return client }, logger)
			updater := feed.NewUpdateTools(feedfs.NewLocalServiceFactory(fs, path, logger), resource.NewFactory(provider), newInterpolator(h.Env(), configv1.Config{}), logger)

			response, err := updater.Execute(&feed.UpdateToolsRequest{Directory: root})
			require.NoError(t, err)
			require.Equal(t, len(tt.wantCreated), response.Updated)
			stateExists, err := fs.Exists(path.Join(dir, "state.yml"))
			require.NoError(t, err)
			require.Equal(t, tt.wantState != "", stateExists)
			if tt.wantState != "" {
				state, err := fs.ReadFile(path.Join(dir, "state.yml"))
				require.NoError(t, err)
				require.Contains(t, string(state), tt.wantState)
			}
			for _, version := range tt.wantCreated {
				manifest, err := fs.ReadFile(path.Join(dir, version, "tool.yml"))
				require.NoError(t, err)
				require.Contains(t, string(manifest), version)
			}
			for _, version := range tt.wantMissing {
				exists, err := fs.Exists(path.Join(dir, version, "tool.yml"))
				require.NoError(t, err)
				require.False(t, exists, version)
			}
			for version, content := range tt.existing {
				manifest, err := fs.ReadFile(path.Join(dir, version, "tool.yml"))
				require.NoError(t, err)
				require.Equal(t, content, string(manifest))
			}
			if tt.wantWarning != "" {
				require.Contains(t, logs.String(), tt.wantWarning)
			}
		})
	}
	t.Run("progress and promotion", testProgressAndPromotion)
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

func (fakeResource) Versions() ([]resource.Version, error) {
	return []resource.Version{{ID: "1.0.0"}, {ID: "1.1.0"}}, nil
}
