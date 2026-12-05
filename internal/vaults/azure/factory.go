package azure

import (
	"fmt"

	"github.com/patrickhuber/wrangle/internal/vaults"
)

type Factory struct {
}

func NewFactory() vaults.Factory {
	return Factory{}
}

func (f Factory) Name() string {
	return "azure.keyvault"
}

func (f Factory) Create(properties map[string]any) (vaults.Vault, error) {
	uri, ok := properties["uri"]
	if !ok {
		return nil, fmt.Errorf("invalid azure.keyvault vault config. missing required property 'uri'")
	}
	uriString, ok := uri.(string)
	if !ok {
		return nil, fmt.Errorf("invalid azure.keyvault vault config. property 'uri' must be a string")
	}
	return NewKeyVault(uriString, nil), nil
}
