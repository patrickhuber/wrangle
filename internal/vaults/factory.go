package vaults

type Factory interface {
	Name() string
	Create(properties map[string]any) (Vault, error)
}
