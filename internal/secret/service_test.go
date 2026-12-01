package secret_test

import (
	"fmt"
	"testing"

	"github.com/patrickhuber/wrangle/internal/secret"
	"github.com/patrickhuber/wrangle/internal/vaults"
	"github.com/patrickhuber/wrangle/internal/vaults/memory"
	"github.com/stretchr/testify/require"
)

func TestSecrets(t *testing.T) {

	vaultService := &FakeVaultService{
		vaults: map[string]vaults.Vault{
			"test": memory.NewVault(),
		},
	}
	secretService := secret.NewService(vaultService)

	err := secretService.Set("test", "test", "test")
	require.NoError(t, err)

	value, err := secretService.Get("test", "test")
	require.NoError(t, err)
	require.Equal(t, "test", value)
}

type FakeVaultService struct {
	vaults map[string]vaults.Vault
}

func (f *FakeVaultService) Get(name string) (vaults.Vault, error) {
	vault, ok := f.vaults[name]
	if !ok {
		return nil, fmt.Errorf("vault not found: %s", name)
	}
	return vault, nil
}

func (f *FakeVaultService) List() ([]vaults.Vault, error) {
	var vaults []vaults.Vault
	for _, vault := range f.vaults {
		vaults = append(vaults, vault)
	}
	return vaults, nil
}
