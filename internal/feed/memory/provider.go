package memory

import (
	"github.com/patrickhuber/go-log"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/feed"
)

const ProviderType = "memory"

type provider struct {
	items  []*feed.Item
	logger log.Logger
}

func NewProvider(logger log.Logger, items ...*feed.Item) feed.Provider {
	if items == nil {
		items = []*feed.Item{}
	}
	return &provider{
		items:  items,
		logger: logger,
	}
}

func (p *provider) Type() string {
	return ProviderType
}

func (p *provider) Create(f configv1.Feed) (feed.Service, error) {
	if f.Type == p.Type() {
		return NewService(f.Name, p.logger, p.items...), nil
	}
	return nil, nil
}
