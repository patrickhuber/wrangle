package config

import (
	"fmt"

	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/go-cross/fs"
	"github.com/patrickhuber/go-log"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
)

type ToolEditor interface {
	AddTool(scope Scope, name, version string) error
}

type toolEditor struct {
	fs         fs.FS
	path       filepath.Provider
	log        log.Logger
	repository *Repository
}

func NewToolEditor(fs fs.FS, path filepath.Provider, log log.Logger, repository *Repository) ToolEditor {
	return &toolEditor{fs: fs, path: path, log: log, repository: repository}
}

func (s *toolEditor) AddTool(scope Scope, name, version string) error {
	if name == "" {
		return fmt.Errorf("tool name is required")
	}
	if scope == "" {
		scope = ScopeNearest
	}
	if err := ValidateScope(scope); err != nil {
		return err
	}
	file, err := s.repository.Target(scope)
	if err != nil {
		return err
	}
	exists, err := s.fs.Exists(file)
	if err != nil {
		return fmt.Errorf("unable to check config file: %w", err)
	}
	cfg := configv1.Empty()
	if exists {
		cfg, err = ReadFile(s.fs, file)
		if err != nil {
			return fmt.Errorf("unable to read config file '%s': %w", file, err)
		}
	} else {
		if err := s.fs.MkdirAll(s.path.Dir(file), 0755); err != nil {
			return fmt.Errorf("unable to create config directory: %w", err)
		}
		s.log.Infof("creating config file '%s'", file)
	}
	if version == "" {
		version = configv1.TagLatest
	}
	updated := false
	for idx, tool := range cfg.Spec.Tools {
		if tool.Name == name {
			cfg.Spec.Tools[idx].Version = version
			updated = true
			break
		}
	}
	if !updated {
		cfg.Spec.Tools = append(cfg.Spec.Tools, configv1.Tool{Name: name, Version: version})
	}
	if err := WriteFile(s.fs, file, cfg); err != nil {
		return fmt.Errorf("unable to write config file '%s': %w", file, err)
	}
	if updated {
		s.log.Infof("updated tool %s@%s in '%s'", name, version, file)
	} else {
		s.log.Infof("added tool %s@%s to '%s'", name, version, file)
	}
	return nil
}
