package feed

import configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"

type manager struct {
	cfg configv1.Config
}

// Manager provides feed aggregation management
type Manager interface {
	List() []configv1.Feed
}

func NewManager(cfg configv1.Config) Manager {
	return &manager{cfg: cfg}
}

func (m *manager) List() []configv1.Feed {
	return m.cfg.Spec.Feeds
}
