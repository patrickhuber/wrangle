package config

import (
	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/wrangle/internal/global"
)

type SystemDefaultProvider interface {
	GetDefault(root string) Config
}

type systemDefaultProvider struct {
	path     filepath.Provider
	feedType string
	feedURI  string
}

func NewSystemDefaultProvider(path filepath.Provider) SystemDefaultProvider {
	return &systemDefaultProvider{path: path, feedType: "git", feedURI: "https://github.com/patrickhuber/wrangle-packages"}
}

func NewTestSystemDefaultProvider(path filepath.Provider) SystemDefaultProvider {
	return &systemDefaultProvider{path: path, feedType: "memory"}
}

func (p *systemDefaultProvider) GetDefault(root string) Config {
	return Config{
		ApiVersion: ApiVersion,
		Kind:       Kind,
		Spec: Spec{
			Environment: map[string]string{
				global.EnvBin:      GetDefaultBinPath(p.path, root),
				global.EnvPackages: GetDefaultPackagesPath(p.path, root),
				global.EnvRoot:     root,
			},
			Packages: []Package{{Name: "wrangle", Version: TagLatest}},
			Feeds:    []Feed{{Name: "default", Type: p.feedType, URI: p.feedURI}},
		},
	}
}
