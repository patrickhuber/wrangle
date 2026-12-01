package v1_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/patrickhuber/go-cross"
	"github.com/patrickhuber/go-cross/arch"
	"github.com/patrickhuber/go-cross/platform"
	toolsv1 "github.com/patrickhuber/wrangle/internal/api/tools/v1"
	feedfs "github.com/patrickhuber/wrangle/internal/feed/fs"
	"github.com/stretchr/testify/require"
)

func TestManifestFakes(t *testing.T) {
	read := func(t *testing.T, fixture, name, version string) *toolsv1.Manifest {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("fakes", fixture+".yml"))
		require.NoError(t, err)

		target := cross.NewTest(platform.Linux, arch.AMD64)
		repo := feedfs.NewVersionRepository(target.FS(), target.Path(), "/feed")
		require.NoError(t, repo.SaveRaw(name, version, data))
		result, err := repo.Get(name, version)
		require.NoError(t, err)
		require.Equal(t, version, result.Version)
		require.NotNil(t, result.Manifest)
		require.NotNil(t, result.Manifest.Tool)
		return result.Manifest
	}

	t.Run("simple", func(t *testing.T) {
		manifest := read(t, "simple", "test", "1.0.0")
		require.Equal(t, "test", manifest.Tool.Name)
		require.Len(t, manifest.Tool.Targets, 1)
		target := manifest.Tool.Targets[0]
		require.Equal(t, platform.Linux, target.Platform)
		require.Equal(t, arch.AMD64, target.Architecture)
		require.Empty(t, target.Executables)
		require.Len(t, target.Steps, 1)
		require.Equal(t, "download", target.Steps[0].Action)
		require.Equal(t, "index.html", target.Steps[0].With["out"])
		require.Equal(t, "https://www.google.com", target.Steps[0].With["url"])
	})

	t.Run("complex", func(t *testing.T) {
		manifest := read(t, "complex", "bbr", "1.9.5")
		require.Equal(t, "bbr", manifest.Tool.Name)
		require.Len(t, manifest.Tool.Targets, 2)
		for i, expected := range []struct {
			platform    platform.Platform
			archive     string
			source      string
			destination string
		}{
			{platform.Linux, "bbr-1.9.5-linux.tar", "bbr", "bbr-1.9.5-linux"},
			{platform.Darwin, "bbr-1.9.5-darwin.tar", "bbr-mac", "bbr-1.9.5-darwin"},
		} {
			target := manifest.Tool.Targets[i]
			require.Equal(t, expected.platform, target.Platform)
			require.Equal(t, arch.AMD64, target.Architecture)
			require.Equal(t, []string{expected.destination}, target.Executables)
			require.Len(t, target.Steps, 3)
			require.Equal(t, "download", target.Steps[0].Action)
			require.Equal(t, expected.archive, target.Steps[0].With["out"])
			require.Equal(t, "extract", target.Steps[1].Action)
			require.Equal(t, expected.archive, target.Steps[1].With["archive"])
			require.Equal(t, "move", target.Steps[2].Action)
			require.Equal(t, expected.source, target.Steps[2].With["source"])
			require.Equal(t, expected.destination, target.Steps[2].With["destination"])
		}
	})
}
