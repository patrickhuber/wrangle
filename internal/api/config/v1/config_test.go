package v1_test

import (
	"os"
	"path/filepath"
	"testing"

	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/stretchr/testify/require"
)

func TestConfigurationFakes(t *testing.T) {
	read := func(t *testing.T, name string) configv1.Config {
		t.Helper()
		file, err := os.Open(filepath.Join("fakes", name+".yml"))
		require.NoError(t, err)
		defer file.Close()

		var cfg configv1.Config
		require.NoError(t, config.Decode(config.Yaml, &cfg, file))
		require.Equal(t, configv1.ApiVersion, cfg.ApiVersion)
		require.Equal(t, configv1.Kind, cfg.Kind)
		return cfg
	}

	t.Run("simple", func(t *testing.T) {
		cfg := read(t, "simple")
		require.Equal(t, []configv1.Tool{{Name: "yq", Version: "4.31.1"}}, cfg.Spec.Tools)
	})

	t.Run("complex", func(t *testing.T) {
		cfg := read(t, "complex")
		require.Equal(t, []configv1.Feed{{
			Name: "default",
			Type: "git",
			URI:  "https://github.com/patrickhuber/wrangle-packages",
		}}, cfg.Spec.Feeds)
		require.Len(t, cfg.Spec.Vaults, 2)
		require.Equal(t, "env", cfg.Spec.Vaults[0].Type)
		require.Equal(t, "vault", cfg.Spec.Vaults[1].Type)
		require.Equal(t, []string{"env"}, cfg.Spec.Vaults[1].Dependencies)
		require.Equal(t, "((VAULT_TOKEN))", cfg.Spec.Vaults[1].Properties["token"])
		require.Equal(t, map[string]string{"API_TOKEN": "((API_TOKEN))"}, cfg.Spec.Environment)
		require.Len(t, cfg.Spec.Tools, 2)
		require.Len(t, cfg.Spec.Variables, 2)
		require.Equal(t, 32, cfg.Spec.Variables[0].Options["length"])
		require.Equal(t, []any{"api.example.com"}, cfg.Spec.Variables[1].Options["alternative_names"])
	})
}
