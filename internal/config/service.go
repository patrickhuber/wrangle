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
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/global"
)

type Service interface {
	Get() (configv1.Config, error)
}

// Options are resolved independently of configuration files.
type Options struct {
	Root       string
	Bin        string
	Tools      string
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
		Tools:      value(global.FlagTools, global.EnvTools, GetDefaultToolsPath(r.path, root)),
		SystemFile: value(global.FlagSystemConfig, global.EnvSystemConfig, GetDefaultSystemConfigPath(r.path, root)),
		UserFile:   value(global.FlagUserConfig, global.EnvUserConfig, GetDefaultUserConfigPath(r.path, home)),
	}, nil
}

func (r *Repository) Get() (configv1.Config, error) {
	return r.load(true)
}

// LoadBase omits project configuration, as required during bootstrap.
func (r *Repository) LoadBase() (configv1.Config, error) {
	return r.load(false)
}

func (r *Repository) load(local bool) (configv1.Config, error) {
	options, err := r.Options()
	if err != nil {
		return configv1.Config{}, err
	}
	sources, err := r.sources(options, local)
	if err != nil {
		return configv1.Config{}, err
	}

	cfg := configv1.Config{Spec: configv1.Spec{Environment: map[string]string{}}}
	for _, source := range sources {
		if !source.Exists && source.Scope != ScopeLocal {
			return configv1.Config{}, fmt.Errorf("%w: %s config file %s does not exist. Run `wrangle bootstrap` to create it", iofs.ErrNotExist, source.Scope, source.Path)
		}
		layer, err := r.readLayer(source.Path)
		if err != nil {
			return configv1.Config{}, fmt.Errorf("read configuration %q: %w", source.Path, err)
		}
		mergeConfig(&cfg, layer)
	}

	// Runtime paths are also exported for compatibility with shell integration.
	cfg.Spec.Environment[global.EnvRoot] = options.Root
	cfg.Spec.Environment[global.EnvBin] = options.Bin
	cfg.Spec.Environment[global.EnvTools] = options.Tools
	cfg.Spec.Environment[global.EnvSystemConfig] = options.SystemFile
	cfg.Spec.Environment[global.EnvUserConfig] = options.UserFile
	return cfg, nil
}

func (r *Repository) readLayer(file string) (configv1.Config, error) {
	if strings.EqualFold(r.path.Ext(file), ".env") {
		data, err := r.fs.ReadFile(file)
		if err != nil {
			return configv1.Config{}, err
		}
		values, err := godotenv.UnmarshalBytes(data)
		if err != nil {
			return configv1.Config{}, err
		}
		var cfg configv1.Config
		err = mapstructure.Decode(values, &cfg)
		return cfg, err
	}
	return ReadFile(r.fs, file)
}

// The earlier layer wins scalar conflicts; lists retain the historical
// concatenation order (later layers first).
func mergeConfig(dst *configv1.Config, src configv1.Config) {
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
	dst.Spec.Vaults = append(src.Spec.Vaults, dst.Spec.Vaults...)
	dst.Spec.Tools = append(src.Spec.Tools, dst.Spec.Tools...)
	dst.Spec.Variables = append(src.Spec.Variables, dst.Spec.Variables...)
}
