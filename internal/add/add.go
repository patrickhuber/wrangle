package add

import (
	"fmt"

	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/go-cross/fs"
	"github.com/patrickhuber/go-log"
	"github.com/patrickhuber/wrangle/internal/config"
)

type Request struct {
	Package string
	Version string
	Scope   string
}

const (
	ScopeNearest = string(config.ScopeNearest)
	ScopeLocal   = string(config.ScopeLocal)
	ScopeUser    = string(config.ScopeUser)
	ScopeSystem  = string(config.ScopeSystem)
)

func ValidateScope(scope string) error {
	return config.ValidateScope(config.Scope(scope))
}

type Service interface {
	Execute(r *Request) error
}

type service struct {
	fs         fs.FS
	path       filepath.Provider
	log        log.Logger
	repository *config.Repository
}

func NewService(fs fs.FS, path filepath.Provider, log log.Logger, repository *config.Repository) Service {
	return &service{fs: fs, path: path, log: log, repository: repository}
}

func (s *service) Execute(r *Request) error {
	if r.Package == "" {
		return fmt.Errorf("package name is required")
	}
	scope := r.Scope
	if scope == "" {
		scope = ScopeNearest
	}
	if err := ValidateScope(scope); err != nil {
		return err
	}
	file, err := s.repository.Target(config.Scope(scope))
	if err != nil {
		return err
	}
	exists, err := s.fs.Exists(file)
	if err != nil {
		return fmt.Errorf("unable to check config file: %w", err)
	}
	cfg := config.Empty()
	if exists {
		cfg, err = config.ReadFile(s.fs, file)
		if err != nil {
			return fmt.Errorf("unable to read config file '%s': %w", file, err)
		}
	} else {
		if err := s.fs.MkdirAll(s.path.Dir(file), 0755); err != nil {
			return fmt.Errorf("unable to create config directory: %w", err)
		}
		s.log.Infof("creating config file '%s'", file)
	}
	version := r.Version
	if version == "" {
		version = config.TagLatest
	}
	updated := false
	for idx, pkg := range cfg.Spec.Packages {
		if pkg.Name == r.Package {
			cfg.Spec.Packages[idx].Version = version
			updated = true
			break
		}
	}
	if !updated {
		cfg.Spec.Packages = append(cfg.Spec.Packages, config.Package{Name: r.Package, Version: version})
	}
	if err := config.WriteFile(s.fs, file, cfg); err != nil {
		return fmt.Errorf("unable to write config file '%s': %w", file, err)
	}
	if updated {
		s.log.Infof("updated package %s@%s in '%s'", r.Package, version, file)
	} else {
		s.log.Infof("added package %s@%s to '%s'", r.Package, version, file)
	}
	return nil
}
