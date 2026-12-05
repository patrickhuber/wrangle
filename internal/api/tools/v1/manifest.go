package v1

import (
	"github.com/patrickhuber/go-cross/arch"
	"github.com/patrickhuber/go-cross/platform"
)

type Manifest struct {
	Tool *ManifestTool `yaml:"tool" json:"tool"`
}

type ManifestTool struct {
	Name    string
	Version string
	Targets []*ManifestTarget
}

type ManifestTarget struct {
	Platform     platform.Platform
	Architecture arch.Arch
	Executables  []string
	Steps        []*ManifestStep
}

type ManifestStep struct {
	Action string
	With   map[string]any
}
