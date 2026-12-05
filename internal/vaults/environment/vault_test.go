package environment_test

import (
	"testing"

	"github.com/patrickhuber/go-cross"
	"github.com/patrickhuber/go-cross/arch"
	"github.com/patrickhuber/go-cross/platform"
	"github.com/patrickhuber/wrangle/internal/vaults"
	"github.com/patrickhuber/wrangle/internal/vaults/environment"
	"github.com/stretchr/testify/require"
)

func TestEnvironmentVault(t *testing.T) {
	target := cross.NewTest(platform.Linux, arch.AMD64)
	env := target.Env()
	require.NoError(t, env.Set("MY_VAR", "value"))

	vault, err := environment.NewFactory(env).Create(nil)
	require.NoError(t, err)
	key, err := vaults.ParseKey("MY_VAR")
	require.NoError(t, err)

	value, found, err := vault.Get(key)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "value", value)

	require.ErrorContains(t, vault.Set(key, "updated"), "read-only")
	require.Equal(t, "value", env.Get("MY_VAR"))

	keys, err := vault.List()
	require.NoError(t, err)
	require.Contains(t, keys, vaults.Key{
		Data: vaults.Data{Name: "MY_VAR", Version: vaults.Version{Latest: true}},
	})
}

func TestEnvironmentVaultMissingVariableAndInvalidKeys(t *testing.T) {
	target := cross.NewTest(platform.Linux, arch.AMD64)
	vault, err := environment.NewFactory(target.Env()).Create(nil)
	require.NoError(t, err)

	missing, err := vaults.ParseKey("DOES_NOT_EXIST")
	require.NoError(t, err)
	_, found, err := vault.Get(missing)
	require.NoError(t, err)
	require.False(t, found)

	for _, invalid := range []string{"", "env/one", "MY_VAR@1"} {
		t.Run(invalid, func(t *testing.T) {
			key, err := vaults.ParseKey(invalid)
			require.NoError(t, err)
			_, found, err := vault.Get(key)
			require.NoError(t, err)
			require.False(t, found)
		})
	}
}

func TestEnvironmentVaultUnspecifiedVersion(t *testing.T) {
	target := cross.NewTest(platform.Linux, arch.AMD64)
	require.NoError(t, target.Env().Set("MY_VAR", "value"))
	vault, err := environment.NewFactory(target.Env()).Create(nil)
	require.NoError(t, err)

	value, found, err := vault.Get(vaults.Key{Data: vaults.Data{Name: "MY_VAR"}})
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "value", value)
}

func TestEnvironmentVaultIncludeAndExcludePatterns(t *testing.T) {
	target := cross.NewTest(platform.Linux, arch.AMD64)
	env := target.Env()
	require.NoError(t, env.Set("APP_TOKEN", "app-token"))
	require.NoError(t, env.Set("BUILD_NUMBER", "123"))
	require.NoError(t, env.Set("SECRET_TOKEN", "secret"))
	require.NoError(t, env.Set("UNRELATED", "value"))

	vault, err := environment.NewFactory(env).Create(map[string]any{
		"include": []any{"*_TOKEN", "BUILD_*"},
		"exclude": []any{"SECRET_*"},
	})
	require.NoError(t, err)

	for _, name := range []string{"APP_TOKEN", "BUILD_NUMBER"} {
		key, err := vaults.ParseKey(name)
		require.NoError(t, err)
		value, found, err := vault.Get(key)
		require.NoError(t, err)
		require.True(t, found)
		require.NotEmpty(t, value)
	}

	for _, name := range []string{"SECRET_TOKEN", "UNRELATED"} {
		key, err := vaults.ParseKey(name)
		require.NoError(t, err)
		_, found, err := vault.Get(key)
		require.NoError(t, err)
		require.False(t, found)
	}

	keys, err := vault.List()
	require.NoError(t, err)
	require.Len(t, keys, 2)
	require.Contains(t, keys, vaults.Key{
		Data: vaults.Data{Name: "APP_TOKEN", Version: vaults.Version{Latest: true}},
	})
	require.Contains(t, keys, vaults.Key{
		Data: vaults.Data{Name: "BUILD_NUMBER", Version: vaults.Version{Latest: true}},
	})
}

func TestEnvironmentVaultEmptyIncludeExposesNoVariables(t *testing.T) {
	target := cross.NewTest(platform.Linux, arch.AMD64)
	require.NoError(t, target.Env().Set("MY_VAR", "value"))

	vault, err := environment.NewFactory(target.Env()).Create(map[string]any{
		"include": []any{},
	})
	require.NoError(t, err)

	key, err := vaults.ParseKey("MY_VAR")
	require.NoError(t, err)
	_, found, err := vault.Get(key)
	require.NoError(t, err)
	require.False(t, found)

	keys, err := vault.List()
	require.NoError(t, err)
	require.Empty(t, keys)
}

func TestEnvironmentVaultExcludeOnlyFiltersDefaultAll(t *testing.T) {
	target := cross.NewTest(platform.Linux, arch.AMD64)
	env := target.Env()
	require.NoError(t, env.Set("KEEP", "value"))
	require.NoError(t, env.Set("SKIP_SECRET", "secret"))

	vault, err := environment.NewFactory(env).Create(map[string]any{
		"exclude": []any{"*_SECRET"},
	})
	require.NoError(t, err)

	keep, err := vaults.ParseKey("KEEP")
	require.NoError(t, err)
	_, found, err := vault.Get(keep)
	require.NoError(t, err)
	require.True(t, found)

	skip, err := vaults.ParseKey("SKIP_SECRET")
	require.NoError(t, err)
	_, found, err = vault.Get(skip)
	require.NoError(t, err)
	require.False(t, found)
}

func TestEnvironmentVaultRejectsInvalidPatterns(t *testing.T) {
	target := cross.NewTest(platform.Linux, arch.AMD64)

	_, err := environment.NewFactory(target.Env()).Create(map[string]any{
		"include": []any{"["},
	})
	require.ErrorContains(t, err, "invalid glob")
}
