package git

import (
	"errors"
	"fmt"
	"os"
	"reflect"

	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/util"
	"github.com/go-viper/mapstructure/v2"
	"github.com/patrickhuber/go-cross/arch"
	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/go-cross/platform"
	"github.com/patrickhuber/go-log"
	toolsv1 "github.com/patrickhuber/wrangle/internal/api/tools/v1"
	"github.com/patrickhuber/wrangle/internal/feed"
	"gopkg.in/yaml.v3"
)

type versionRepository struct {
	fs               billy.Filesystem
	workingDirectory string
	logger           log.Logger
	path             filepath.Provider
}

func NewVersionRepository(fs billy.Filesystem, logger log.Logger, path filepath.Provider, workingDirectory string) feed.VersionRepository {
	return &versionRepository{
		fs:               fs,
		workingDirectory: workingDirectory,
		logger:           logger,
		path:             path,
	}
}

func (s *versionRepository) List(name string) ([]*toolsv1.Version, error) {
	s.logger.Tracef("versionRepository.List %s", name)
	toolDirectory := s.path.Join(s.workingDirectory, name)
	files, err := s.fs.ReadDir(toolDirectory)
	if err != nil {
		return nil, err
	}
	versions := []*toolsv1.Version{}
	for _, f := range files {
		if !f.IsDir() {
			continue
		}
		version, err := s.Get(name, f.Name())
		if err != nil {
			return nil, err
		}
		versions = append(versions, version)
	}
	return versions, nil
}

func (s *versionRepository) Get(name string, version string) (*toolsv1.Version, error) {
	s.logger.Tracef("versionRepository.Get %s@%s", name, version)
	manifest, err := s.GetManifest(name, version)
	if err != nil {
		return nil, err
	}
	v := &toolsv1.Version{
		Version:  manifest.Tool.Version,
		Manifest: manifest,
	}
	return v, nil
}

func (s *versionRepository) Exists(name string, version string) (bool, error) {
	_, err := s.fs.Stat(s.path.Join(s.workingDirectory, name, version, "tool.yml"))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (s *versionRepository) GetManifest(name string, version string) (*toolsv1.Manifest, error) {
	s.logger.Tracef("versionRepository.GetManifest %s@%s", name, version)
	manifestPath := s.path.Join(s.workingDirectory, name, version, "tool.yml")
	content, err := util.ReadFile(s.fs, manifestPath)
	if err != nil {
		return nil, fmt.Errorf("%w %s", err, manifestPath)
	}

	// validate with mapstructure tool
	// convert to object
	var obj any
	err = yaml.Unmarshal(content, &obj)
	if err != nil {
		return nil, err
	}

	// then map to struct and validate
	manifest := &toolsv1.Manifest{}
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		Result:      manifest,
		ErrorUnused: true,
		ErrorUnset:  true,
		DecodeHook:  decodeHook,
	})
	if err != nil {
		return nil, err
	}

	err = decoder.Decode(obj)
	if err != nil {
		return nil, fmt.Errorf("unable to decode manifest for tool '%s' version '%s' %w", name, version, err)
	}

	return manifest, nil
}

func decodeHook(fromType reflect.Type, toType reflect.Type, from any) (any, error) {
	switch toType {
	case reflect.TypeOf((*platform.Platform)(nil)).Elem():
		return platform.Parse(from.(string)), nil
	case reflect.TypeOf((*arch.Arch)(nil)).Elem():
		return arch.Parse(from.(string)), nil
	}
	return from, nil
}

func (s *versionRepository) Save(name string, version *toolsv1.Version) error {
	s.logger.Tracef("versionRepository.Save %s@%s", name, version.Version)

	manifest := version.Manifest

	versionPath := s.path.Join(s.workingDirectory, name, version.Version)
	err := s.fs.MkdirAll(versionPath, 0775)
	if err != nil {
		return err
	}

	content, err := yaml.Marshal(manifest)
	if err != nil {
		return err
	}

	versionToolPath := s.path.Join(versionPath, "tool.yml")
	return util.WriteFile(s.fs, versionToolPath, content, 0644)
}

func (s *versionRepository) SaveRaw(name string, version string, data []byte) error {
	s.logger.Tracef("versionRepository.SaveRaw %s@%s", name, version)
	versionPath := s.path.Join(s.workingDirectory, name, version)
	err := s.fs.MkdirAll(versionPath, 0775)
	if err != nil {
		return err
	}
	versionToolPath := s.path.Join(versionPath, "tool.yml")
	return util.WriteFile(s.fs, versionToolPath, data, 0644)
}

func (s *versionRepository) Remove(name string, version string) error {
	path := s.path.Join(s.workingDirectory, name, version)
	return s.fs.Remove(path)
}
