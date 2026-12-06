package git_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/storage/memory"
	"github.com/patrickhuber/go-cross"
	"github.com/patrickhuber/go-cross/arch"
	"github.com/patrickhuber/go-cross/platform"
	"github.com/patrickhuber/go-log"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/feed"
	"github.com/patrickhuber/wrangle/internal/feed/conformance"
	gitfeed "github.com/patrickhuber/wrangle/internal/feed/git"
	"github.com/stretchr/testify/require"
)

func TestProviderSelectsBranch(t *testing.T) {
	dir := t.TempDir()
	repository, err := git.PlainInit(dir, false)
	require.NoError(t, err)
	worktree, err := repository.Worktree()
	require.NoError(t, err)
	toolDir := filepath.Join(dir, "feed", "example")
	require.NoError(t, os.MkdirAll(toolDir, 0755))
	for name, content := range map[string]string{
		"platforms.yml": "platforms: []\n",
		"template.yml":  "template\n",
	} {
		require.NoError(t, os.WriteFile(filepath.Join(toolDir, name), []byte(content), 0644))
	}
	commit := func(version string) {
		t.Helper()
		require.NoError(t, os.WriteFile(filepath.Join(toolDir, "state.yml"), []byte("version: "+version+"\n"), 0644))
		require.NoError(t, worktree.AddWithOptions(&git.AddOptions{All: true}))
		_, err := worktree.Commit(version, &git.CommitOptions{Author: &object.Signature{Name: "Test", Email: "test@example.com"}})
		require.NoError(t, err)
	}
	commit("1.0.0")
	defaultHead, err := repository.Head()
	require.NoError(t, err)
	require.NoError(t, worktree.Checkout(&git.CheckoutOptions{Branch: plumbing.NewBranchReferenceName("preview/nested"), Create: true}))
	commit("2.0.0")
	require.NoError(t, worktree.Checkout(&git.CheckoutOptions{Branch: defaultHead.Name()}))

	h := cross.NewTest(platform.Linux, arch.AMD64)
	provider := gitfeed.NewProvider(h.Path(), log.Memory())
	for _, tt := range []struct {
		name, branch, version string
	}{
		{name: "default branch", version: "1.0.0"},
		{name: "selected branch", branch: "preview/nested", version: "2.0.0"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			svc, err := provider.Create(configv1.Feed{Name: "test", Type: "git", URI: dir, Branch: tt.branch})
			require.NoError(t, err)
			response, err := svc.List(&feed.ListRequest{SkipToolVersions: true})
			require.NoError(t, err)
			require.Len(t, response.Items, 1)
			require.Equal(t, tt.version, response.Items[0].State.LatestVersion)
		})
	}
	for _, branch := range []string{"missing", "bad branch"} {
		t.Run(branch, func(t *testing.T) {
			_, err := provider.Create(configv1.Feed{Name: "test", Type: "git", URI: dir, Branch: branch})
			require.ErrorContains(t, err, branch)
		})
	}
}

func TestService(t *testing.T) {
	t.Run("skips filtered tool without resource before loading metadata", func(t *testing.T) {
		logger := log.Memory()
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := memfs.New()
		repository, err := git.Init(memory.NewStorage(), fs)
		require.NoError(t, err)

		svc, err := gitfeed.NewService("test", fs, repository, h.Path(), logger)
		require.NoError(t, err)
		require.NoError(t, svc.SaveVersion("tool-only", "1.0.0", nil))

		response, err := svc.List(&feed.ListRequest{
			Where: []*feed.ItemReadAnyOf{{
				AnyOf: []*feed.ItemReadAllOf{{
					AllOf: []*feed.ItemReadPredicate{{Name: "tool-only"}},
				}},
			}},
			SkipItemsWithoutResource: true,
		})
		require.NoError(t, err)
		require.Empty(t, response.Items)
	})
	setup := func(t *testing.T) conformance.ServiceTester {
		logger := log.Memory()
		store := memory.NewStorage()
		h := cross.NewTest(platform.Linux, arch.AMD64)
		fs := memfs.New()
		path := h.Path()

		repository, err := git.Init(store, fs)
		require.NoError(t, err)

		svc, err := gitfeed.NewService("test", fs, repository, path, logger)
		require.NoError(t, err)

		items := conformance.GetItemList()
		response, err := svc.Update(&feed.UpdateRequest{
			Items: &feed.ItemUpdate{
				Add: items,
			},
		})
		require.NoError(t, err)
		require.Equal(t, conformance.TotalItemCount, response.Changed)
		return conformance.NewServiceTester(svc)
	}
	t.Run("can list all tools", func(t *testing.T) {
		tester := setup(t)
		tester.CanListAllTools(t)
	})
	t.Run("can return latest version", func(t *testing.T) {
		tester := setup(t)
		tester.CanReturnLatestVersion(t)
	})
	t.Run("can return specific version", func(t *testing.T) {
		tester := setup(t)
		tester.CanReturnSpecificVersion(t)
	})
	t.Run("can add version", func(t *testing.T) {
		tester := setup(t)
		tester.CanAddVersion(t)
	})
	t.Run("can update existing version", func(t *testing.T) {
		tester := setup(t)
		tester.CanUpdateExistingVersion(t)
	})
}
