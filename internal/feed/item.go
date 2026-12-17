package feed

import toolsv1 "github.com/patrickhuber/wrangle/internal/api/tools/v1"

type Item struct {
	Tool      *toolsv1.Tool
	State     *State
	Template  string
	Platforms []*Platform
	Resource  *ResourceConfig
}

type State struct {
	LatestVersion string `mapstructure:"version" yaml:"version" json:"version"`
}

type Platforms struct {
	Platforms []*Platform
}

type Platform struct {
	Name          string   `yaml:"platform" mapstructure:"platform"`
	Architectures []string `yaml:"architectures" mapstructure:"architectures"`
}

// ResourceConfig holds the resource configuration for a feed item (resource.yml)
type ResourceConfig struct {
	Name               string            `yaml:"name"`
	Type               string            `yaml:"type"`
	IncludePrereleases *bool             `yaml:"include_prereleases"`
	Source             map[string]string `yaml:"source"`
}

// ItemResourceFile wraps ResourceConfig matching the resource.yml file format
type ItemResourceFile struct {
	Resource *ResourceConfig `yaml:"resource"`
}
