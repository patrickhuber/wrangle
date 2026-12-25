package git_test

import (
	"testing"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-billy/v5/util"
	"github.com/patrickhuber/go-cross"
	"github.com/patrickhuber/go-cross/arch"
	"github.com/patrickhuber/go-cross/platform"
	"github.com/patrickhuber/go-log"
	"github.com/patrickhuber/wrangle/internal/feed/conformance"
	"github.com/patrickhuber/wrangle/internal/feed/git"
	"github.com/stretchr/testify/require"
)

func TestVersionRepository(t *testing.T) {
	t.Run("checks whether a version exists", func(t *testing.T) {
		CreateTest(t).CanCheckVersionExists(t)
	})
	t.Run("list_all_versions", func(t *testing.T) {
		tester := CreateTest(t)
		tester.CanListAllVersions(t)
	})
	t.Run("get_single_version", func(t *testing.T) {
		tester := CreateTest(t)
		tester.CanGetSingleVersion(t)
	})
	t.Run("update_version", func(t *testing.T) {
		tester := CreateTest(t)
		tester.CanUpdateVersionNumber(t, "test", "1.0.0", "2.0.0")
	})
	t.Run("add_task", func(t *testing.T) {
		tester := CreateTest(t)
		tester.CanAddTask(t)
	})
	t.Run("add_version", func(t *testing.T) {
		tester := CreateTest(t)
		tester.CanAddVersion(t, "test", "2.0.0")
	})
}

func TestVersionRepositoryUsesToolManifest(t *testing.T) {
	filesystem := memfs.New()
	path := cross.NewTest(platform.Linux, arch.AMD64).Path()
	root := "/opt/wrangle/feed"
	repo := git.NewVersionRepository(filesystem, log.Memory(), path, root)
	item := conformance.GetItemList()[0]
	version := item.Tool.Versions[0]
	require.NoError(t, repo.Save(item.Tool.Name, version))
	file := path.Join(root, item.Tool.Name, version.Version, "tool.yml")
	data, err := util.ReadFile(filesystem, file)
	require.NoError(t, err)
	require.Contains(t, string(data), "tool:")
	require.NotContains(t, string(data), "package:")
	loaded, err := repo.Get(item.Tool.Name, version.Version)
	require.NoError(t, err)
	require.Equal(t, version.Manifest.Tool.Name, loaded.Manifest.Tool.Name)
}

func CreateTest(t *testing.T) conformance.VersionRepositoryTester {
	fs := memfs.New()
	workingDirectory := "/opt/wrangle/feed"
	logger := log.Memory()
	h := cross.NewTest(platform.Linux, arch.AMD64)
	path := h.Path()
	repo := git.NewVersionRepository(fs, logger, path, workingDirectory)
	items := conformance.GetItemList()
	for _, item := range items {
		for _, version := range item.Tool.Versions {
			err := repo.Save(item.Tool.Name, version)
			require.NoError(t, err)
		}
	}
	return conformance.NewVersionRepositoryTester(repo)
}
