package fs_test

import (
	"testing"

	"github.com/patrickhuber/go-cross"
	"github.com/patrickhuber/go-cross/arch"
	"github.com/patrickhuber/go-cross/platform"
	"github.com/patrickhuber/wrangle/internal/feed/conformance"
	feedfs "github.com/patrickhuber/wrangle/internal/feed/fs"
	"github.com/stretchr/testify/require"
)

func TestVersionRepository(t *testing.T) {
	t.Run("checks whether a version exists", func(t *testing.T) {
		Setup(t).CanCheckVersionExists(t)
	})
	t.Run("can list all versions", func(t *testing.T) {
		tester := Setup(t)
		tester.CanListAllVersions(t)
	})
	t.Run("can get single version", func(t *testing.T) {
		tester := Setup(t)
		tester.CanGetSingleVersion(t)
	})
	t.Run("can update ", func(t *testing.T) {
		tester := Setup(t)
		tester.CanUpdateVersionNumber(t, "test", "1.0.0", "2.0.0")
	})
	t.Run("can add task", func(t *testing.T) {
		tester := Setup(t)
		tester.CanAddTask(t)
	})
	t.Run("can", func(t *testing.T) {
		tester := Setup(t)
		tester.CanAddVersion(t, "test", "2.0.0")
	})
}

func TestVersionRepositoryUsesToolManifest(t *testing.T) {
	target := cross.NewTest(platform.Linux, arch.AMD64)
	filesystem, path := target.FS(), target.Path()
	root := "/opt/wrangle/feed"
	repo := feedfs.NewVersionRepository(filesystem, path, root)
	item := conformance.GetItemList()[0]
	version := item.Tool.Versions[0]
	require.NoError(t, repo.Save(item.Tool.Name, version))
	file := path.Join(root, item.Tool.Name, version.Version, "tool.yml")
	data, err := filesystem.ReadFile(file)
	require.NoError(t, err)
	require.Contains(t, string(data), "tool:")
	require.NotContains(t, string(data), "package:")
	loaded, err := repo.Get(item.Tool.Name, version.Version)
	require.NoError(t, err)
	require.Equal(t, version.Manifest.Tool.Name, loaded.Manifest.Tool.Name)
}

func Setup(t *testing.T) conformance.VersionRepositoryTester {
	h := cross.NewTest(platform.Linux, arch.AMD64)
	fs := h.FS()
	path := h.Path()
	workingDirectory := "/opt/wrangle/feed"
	repo := feedfs.NewVersionRepository(fs, path, workingDirectory)
	items := conformance.GetItemList()
	for _, item := range items {
		for _, version := range item.Tool.Versions {
			err := repo.Save(item.Tool.Name, version)
			require.NoError(t, err)
		}
	}
	tester := conformance.NewVersionRepositoryTester(repo)
	return tester
}
