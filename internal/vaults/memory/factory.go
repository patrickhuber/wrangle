package memory

import "github.com/patrickhuber/wrangle/internal/vaults"

type Factory struct {
}

func NewFactory() vaults.Factory {
	return Factory{}
}

func (f Factory) Name() string {
	return "memory"
}

// Create implements vaults.Factory.
func (f Factory) Create(properties map[string]any) (vaults.Vault, error) {
	return &Memory{
		Data: properties,
	}, nil
}
