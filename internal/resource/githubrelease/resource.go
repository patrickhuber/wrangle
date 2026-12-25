package githubrelease

import "github.com/patrickhuber/wrangle/internal/resource"

type githubReleaseResource struct {
	name     string
	source   Source
	svc      Service
	metadata map[string]*resource.VersionMetadata
}

func NewResource(name string, source Source, svc Service) resource.Resource {
	return &githubReleaseResource{
		name:     name,
		source:   source,
		svc:      svc,
		metadata: map[string]*resource.VersionMetadata{},
	}
}

func (r *githubReleaseResource) Type() string {
	return "github-release"
}

func (r *githubReleaseResource) Name() string {
	return r.name
}

func (r *githubReleaseResource) Versions(currentVersion string) ([]string, error) {
	request := &CheckRequest{
		Source:  r.source,
		Version: Version{ID: currentVersion},
	}
	response, err := r.svc.Check(request)
	if err != nil {
		return nil, err
	}
	versions := []string{}
	for _, v := range response.Versions {
		versions = append(versions, v.ID)
		r.metadata[v.ID] = &resource.VersionMetadata{ID: v.ID, Assets: assets(v.Assets)}
	}
	return versions, nil
}

func (r *githubReleaseResource) Metadata(version string) (*resource.VersionMetadata, error) {
	metadata, ok := r.metadata[version]
	if !ok {
		_, err := r.Versions(version)
		if err != nil {
			return nil, err
		}
		metadata = r.metadata[version]
	}
	if metadata == nil {
		return nil, nil
	}
	return metadata, nil
}

func assets(releaseAssets []Asset) []resource.Asset {
	result := make([]resource.Asset, 0, len(releaseAssets))
	for _, asset := range releaseAssets {
		if asset.URL == "" || asset.Digest == "" {
			continue
		}
		result = append(result, resource.Asset{
			Name: asset.Name,
			URL:  asset.URL,
			Hash: asset.Digest,
		})
	}
	return result
}
