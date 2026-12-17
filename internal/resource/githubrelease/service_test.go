package githubrelease_test

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/google/go-github/v62/github"
	"github.com/patrickhuber/go-log"
	"github.com/patrickhuber/wrangle/internal/resource/githubrelease"
	"github.com/stretchr/testify/require"
)

func TestService(t *testing.T) {
	setup := func(versions []string) githubrelease.Service {
		releases := []*github.RepositoryRelease{}
		for i := range versions {
			version := versions[i]
			releases = append(releases, &github.RepositoryRelease{TagName: &version})
		}
		client := &githubrelease.FakeGitHub{Releases: releases}
		return githubrelease.NewService(client, log.Memory())
	}
	t.Run("check when releases", func(t *testing.T) {
		versions := []string{"v1.0.0", "v2.0.0"}
		service := setup(versions)
		request := &githubrelease.CheckRequest{}
		response, err := service.Check(request)
		require.NoError(t, err)
		require.NotNil(t, response.Versions)
		require.Equal(t, 2, len(response.Versions))
	})
	t.Run("returns greater", func(t *testing.T) {
		versions := []string{"v1.10.0", "v1.10.1", "v1.11.0", "v1.11.1"}

		service := setup(versions)
		request := &githubrelease.CheckRequest{
			Version: githubrelease.Version{
				ID: "1.10.1",
			},
		}
		response, err := service.Check(request)
		require.NoError(t, err)
		require.NotNil(t, response.Versions)
		require.Equal(t, 3, len(response.Versions))
	})
	t.Run("returns current release", func(t *testing.T) {
		versions := []string{"v1.10.0", "v1.10.1", "v1.11.0", "v1.11.1"}
		service := setup(versions)
		request := &githubrelease.CheckRequest{
			Version: githubrelease.Version{
				ID: "1.11.1",
			},
		}
		response, err := service.Check(request)
		require.NoError(t, err)
		require.NotNil(t, response.Versions)
		require.Equal(t, 1, len(response.Versions))
		require.Equal(t, "1.11.1", response.Versions[0].ID)
	})
	t.Run("extracts versions from prefixed tags", func(t *testing.T) {
		service := setup([]string{"jq-1.5", "jq-1.6", "jq-1.7rc2", "jq-1.8.1", "jq-2.0.0-rc1", "jq-invalid"})
		response, err := service.Check(&githubrelease.CheckRequest{
			Source: githubrelease.Source{
				VersionRegex: `[0-9]+\.[0-9]+(\.[0-9]+)?`,
			},
			Version: githubrelease.Version{ID: "1.6"},
		})
		require.NoError(t, err)
		require.Equal(t, []*githubrelease.Version{{ID: "1.6"}, {ID: "1.8.1"}}, response.Versions)
	})
	t.Run("applies tag filter separately from version extraction", func(t *testing.T) {
		service := setup([]string{"jq-1.8.1", "other-1.9.0"})
		response, err := service.Check(&githubrelease.CheckRequest{
			Source: githubrelease.Source{
				TagFilter:    `^jq-`,
				VersionRegex: `[0-9]+\.[0-9]+\.[0-9]+`,
			},
		})
		require.NoError(t, err)
		require.Equal(t, []*githubrelease.Version{{ID: "1.8.1"}}, response.Versions)
	})
	t.Run("preserves prerelease in parseable tags", func(t *testing.T) {
		service := setup([]string{"v1.2.3-rc1"})
		response, err := service.Check(&githubrelease.CheckRequest{
			Source: githubrelease.Source{
				VersionRegex: `[0-9]+\.[0-9]+\.[0-9]+`,
			},
		})
		require.NoError(t, err)
		require.Equal(t, []*githubrelease.Version{{ID: "1.2.3-rc1", Prerelease: true}}, response.Versions)
	})
	t.Run("extracts a prefixed prerelease when the regex includes its suffix", func(t *testing.T) {
		service := setup([]string{"jq-1.8.1-rc1"})
		response, err := service.Check(&githubrelease.CheckRequest{
			Source: githubrelease.Source{
				VersionRegex: `[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?`,
			},
		})
		require.NoError(t, err)
		require.Equal(t, []*githubrelease.Version{{ID: "1.8.1-rc1", Prerelease: true}}, response.Versions)
	})
}

func TestServiceSkipsMissingRepository(t *testing.T) {
	client := &githubrelease.FakeGitHub{
		Err: &github.ErrorResponse{
			Response: &http.Response{StatusCode: http.StatusNotFound},
		},
	}

	var output bytes.Buffer
	service := githubrelease.NewService(client, log.MemoryWith(&output, log.WithLevel(log.TraceLevel)))

	response, err := service.Check(&githubrelease.CheckRequest{
		Source: githubrelease.Source{
			Owner:      "discontinued",
			Repository: "project",
		},
	})
	require.NoError(t, err)
	require.Empty(t, response.Versions)
	require.Contains(t, output.String(), "repository not found (404)")
}

func TestServiceClassifiesReleases(t *testing.T) {
	client := &githubrelease.FakeGitHub{Releases: []*github.RepositoryRelease{
		{TagName: github.String("v1.0.0"), Prerelease: github.Bool(true)},
		{TagName: github.String("v2.0.0-rc.1"), Prerelease: github.Bool(false)},
		{TagName: github.String("v1.1.0+build.1")},
		{TagName: github.String("v0.0.0-alpha")},
		{TagName: github.String("v3.0.0"), Draft: github.Bool(true)},
	}}
	service := githubrelease.NewService(client, log.Memory())
	response, err := service.Check(&githubrelease.CheckRequest{})
	require.NoError(t, err)
	require.Equal(t, []*githubrelease.Version{
		{ID: "1.0.0", Prerelease: true},
		{ID: "2.0.0-rc.1", Prerelease: true},
		{ID: "1.1.0+build.1"},
		{ID: "0.0.0-alpha", Prerelease: true},
	}, response.Versions)
}
