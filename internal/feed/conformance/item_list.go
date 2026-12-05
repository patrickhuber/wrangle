package conformance

import (
	"github.com/patrickhuber/go-cross/arch"
	"github.com/patrickhuber/go-cross/platform"
	toolsv1 "github.com/patrickhuber/wrangle/internal/api/tools/v1"
	"github.com/patrickhuber/wrangle/internal/feed"
)

func createItem(name string, versions ...string) *feed.Item {

	return &feed.Item{
		Tool: &toolsv1.Tool{
			Name:     name,
			Versions: createVersions(name, versions...),
		},
		State: &feed.State{
			LatestVersion: "1.0.0",
		},
		Template: "",
		Platforms: []*feed.Platform{
			{
				Name:          "linux",
				Architectures: []string{"amd64", "386"},
			},
		},
	}
}

func createVersions(name string, versions ...string) []*toolsv1.Version {
	result := []*toolsv1.Version{}
	for _, v := range versions {
		result = append(result, createVersion(name, v))
	}
	return result
}

func createVersion(name string, version string) *toolsv1.Version {
	return &toolsv1.Version{
		Version: version,
		Manifest: &toolsv1.Manifest{
			Tool: &toolsv1.ManifestTool{
				Name:    name,
				Version: version,
				Targets: []*toolsv1.ManifestTarget{
					{
						Platform:     platform.Linux,
						Architecture: arch.AMD64,
						Steps: []*toolsv1.ManifestStep{
							{
								Action: "download",
								With: map[string]any{
									"url": "https://www.google.com",
									"out": "test",
								},
							},
						},
					},
					{
						Platform:     platform.Darwin,
						Architecture: arch.AMD64,
						Steps: []*toolsv1.ManifestStep{
							{
								Action: "download",
								With: map[string]any{
									"url": "https://www.google.com",
									"out": "test",
								},
							},
						},
					},
					{
						Platform:     platform.Windows,
						Architecture: arch.AMD64,
						Steps: []*toolsv1.ManifestStep{
							{
								Action: "download",
								With: map[string]any{
									"url": "https://www.google.com",
									"out": "test",
								},
							},
						},
					},
				},
			},
		},
	}
}

func GetItemList() []*feed.Item {
	return []*feed.Item{
		createItem("test", "1.0.1", "1.0.0", "1.1.0"),
		createItem("ffa", "1.0.0"),
		createItem("tsa", "1.0.0"),
		createItem("other", "1.0.0", "2.0.0", "3.0.0"),
	}
}
