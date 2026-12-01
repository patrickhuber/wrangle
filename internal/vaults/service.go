package vaults

import (
	"fmt"

	"github.com/patrickhuber/wrangle/internal/config"
)

type Service interface {
	Get(name string) (Vault, error)
	List() ([]Vault, error)
}

type service struct {
	configuration config.Service
	registry      Registry
	cache         map[string]Vault
}

func NewService(configuration config.Service, registry Registry) Service {
	return &service{
		configuration: configuration,
		registry:      registry,
		cache:         map[string]Vault{},
	}
}

func (s *service) Get(name string) (Vault, error) {
	err := s.load()
	if err != nil {
		return nil, err
	}

	st, ok := s.cache[name]
	if !ok {
		return nil, fmt.Errorf("unable to locate vault '%s' in configuration", name)
	}
	return st, nil
}

func (s *service) List() ([]Vault, error) {

	err := s.load()
	if err != nil {
		return nil, err
	}

	var results []Vault
	for _, v := range s.cache {
		results = append(results, v)
	}
	return results, nil
}

func (s *service) load() error {
	if len(s.cache) > 0 {
		return nil
	}
	cfg, err := s.configuration.Get()
	if err != nil {
		return err
	}
	for _, c := range cfg.Spec.Vaults {
		factory, err := s.registry.Get(c.Type)
		if err != nil {
			return err
		}
		s.cache[c.Name], err = factory.Create(c.Properties)
		if err != nil {
			return err
		}
	}
	return nil
}
