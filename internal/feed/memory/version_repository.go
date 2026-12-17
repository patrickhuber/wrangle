package memory

import (
	"fmt"

	toolsv1 "github.com/patrickhuber/wrangle/internal/api/tools/v1"
	"github.com/patrickhuber/wrangle/internal/feed"
)

type versionRepository struct {
	items map[string]*feed.Item
}

func NewVersionRepository(items map[string]*feed.Item) feed.VersionRepository {
	return &versionRepository{
		items: items,
	}
}

func (r *versionRepository) Get(toolName string, version string) (*toolsv1.Version, error) {
	item, ok := r.items[toolName]
	if !ok {
		return nil, fmt.Errorf("tool %s not found", toolName)
	}
	for _, v := range item.Tool.Versions {
		if v.Version == version {
			return v, nil
		}
	}
	return nil, fmt.Errorf("version %s not found for tool %s", version, toolName)
}

func (r *versionRepository) Lookup(toolName string, version string) (bool, *toolsv1.Version, error) {
	item, ok := r.items[toolName]
	if !ok {
		return false, nil, nil
	}
	for _, v := range item.Tool.Versions {
		if v.Version == version {
			return true, v, nil
		}
	}
	return false, nil, nil
}

func (r *versionRepository) Exists(toolName string, version string) (bool, error) {
	found, _, err := r.Lookup(toolName, version)
	return found, err
}

func (r *versionRepository) List(name string) ([]*toolsv1.Version, error) {
	versions := []*toolsv1.Version{}
	item, ok := r.items[name]
	if !ok {
		return versions, nil
	}
	versions = append(versions, item.Tool.Versions...)
	return versions, nil
}

func (r *versionRepository) Save(name string, version *toolsv1.Version) error {
	item, ok := r.items[name]
	if !ok {
		return nil
	}
	saved := false
	for i, v := range item.Tool.Versions {
		if v.Version == version.Version {
			item.Tool.Versions[i] = v
			saved = true
			break
		}
	}
	if !saved {
		item.Tool.Versions = append(item.Tool.Versions, version)
	}
	return nil
}

func (r *versionRepository) SaveRaw(name string, version string, data []byte) error {
	// memory repository is for testing; skip raw save (SaveRaw is a no-op in memory)
	return nil
}

func (r *versionRepository) Remove(name string, version string) error {
	item, ok := r.items[name]
	if !ok {
		return nil
	}
	index := -1
	for i, v := range item.Tool.Versions {
		if v.Version == version {
			index = i
			break
		}
	}
	if index != -1 {
		item.Tool.Versions = append(item.Tool.Versions[:index], item.Tool.Versions[index+1:]...)
	}
	return nil
}
