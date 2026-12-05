package config

import configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"

type mock struct {
	cfg configv1.Config
}

func NewMock(cfg configv1.Config) Service {
	return &mock{
		cfg: cfg,
	}
}

func (m *mock) Get() (configv1.Config, error) {
	return m.cfg, nil
}
