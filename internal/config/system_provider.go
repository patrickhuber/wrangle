package config

import (
	"github.com/patrickhuber/go-cross/filepath"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/global"
)

type SystemDefaultProvider interface {
	GetDefault(root string) configv1.Config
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

func (p *systemDefaultProvider) GetDefault(root string) configv1.Config {
	return configv1.Config{
		ApiVersion: configv1.ApiVersion,
		Kind:       configv1.Kind,
		Spec: configv1.Spec{
			Environment: map[string]string{
				global.EnvBin:   GetDefaultBinPath(p.path, root),
				global.EnvTools: GetDefaultToolsPath(p.path, root),
				global.EnvRoot:  root,
			},
			Tools: []configv1.Tool{{Name: "wrangle", Version: configv1.TagLatest}},
			Feeds: []configv1.Feed{{Name: "default", Type: p.feedType, URI: p.feedURI}},
		},
	}
}
