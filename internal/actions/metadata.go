package actions

import (
	"github.com/patrickhuber/go-cross/filepath"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/global"
)

// Metadata defines the context for a tool
type Metadata struct {
	Name                    string
	Version                 string
	ToolPath                string
	ToolVersionPath         string
	ToolVersionManifestPath string
}

type metadataProvider struct {
	path filepath.Provider
}

type MetadataProvider interface {
	Get(cfg *configv1.Config, name, version string) *Metadata
}

func NewMetadataProvider(path filepath.Provider) MetadataProvider {
	return &metadataProvider{
		path: path,
	}
}

func (p *metadataProvider) Get(cfg *configv1.Config, name, version string) *Metadata {
	envTools := cfg.Spec.Environment[global.EnvTools]
	toolPath := p.path.Join(envTools, name)
	toolVersionPath := p.path.Join(toolPath, version)
	toolManifestName := "tool.yml"
	toolVersionManifestPath := p.path.Join(toolVersionPath, toolManifestName)
	return &Metadata{
		Name:                    name,
		Version:                 version,
		ToolPath:                toolPath,
		ToolVersionPath:         toolVersionPath,
		ToolVersionManifestPath: toolVersionManifestPath,
	}
}
