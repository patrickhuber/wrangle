package fs

import (
	"fmt"
	"reflect"

	"github.com/go-viper/mapstructure/v2"
	"github.com/patrickhuber/go-cross/arch"
	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/go-cross/fs"
	"github.com/patrickhuber/go-cross/platform"
	toolsv1 "github.com/patrickhuber/wrangle/internal/api/tools/v1"
	"github.com/patrickhuber/wrangle/internal/feed"
	"gopkg.in/yaml.v3"
)

type versionRepository struct {
	fs               fs.FS
	workingDirectory string
	path             filepath.Provider
}

func NewVersionRepository(fs fs.FS, path filepath.Provider, workingDirectory string) feed.VersionRepository {
	return &versionRepository{
		fs:               fs,
		path:             path,
		workingDirectory: workingDirectory,
	}
}

func (r *versionRepository) Save(name string, version *toolsv1.Version) error {
	data, err := yaml.Marshal(version.Manifest)
	if err != nil {
		return err
	}
	return r.writeVersionFile(name, version.Version, data)
}

func (r *versionRepository) SaveRaw(name string, version string, data []byte) error {
	return r.writeVersionFile(name, version, data)
}

func (r *versionRepository) writeVersionFile(name string, version string, data []byte) error {
	versionPath := r.GetVersionFolderPath(name, version)
	if err := r.fs.MkdirAll(versionPath, 0775); err != nil {
		return err
	}
	return r.fs.WriteFile(r.GetVersionFilePath(name, version), data, 0644)
}

func (r *versionRepository) Get(name string, version string) (*toolsv1.Version, error) {
	versionFile := r.GetVersionFilePath(name, version)
	data, err := r.fs.ReadFile(versionFile)
	if err != nil {
		return nil, err
	}

	var obj any
	err = yaml.Unmarshal(data, &obj)
	if err != nil {
		return nil, err
	}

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

	if manifest.Tool == nil {
		return nil, fmt.Errorf("invalid tool %s. manifest.Tool is nil", versionFile)
	}
	v := &toolsv1.Version{
		Version:  manifest.Tool.Version,
		Manifest: manifest,
	}
	return v, nil
}

func (r *versionRepository) Exists(name string, version string) (bool, error) {
	return r.fs.Exists(r.GetVersionFilePath(name, version))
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

func (r *versionRepository) List(name string) ([]*toolsv1.Version, error) {
	toolPath := r.GetToolFolderPath(name)
	files, err := r.fs.ReadDir(toolPath)
	if err != nil {
		return nil, err
	}
	versions := []*toolsv1.Version{}
	for _, file := range files {
		if !file.IsDir() {
			continue
		}
		version, err := r.Get(name, file.Name())
		if err != nil {
			return nil, err
		}
		versions = append(versions, version)
	}
	return versions, nil
}

func (r *versionRepository) Remove(name string, version string) error {
	versionPath := r.path.Join(r.workingDirectory, name, version)
	return r.fs.RemoveAll(versionPath)
}

func (r *versionRepository) GetToolFolderPath(name string) string {
	return r.path.Join(r.workingDirectory, name)
}

func (r *versionRepository) GetVersionFilePath(name, version string) string {
	return r.path.Join(r.GetVersionFolderPath(name, version), "tool.yml")
}

func (r *versionRepository) GetVersionFolderPath(name, version string) string {
	return r.path.Join(r.GetToolFolderPath(name), version)
}
