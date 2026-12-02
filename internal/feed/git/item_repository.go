package git

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/util"
	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/go-log"
	toolsv1 "github.com/patrickhuber/wrangle/internal/api/tools/v1"
	"github.com/patrickhuber/wrangle/internal/feed"
	"gopkg.in/yaml.v3"
)

const (
	PlatformsFile = "platforms.yml"
	ResourceFile  = "resource.yml"
	StateFile     = "state.yml"
	TemplateFile  = "template.yml"
)

type itemRepository struct {
	fs               billy.Filesystem
	path             filepath.Provider
	workingDirectory string
	logger           log.Logger
}

func NewItemRepository(fs billy.Filesystem, path filepath.Provider, logger log.Logger, workingDirectory string) feed.ItemRepository {
	return &itemRepository{
		fs:               fs,
		workingDirectory: workingDirectory,
		logger:           logger,
		path:             path,
	}
}

func (r *itemRepository) List(options ...feed.ItemGetOption) ([]*feed.Item, error) {
	files, err := r.fs.ReadDir(r.workingDirectory)
	if err != nil {
		return nil, fmt.Errorf("read feed directory %q: %w", r.workingDirectory, err)
	}
	include := &feed.ItemGetInclude{}
	for _, option := range options {
		option(include)
	}
	items := []*feed.Item{}
	for _, f := range files {
		if !f.IsDir() {
			continue
		}
		if include.SkipMissingResource {
			resourcePath := r.path.Join(r.GetItemPath(f.Name()), ResourceFile)
			_, err := r.fs.Stat(resourcePath)
			if errors.Is(err, fs.ErrNotExist) {
				r.logger.Infof("skipping feed tool %s: missing %s", f.Name(), ResourceFile)
				continue
			}
			if err != nil {
				return nil, fmt.Errorf("check resource file for tool %s: %w", f.Name(), err)
			}
		}
		item, err := r.Get(f.Name(), options...)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *itemRepository) Get(name string, options ...feed.ItemGetOption) (*feed.Item, error) {
	r.logger.Tracef("itemRepository.Get %s", name)
	toolPath := r.path.Join(r.workingDirectory, name)
	_, err := r.fs.Stat(toolPath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w : tool %s %w", feed.ErrNotFound, name, err)
	}

	if err != nil {
		return nil, err
	}
	item := &feed.Item{
		Tool: &toolsv1.Tool{
			Name: name,
		},
	}
	include := &feed.ItemGetInclude{
		Platforms: true,
		State:     true,
		Template:  true,
		Resource:  true,
	}
	for _, option := range options {
		option(include)
	}
	if include.Platforms {
		platforms, err := r.getPlatforms(name)
		if err != nil {
			return nil, err
		}
		item.Platforms = platforms
	}
	if include.State {
		state, err := r.getState(name)
		if err != nil {
			if !include.StateOptional || !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
		} else {
			item.State = state
		}
	}
	if include.Template {
		template, err := r.getTemplate(name)
		if err != nil {
			return nil, err
		}
		item.Template = template
	}
	if !include.Resource {
		return item, nil
	}
	resource, err := r.getResource(name)
	if err != nil {
		return nil, err
	}
	item.Resource = resource
	return item, nil
}

func (r *itemRepository) getPlatforms(toolName string) ([]*feed.Platform, error) {
	platforms := &feed.Platforms{
		Platforms: []*feed.Platform{},
	}
	err := r.getObject(toolName, PlatformsFile, &platforms)
	return platforms.Platforms, err
}

func (r *itemRepository) getState(toolName string) (*feed.State, error) {
	state := &feed.State{}
	err := r.getObject(toolName, StateFile, state)
	return state, err
}

func (r *itemRepository) getTemplate(toolName string) (string, error) {
	content, err := r.readFile(toolName, TemplateFile)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func (r *itemRepository) getResource(toolName string) (*feed.ResourceConfig, error) {
	content, err := r.readFile(toolName, ResourceFile)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	wrapper := &feed.ItemResourceFile{}
	if err := yaml.Unmarshal(content, wrapper); err != nil {
		return nil, err
	}
	return wrapper.Resource, nil
}

func (r *itemRepository) getObject(toolName, fileName string, out any) error {
	content, err := r.readFile(toolName, fileName)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(content, out)
}

func (r *itemRepository) GetItemPath(name string) string {
	return r.path.Join(r.workingDirectory, name)
}

func (r *itemRepository) readFile(name, fileName string) ([]byte, error) {
	itemPath := r.GetItemPath(name)
	filePath := r.path.Join(itemPath, fileName)
	data, err := util.ReadFile(r.fs, filePath)
	if err != nil {
		return nil, fmt.Errorf("reading %s for tool %s: %w", filePath, name, err)
	}
	return data, nil
}

func (r *itemRepository) Save(item *feed.Item, options ...feed.ItemSaveOption) error {
	err := r.fs.MkdirAll(r.GetItemPath(item.Tool.Name), 0775)
	if err != nil {
		return err
	}
	include := &feed.ItemSaveInclude{
		Platforms: true,
		State:     true,
		Template:  true,
	}
	for _, option := range options {
		option(include)
	}

	if include.Platforms {
		err = r.SavePlatforms(item.Tool.Name, item.Platforms)
		if err != nil {
			return err
		}
	}

	if include.State {
		err = r.SaveState(item.Tool.Name, item.State)
		if err != nil {
			return err
		}
	}

	if !include.Template {
		err = r.SaveTemplate(item.Tool.Name, item.Template)
		if err != nil {
			return err
		}
	}
	return r.SaveTemplate(item.Tool.Name, item.Template)
}

func (r *itemRepository) SavePlatforms(toolName string, platforms []*feed.Platform) error {
	p := &feed.Platforms{
		Platforms: platforms,
	}
	return r.SaveObject(toolName, PlatformsFile, p)
}

func (r *itemRepository) SaveState(toolName string, state *feed.State) error {
	return r.SaveObject(toolName, StateFile, state)
}

func (r *itemRepository) SaveTemplate(toolName string, template string) error {
	return r.WriteFile(toolName, TemplateFile, []byte(template))
}

func (r *itemRepository) SaveObject(toolName string, fileName string, object any) error {
	content, err := yaml.Marshal(object)
	if err != nil {
		return err
	}
	return r.WriteFile(toolName, fileName, content)
}

func (r *itemRepository) WriteFile(name string, fileName string, content []byte) error {
	itemPath := r.GetItemPath(name)
	filePath := r.path.Join(itemPath, fileName)
	return util.WriteFile(r.fs, filePath, content, 0644)
}
