package feed

import (
	"reflect"
	"strings"

	"github.com/patrickhuber/go-log"
	toolsv1 "github.com/patrickhuber/wrangle/internal/api/tools/v1"
	"github.com/patrickhuber/wrangle/internal/patch"
)

type Service interface {
	Name() string
	ReadService
	WriteService
	GeneratorService
}

type ReadService interface {
	List(request *ListRequest) (*ListResponse, error)
}

type WriteService interface {
	Update(request *UpdateRequest) (*UpdateResponse, error)
	SaveVersion(toolName string, version string, data []byte) error
	VersionExists(toolName string, version string) (bool, error)
}

type GeneratorService interface {
	Generate(request *GenerateRequest) (*GenerateResponse, error)
}

type service struct {
	name              string
	itemRepository    ItemRepository
	versionRepository VersionRepository
	logger            log.Logger
}

func NewService(name string, items ItemRepository, versions VersionRepository, logger log.Logger) Service {
	return &service{
		name:              name,
		itemRepository:    items,
		versionRepository: versions,
		logger:            logger,
	}
}

func (s *service) Name() string {
	return s.name
}

func (s *service) getNames(request *ListRequest) []string {
	s.logger.Trace("feedService.GetNames")
	names := []string{}
	for _, any := range request.Where {
		for _, all := range any.AnyOf {
			for _, predicate := range all.AllOf {
				names = append(names, predicate.Name)
			}
		}
	}
	return names
}

func (s *service) getVersions(latestVersion string, request *ItemReadExpand) []string {
	s.logger.Tracef("feedService.GetVersions %s", latestVersion)
	versions := []string{}
	if strings.TrimSpace(latestVersion) != "" {
		versions = append(versions, latestVersion)
	}
	if request == nil || request.Tool == nil {
		return versions
	}
	for _, any := range request.Tool.Where {
		for _, all := range any.AnyOf {
			for _, predicate := range all.AllOf {
				if strings.TrimSpace(predicate.Version) == "" {
					continue
				}
				versions = append(versions, predicate.Version)
			}
		}
	}
	return versions
}

func (s *service) List(request *ListRequest) (*ListResponse, error) {
	s.logger.Tracef("feedService.List")
	items, err := s.listItems(request)
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		if request.SkipToolVersions {
			continue
		}
		versions, err := s.expandTool(item, request.Expand)
		if err != nil {
			return nil, err
		}

		item.Tool.Versions = versions
	}
	return &ListResponse{
		Items: items,
	}, nil
}

func (s *service) listItems(request *ListRequest) ([]*Item, error) {
	s.logger.Tracef("feedService.GetItems")
	names := s.getNames(request)
	options := []ItemGetOption{}
	if request.AllowMissingState {
		options = append(options, ItemGetStateOptional())
	}
	if request.SkipItemsWithoutResource {
		options = append(options, ItemGetSkipMissingResource())
	}
	var items []*Item
	var err error

	if len(names) == 0 {
		items, err = s.itemRepository.List(options...)
		if err != nil {
			return nil, err
		}
	} else {
		for _, name := range names {
			if !IsMatch(request.Where, name) {
				continue
			}
			var resource *Item
			if request.SkipItemsWithoutResource {
				resource, err = s.itemRepository.Get(name,
					ItemGetPlatforms(false),
					ItemGetState(false),
					ItemGetTemplate(false),
					ItemGetResource(true),
				)
				if err != nil {
					return nil, err
				}
				if resource.Resource == nil {
					continue
				}
			}

			itemOptions := options
			if request.SkipItemsWithoutResource {
				itemOptions = append(append([]ItemGetOption{}, options...), ItemGetResource(false))
			}
			item, err := s.itemRepository.Get(name, itemOptions...)
			if err != nil {
				return nil, err
			}
			if resource != nil {
				item.Resource = resource.Resource
			}
			items = append(items, item)
		}
	}
	return items, nil
}

func (s *service) expandTool(item *Item, expand *ItemReadExpand) ([]*toolsv1.Version, error) {
	s.logger.Tracef("feedService.ExpandTool")
	latestVersion := ""
	if item.State != nil {
		latestVersion = item.State.LatestVersion
	}

	filter := s.getVersions(latestVersion, expand)
	if len(filter) == 0 {
		return s.versionRepository.List(item.Tool.Name)
	}

	versions := []*toolsv1.Version{}
	for _, version := range filter {
		if expand == nil || expand.Tool == nil {
			continue
		}
		if !expand.Tool.IsMatch(version, latestVersion) {
			continue
		}
		v, err := s.versionRepository.Get(item.Tool.Name, version)
		if err != nil {
			return nil, err
		}
		// a nil version is the same as not found, this is easy to miss
		if v == nil {
			continue
		}
		versions = append(versions, v)
	}
	return versions, nil
}

func (s *service) Update(request *UpdateRequest) (*UpdateResponse, error) {
	s.logger.Tracef("feedService.Update")
	if request == nil {
		return &UpdateResponse{
			Changed: 0,
		}, nil
	}

	updateCount := 0
	addCount := 0

	for _, add := range request.Items.Add {
		err := s.itemRepository.Save(add)
		if err != nil {
			return nil, err
		}
		addCount++

		if add.Tool == nil {
			continue
		}

		for _, version := range add.Tool.Versions {
			err = s.versionRepository.Save(add.Tool.Name, version)
			if err != nil {
				return nil, err
			}
		}
	}

	for _, modify := range request.Items.Modify {

		options := []ItemGetOption{}
		if modify.State != nil {
			options = append(options, ItemGetStateOptional())
		}
		item, err := s.itemRepository.Get(modify.Name, options...)
		if err != nil {
			return nil, err
		}

		if item == nil {
			continue
		}

		changed, err := s.modifyItem(item, modify)
		if err != nil {
			return nil, err
		}
		if changed {
			err = s.itemRepository.Save(item, ItemSaveState(true), ItemSavePlatforms(false), ItemSaveTemplate(modify.Template != nil))
			if err != nil {
				return nil, err
			}
			updateCount++
		}
	}

	return &UpdateResponse{
		Changed: updateCount + addCount,
	}, nil
}

func (s *service) modifyItem(item *Item, modify *ItemModify) (bool, error) {
	s.logger.Tracef("feedService.ModifyItem")
	if modify == nil {
		return false, nil
	}
	modified := false
	if modify.State != nil &&
		modify.State.LatestVersion != nil {
		if item.State == nil {
			item.State = &State{}
		}
		if item.State.LatestVersion != *modify.State.LatestVersion {
			item.State.LatestVersion = *modify.State.LatestVersion
			modified = true
		}
	}

	if modify.Template != nil &&
		item.Template != *modify.Template {
		item.Template = *modify.Template
		modified = true
	}

	if modify.Tool == nil {
		return modified, nil
	}

	if modify.Tool.NewName != nil &&
		*modify.Tool.NewName != item.Tool.Name {
		item.Tool.Name = *modify.Tool.NewName
		modified = true
	}

	versionModified, err := s.updateVersions(item.Tool.Name, modify.Tool.Versions)
	if err != nil {
		return false, err
	}

	return modified || versionModified, nil
}

func (s *service) updateVersions(name string, update *VersionUpdate) (bool, error) {

	if update == nil {
		return false, nil
	}

	added, err := s.createVersions(name, update.Add)
	if err != nil {
		return false, err
	}

	modified, err := s.modifyVersions(name, update.Modify)
	if err != nil {
		return false, err
	}

	removed, err := s.RemoveVersions(name, update.Remove)
	if err != nil {
		return false, err
	}

	return added || modified || removed, nil
}

func (s *service) createVersions(name string, additions []*VersionAdd) (bool, error) {
	any := false
	for _, a := range additions {
		v := s.toVersion(a)
		v.Manifest.Tool.Name = name
		err := s.versionRepository.Save(name, v)
		if err != nil {
			return false, err
		}
		any = true
	}
	return any, nil
}

func (s *service) modifyVersions(name string, modifications []*VersionModify) (bool, error) {
	changed := false
	for _, m := range modifications {
		v, err := s.versionRepository.Get(name, m.Version)
		if err != nil {
			return false, err
		}
		mod := s.versionModify(m)
		applied, updated := mod.Apply(reflect.ValueOf(v))
		if !updated {
			continue
		}
		changed = true
		v, ok := applied.Interface().(*toolsv1.Version)
		if !ok {
			continue
		}
		s.versionRepository.Save(name, v)
	}
	return changed, nil
}

func (s *service) versionModify(m *VersionModify) patch.Applicable {
	properties := map[string]any{}
	if m.NewVersion != nil {
		properties["Version"] = patch.NewString(*m.NewVersion)
	}
	if m.Manifest != nil {
		properties["Manifest"] = s.manifestModify(m.Manifest)
	}
	return &patch.ObjectUpdate{
		Value: properties,
	}
}

func (s *service) manifestModify(m *ManifestModify) patch.Applicable {
	properties := map[string]any{}
	if m.Tool != nil {
		properties["Tool"] = s.manifestToolModify(m.Tool)
	}
	return &patch.ObjectUpdate{
		Value: properties,
	}
}

func (s *service) manifestToolModify(m *ManifestToolModify) patch.Applicable {
	properties := map[string]any{}
	if m.NewName != nil {
		properties["Name"] = *m.NewName
	}
	if m.NewVersion != nil {
		properties["Version"] = *m.NewVersion
	}
	if m.Targets != nil {
		properties["Targets"] = nil
	}
	return &patch.ObjectUpdate{
		Value: properties,
	}
}

func (s *service) toVersion(versionAdd *VersionAdd) *toolsv1.Version {

	return &toolsv1.Version{
		Version:  versionAdd.Version,
		Manifest: s.toManifest(versionAdd.Manifest),
	}
}

func (s *service) toManifest(manifestAdd *ManifestAdd) *toolsv1.Manifest {
	return &toolsv1.Manifest{
		Tool: s.toManfiestTool(manifestAdd.Tool),
	}
}

func (s *service) toManfiestTool(manifestToolAdd *ManifestToolAdd) *toolsv1.ManifestTool {
	targets := []*toolsv1.ManifestTarget{}
	for _, t := range manifestToolAdd.Targets {
		targets = append(targets, s.toTarget(t))
	}
	return &toolsv1.ManifestTool{
		Name:    manifestToolAdd.Name,
		Version: manifestToolAdd.Version,
		Targets: targets,
	}
}

func (s *service) toTarget(targetAdd *ManifestTargetAdd) *toolsv1.ManifestTarget {

	steps := []*toolsv1.ManifestStep{}
	for _, t := range targetAdd.Steps {
		steps = append(steps, s.ToStep(t))
	}
	return &toolsv1.ManifestTarget{
		Platform:     targetAdd.Platform,
		Architecture: targetAdd.Architecture,
		Steps:        steps,
	}
}

func (s *service) ToStep(stepAdd *ManifestStepAdd) *toolsv1.ManifestStep {
	with := map[string]any{}
	for k, v := range stepAdd.With {
		with[k] = v
	}
	return &toolsv1.ManifestStep{
		Action: stepAdd.Action,
		With:   with,
	}
}

func (s *service) RemoveTargets(version *toolsv1.Version, remove []*PlatformArchitectureCriteria) bool {
	return false
}

func (s *service) RemoveVersions(name string, removals []string) (bool, error) {
	return false, nil
}

func (s *service) SaveVersion(toolName string, version string, data []byte) error {
	s.logger.Tracef("feedService.SaveVersion %s@%s", toolName, version)
	return s.versionRepository.SaveRaw(toolName, version, data)
}

func (s *service) VersionExists(toolName string, version string) (bool, error) {
	return s.versionRepository.Exists(toolName, version)
}

func (s *service) Generate(request *GenerateRequest) (*GenerateResponse, error) {
	return nil, nil
}
