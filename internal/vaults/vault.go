package vaults

type Vault interface {
	Readable
	Writable
}

// Readable vault is the read interface for Vault
type Readable interface {
	Get(k Key) (any, bool, error)
	List() ([]Key, error)
}

// Writeable vault is the write interface for Vault
type Writable interface {
	Set(k Key, v any) error
}
