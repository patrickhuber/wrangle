package secret

import (
	"fmt"

	"github.com/patrickhuber/wrangle/internal/vaults"
)

type Service struct {
	vaultService vaults.Service
}

func NewService(vaultService vaults.Service) Service {
	return Service{
		vaultService: vaultService,
	}
}

func (s *Service) Get(vault string, key string) (any, error) {

	target, err := s.vaultService.Get(vault)
	if err != nil {
		return nil, err
	}

	v, ok, err := target.Get(vaults.Key{Data: vaults.Data{Name: key}})
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("unable to locate key %s in vault %s", key, vault)
	}

	return v, nil
}

func (s *Service) Set(vault string, key string, value string) error {
	target, err := s.vaultService.Get(vault)
	if err != nil {
		return err
	}
	return target.Set(vaults.Key{Data: vaults.Data{Name: key}}, value)
}
