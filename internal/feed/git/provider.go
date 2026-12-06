package git

import (
	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/go-log"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/feed"
)

const ProviderType = "git"

type provider struct {
	logger log.Logger
	path   filepath.Provider
}

func NewProvider(path filepath.Provider, logger log.Logger) feed.Provider {
	return &provider{
		logger: logger,
		path:   path,
	}
}

func (p *provider) Type() string {
	return ProviderType
}

func (p *provider) Create(f configv1.Feed) (feed.Service, error) {
	if f.Type == p.Type() {
		return NewServiceFromURL(f.Name, f.URI, f.Branch, p.path, p.logger)
	}
	return nil, nil
}
