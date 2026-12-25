package feed

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"

	"github.com/Masterminds/semver/v3"
	"github.com/patrickhuber/go-log"
	"github.com/patrickhuber/wrangle/internal/interpolate"
	"github.com/patrickhuber/wrangle/internal/resource"
)

// UpdateToolsRequest contains options for the feed update command
type UpdateToolsRequest struct {
	Directory string
	Tool      string
}

// UpdateToolsResponse contains the result of updating feed tools
type UpdateToolsResponse struct {
	Updated int
}

// UpdateTools updates feed tools to their latest versions based on resource configurations
type UpdateTools interface {
	Execute(r *UpdateToolsRequest) (*UpdateToolsResponse, error)
}

type updateTools struct {
	serviceFactory  LocalServiceFactory
	resourceFactory resource.Factory
	interpolator    interpolate.Service
	logger          log.Logger
}

func NewUpdateTools(serviceFactory LocalServiceFactory, resourceFactory resource.Factory, interpolator interpolate.Service, logger log.Logger) UpdateTools {
	return &updateTools{
		serviceFactory:  serviceFactory,
		resourceFactory: resourceFactory,
		interpolator:    interpolator,
		logger:          logger,
	}
}

func (u *updateTools) Execute(r *UpdateToolsRequest) (*UpdateToolsResponse, error) {
	feedSvc, err := u.serviceFactory.Create(r.Directory)
	if err != nil {
		return nil, err
	}

	updated, err := u.updateFeed(feedSvc, r.Tool)
	if err != nil {
		return nil, err
	}

	return &UpdateToolsResponse{Updated: updated}, nil
}

func (u *updateTools) updateFeed(feedSvc Service, name string) (int, error) {
	items, err := feedSvc.List(&ListRequest{
		AllowMissingState:        true,
		SkipToolVersions:         true,
		SkipItemsWithoutResource: true,
	})
	if err != nil {
		return 0, err
	}

	updated := 0
	found := false
	for _, item := range items.Items {
		if name != "" && item.Tool.Name != name {
			continue
		}
		found = true
		n, err := u.updateItem(feedSvc, item)
		if err != nil {
			return updated, err
		}
		updated += n
	}
	if name != "" && !found {
		return updated, fmt.Errorf("feed tool %q not found or has no resource configuration", name)
	}
	return updated, nil
}

func (u *updateTools) updateItem(feedSvc Service, item *Item) (int, error) {
	if item.Resource == nil {
		u.logger.Infof("skipping feed tool %s: missing resource configuration", item.Tool.Name)
		return 0, nil
	}

	currentVersion := ""
	hasState := item.State != nil
	if item.State != nil {
		currentVersion = item.State.LatestVersion
	}

	source, err := u.interpolateSource(item.Resource.Source)
	if err != nil {
		return 0, fmt.Errorf("interpolate resource source for %s: %w", item.Tool.Name, err)
	}

	releaseSource, err := u.resourceFactory.Create(resource.Config{
		Name:   item.Resource.Name,
		Type:   item.Resource.Type,
		Source: source,
	})
	if err != nil {
		return 0, fmt.Errorf("create resource for %s: %w", item.Tool.Name, err)
	}

	versions, err := releaseSource.Versions()
	if err != nil {
		return 0, fmt.Errorf("error checking versions for %s: %w", item.Tool.Name, err)
	}
	if len(versions) == 0 {
		u.logger.Warnf("skipping feed tool %s: no matching releases; state was not changed", item.Tool.Name)
		return 0, nil
	}

	var currentSemver *semver.Version
	if currentVersion != "" {
		currentSemver, err = semver.NewVersion(currentVersion)
		if err != nil {
			return 0, fmt.Errorf("invalid state version for %s: %w", item.Tool.Name, err)
		}
	}

	var latestSemver *semver.Version
	latestVersion := ""
	currentPrerelease := currentSemver != nil && currentSemver.Prerelease() != ""
	for _, version := range versions {
		sv, err := semver.NewVersion(version.ID)
		if err != nil {
			continue
		}
		prerelease := version.Prerelease || sv.Prerelease() != ""
		if currentSemver != nil && sv.String() == currentSemver.String() && prerelease {
			currentPrerelease = true
		}
		if !prerelease && (latestSemver == nil || sv.GreaterThan(latestSemver)) {
			latestSemver = sv
			latestVersion = version.ID
		}
	}

	if latestSemver == nil {
		u.logger.Warnf("skipping feed tool %s: no stable matching release; state was not changed", item.Tool.Name)
		return 0, nil
	}
	if currentSemver != nil && !currentPrerelease && currentSemver.GreaterThan(latestSemver) {
		latestVersion = currentVersion
		latestSemver = currentSemver
	}

	// A prerelease state is not a suitable lower bound when migrating to stable state.
	lowerBound := currentSemver
	if currentPrerelease && latestSemver.LessThan(currentSemver) {
		lowerBound = latestSemver
	}
	includePrereleases := item.Resource.PreRelease == nil || *item.Resource.PreRelease
	newVersions := []string{}
	for _, version := range versions {
		sv, err := semver.NewVersion(version.ID)
		if err != nil || (!includePrereleases && (version.Prerelease || sv.Prerelease() != "")) {
			continue
		}
		if !hasState && version.ID != latestVersion {
			continue
		}
		if hasState && version.ID != latestVersion && (lowerBound == nil || !sv.GreaterThan(lowerBound)) {
			continue
		}
		exists, err := feedSvc.VersionExists(item.Tool.Name, version.ID)
		if err != nil {
			return 0, fmt.Errorf("check version %s@%s: %w", item.Tool.Name, version.ID, err)
		}
		if !exists {
			newVersions = append(newVersions, version.ID)
		}
	}

	platformData := toPlatformData(item.Platforms)
	saved := make(map[string]bool)
	for _, version := range newVersions {
		if saved[version] {
			continue
		}
		rendered, err := renderTemplate(item.Template, version, platformData)
		if err != nil {
			return 0, fmt.Errorf("error rendering template for %s@%s: %w", item.Tool.Name, version, err)
		}
		if err := feedSvc.SaveVersion(item.Tool.Name, version, rendered); err != nil {
			return 0, fmt.Errorf("error saving version %s@%s: %w", item.Tool.Name, version, err)
		}
		saved[version] = true
	}

	// update state with latest version
	if latestVersion != currentVersion {
		_, err = feedSvc.Update(&UpdateRequest{
			Items: &ItemUpdate{
				Modify: []*ItemModify{
					{
						Name: item.Tool.Name,
						State: &StateModify{
							LatestVersion: &latestVersion,
						},
					},
				},
			},
		})
		if err != nil {
			return 0, fmt.Errorf("error updating state for %s: %w", item.Tool.Name, err)
		}
	}

	return len(saved), nil
}

func (u *updateTools) interpolateSource(source map[string]string) (map[string]string, error) {
	if source == nil {
		return nil, nil
	}

	hasReference := false
	data := make(map[string]any, len(source))
	for key, value := range source {
		data[key] = value
		if strings.Contains(value, "((") && strings.Contains(value, "))") {
			hasReference = true
		}
	}
	if !hasReference {
		return source, nil
	}

	result, err := u.interpolator.Interpolate(data)
	if err != nil {
		return nil, err
	}

	values, ok := result.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unexpected interpolated source type %T", result)
	}
	interpolated := make(map[string]string, len(values))
	for key, value := range values {
		text, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("interpolated source value %q has type %T, expected string", key, value)
		}
		interpolated[key] = text
	}
	return interpolated, nil
}

// toPlatformData converts feed.Platform structs to template-compatible map data
func toPlatformData(platforms []*Platform) []map[string]any {
	result := make([]map[string]any, 0, len(platforms))
	for _, p := range platforms {
		result = append(result, map[string]any{
			"platform":      p.Name,
			"architectures": p.Architectures,
		})
	}
	return result
}

// renderTemplate executes the item template with the given version and platform data
func renderTemplate(templateStr string, version string, platforms []map[string]any) ([]byte, error) {
	tmpl, err := template.New("tool").Parse(templateStr)
	if err != nil {
		return nil, err
	}
	data := map[string]any{
		"version":   version,
		"platforms": platforms,
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
