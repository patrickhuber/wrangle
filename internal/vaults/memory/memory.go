package memory

import "github.com/patrickhuber/wrangle/internal/vaults"

func NewVault() *Memory {
	return &Memory{
		Data: make(map[string]any),
	}
}

// Memory defines a vault used for in memory testing
type Memory struct {
	Data map[string]any
}

func (m *Memory) Name() string {
	return "memory"
}

func (m *Memory) Set(k vaults.Key, value any) error {
	m.Data[k.String()] = value
	return nil
}

func (m *Memory) Get(k vaults.Key) (any, bool, error) {
	value, ok := m.Data[k.String()]
	if !ok {
		return nil, false, nil
	}
	return value, true, nil
}

func (m *Memory) List() ([]vaults.Key, error) {
	var keys []vaults.Key
	for k := range m.Data {
		key, err := vaults.ParseKey(k)
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, nil
}
