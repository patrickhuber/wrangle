package config

import (
	"fmt"
	iofs "io/fs"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"github.com/joho/godotenv"
	"github.com/patrickhuber/go-cross/env"
	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/go-cross/fs"
	"github.com/patrickhuber/go-cross/os"
	"github.com/patrickhuber/wrangle/internal/global"
)

type Service interface {
	Get() (Config, error)
}

// Options are resolved independently of configuration files.
type Options struct {
	Root       string
	Bin        string
	Packages   string
	SystemFile string
	UserFile   string
}

type Repository struct {
	env  env.Environment
	fs   fs.FS
	path filepath.Provider
	os   os.OS
	cli  CliContext
}

func NewRepository(env env.Environment, fs fs.FS, path filepath.Provider, os os.OS, cli CliContext) *Repository {
	return &Repository{env: env, fs: fs, path: path, os: os, cli: cli}
}

func NewService(repository *Repository) Service {
	return repository
}

func (r *Repository) Options() (Options, error) {
	value := func(flag, name, fallback string) string {
		if r.cli != nil && r.cli.IsSet(flag) && r.cli.String(flag) != "" {
			return r.cli.String(flag)
		}
		if v, ok := r.env.Lookup(name); ok && v != "" {
			return v
		}
		return fallback
	}

	root := value(global.FlagRoot, global.EnvRoot, "")
	if root == "" {
		var err error
		root, err = GetRoot(r.env, r.path, r.os.Platform())
		if err != nil {
			return Options{}, err
		}
	}
	home, err := r.os.Home()
	if err != nil {
		return Options{}, err
	}
	return Options{
		Root:       root,
		Bin:        value(global.FlagBin, global.EnvBin, GetDefaultBinPath(r.path, root)),
		Packages:   value(global.FlagPackages, global.EnvPackages, GetDefaultPackagesPath(r.path, root)),
		SystemFile: value(global.FlagSystemConfig, global.EnvSystemConfig, GetDefaultSystemConfigPath(r.path, root)),
		UserFile:   value(global.FlagUserConfig, global.EnvUserConfig, GetDefaultUserConfigPath(r.path, home)),
	}, nil
}

func (r *Repository) Get() (Config, error) {
	return r.load(true)
}

// LoadBase omits project configuration, as required during bootstrap.
func (r *Repository) LoadBase() (Config, error) {
	return r.load(false)
}

func (r *Repository) load(local bool) (Config, error) {
	options, err := r.Options()
	if err != nil {
		return Config{}, err
	}
	sources, err := r.sources(options, local)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{Spec: Spec{Environment: map[string]string{}}}
	for _, source := range sources {
		if !source.Exists && source.Scope != ScopeLocal {
			return Config{}, fmt.Errorf("%w: %s config file %s does not exist. Run `wrangle bootstrap` to create it", iofs.ErrNotExist, source.Scope, source.Path)
		}
		layer, err := r.readLayer(source.Path)
		if err != nil {
			return Config{}, fmt.Errorf("read configuration %q: %w", source.Path, err)
		}
		mergeConfig(&cfg, layer)
	}

	// Runtime paths are also exported for compatibility with shell integration.
	cfg.Spec.Environment[global.EnvRoot] = options.Root
	cfg.Spec.Environment[global.EnvBin] = options.Bin
	cfg.Spec.Environment[global.EnvPackages] = options.Packages
	cfg.Spec.Environment[global.EnvSystemConfig] = options.SystemFile
	cfg.Spec.Environment[global.EnvUserConfig] = options.UserFile
	return cfg, nil
}

func (r *Repository) readLayer(file string) (Config, error) {
	if strings.EqualFold(r.path.Ext(file), ".env") {
		data, err := r.fs.ReadFile(file)
		if err != nil {
			return Config{}, err
		}
		values, err := godotenv.UnmarshalBytes(data)
		if err != nil {
			return Config{}, err
		}
		var cfg Config
		err = mapstructure.Decode(values, &cfg)
		return cfg, err
	}
	return ReadFile(r.fs, file)
}

// The earlier layer wins scalar conflicts; lists retain the historical
// concatenation order (later layers first).
func mergeConfig(dst *Config, src Config) {
	if dst.ApiVersion == "" {
		dst.ApiVersion = src.ApiVersion
	}
	if dst.Kind == "" {
		dst.Kind = src.Kind
	}
	for key, value := range src.Spec.Environment {
		if _, exists := dst.Spec.Environment[key]; !exists {
			dst.Spec.Environment[key] = value
		}
	}
	dst.Spec.Feeds = append(src.Spec.Feeds, dst.Spec.Feeds...)
	dst.Spec.Stores = append(src.Spec.Stores, dst.Spec.Stores...)
	dst.Spec.Packages = append(src.Spec.Packages, dst.Spec.Packages...)
	dst.Spec.Variables = append(src.Spec.Variables, dst.Spec.Variables...)
}
