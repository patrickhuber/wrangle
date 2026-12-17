package conformance

import (
	"testing"

	"github.com/patrickhuber/go-cross/arch"
	"github.com/patrickhuber/go-cross/platform"
	toolsv1 "github.com/patrickhuber/wrangle/internal/api/tools/v1"
	"github.com/patrickhuber/wrangle/internal/feed"
	"github.com/stretchr/testify/require"
)

type VersionRepositoryTester interface {
	CanGetSingleVersion(t *testing.T)
	CanCheckVersionExists(t *testing.T)
	CanListAllVersions(t *testing.T)
	CanAddVersion(t *testing.T, toolName, version string)
	CanUpdateVersionNumber(t *testing.T, toolName string, version string, newVersion string)
	CanAddTask(t *testing.T)
}

type versionRepositoryTester struct {
	repo feed.VersionRepository
}

func NewVersionRepositoryTester(repo feed.VersionRepository) VersionRepositoryTester {
	return &versionRepositoryTester{
		repo: repo,
	}
}

func (test *versionRepositoryTester) CanGetSingleVersion(t *testing.T) {
	toolName := "test"
	version := "1.0.0"
	v, err := test.repo.Get(toolName, version)
	require.NoError(t, err)
	require.NotNil(t, v)
}

func (test *versionRepositoryTester) CanCheckVersionExists(t *testing.T) {
	exists, err := test.repo.Exists("test", "1.0.0")
	require.NoError(t, err)
	require.True(t, exists)
	exists, err = test.repo.Exists("test", "9.9.9")
	require.NoError(t, err)
	require.False(t, exists)
	exists, err = test.repo.Exists("missing", "1.0.0")
	require.NoError(t, err)
	require.False(t, exists)
}

func (test *versionRepositoryTester) CanListAllVersions(t *testing.T) {
	toolName := "test"
	expectedCount := 3
	v, err := test.repo.List(toolName)
	require.NoError(t, err)
	require.NotNil(t, v)
	require.Equal(t, expectedCount, len(v))
}

func (test *versionRepositoryTester) CanAddVersion(t *testing.T, toolName, version string) {
	v := &toolsv1.Version{
		Version: version,
		Manifest: &toolsv1.Manifest{
			Tool: &toolsv1.ManifestTool{
				Name:    toolName,
				Version: version,
				Targets: []*toolsv1.ManifestTarget{
					{
						Platform:     platform.Linux,
						Architecture: arch.AMD64,
						Steps:        []*toolsv1.ManifestStep{},
					},
				},
			},
		},
	}
	err := test.repo.Save(toolName, v)
	require.NoError(t, err)
	v, err = test.repo.Get(toolName, version)
	require.NoError(t, err)
	require.Equal(t, version, v.Version)
}

func (test *versionRepositoryTester) CanUpdateVersionNumber(t *testing.T, toolName string, version string, newVersion string) {

	v, err := test.repo.Get(toolName, version)
	require.NoError(t, err)
	require.NotNil(t, v)

	v.Version = newVersion
	v.Manifest.Tool.Version = newVersion

	err = test.repo.Save(toolName, v)
	require.NoError(t, err)

	v, err = test.repo.Get(toolName, newVersion)
	require.NoError(t, err)
	require.Equal(t, newVersion, v.Version)
}

func (test *versionRepositoryTester) CanAddTask(t *testing.T) {
	toolName := "test"
	version := "1.0.0"

	v, err := test.repo.Get(toolName, version)
	require.NoError(t, err)

	require.NotNil(t, v)
	require.Equal(t, 3, len(v.Manifest.Tool.Targets))

	task := &toolsv1.ManifestStep{
		Action: "test",
		With:   map[string]any{},
	}
	target := v.Manifest.Tool.Targets[0]
	target.Steps = append(v.Manifest.Tool.Targets[0].Steps, task)

	err = test.repo.Save(toolName, v)
	require.NoError(t, err)

	v, err = test.repo.Get(toolName, version)
	require.NoError(t, err)
	require.Equal(t, 3, len(v.Manifest.Tool.Targets))
	require.Equal(t, 2, len(v.Manifest.Tool.Targets[0].Steps))
}
