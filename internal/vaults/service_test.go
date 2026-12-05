package vaults_test

import (
	"testing"

	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/vaults"
	"github.com/patrickhuber/wrangle/internal/vaults/memory"
	"github.com/stretchr/testify/require"
)

func TestService(t *testing.T) {
	factory := memory.NewFactory()
	configuration := &FakeConfiguration{
		cfg: configv1.Config{
			Spec: configv1.Spec{
				Vaults: []configv1.Vault{
					{
						Name: "test",
						Type: factory.Name(),
					},
				},
			},
		},
	}
	registry := vaults.NewRegistry([]vaults.Factory{factory})

	vaultService := vaults.NewService(configuration, registry)
	vault, err := vaultService.Get("test")
	require.NoError(t, err)
	require.NotNil(t, vault)
}

type FakeConfiguration struct {
	cfg configv1.Config
}

func (f *FakeConfiguration) Get() (configv1.Config, error) {
	return f.cfg, nil
}
