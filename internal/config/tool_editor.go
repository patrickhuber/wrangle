package config

import (
	"fmt"

	"github.com/patrickhuber/go-log"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
)

type ToolEditor interface {
	AddTool(scope Scope, name, version string) error
}

type toolEditor struct {
	log        log.Logger
	repository *Repository
}

func NewToolEditor(log log.Logger, repository *Repository) ToolEditor {
	return &toolEditor{log: log, repository: repository}
}

func (s *toolEditor) AddTool(scope Scope, name, version string) error {
	if name == "" {
		return fmt.Errorf("tool name is required")
	}
	if version == "" {
		version = configv1.TagLatest
	}
	updated := false
	err := s.repository.Edit(scope, true, func(cfg *configv1.Config) error {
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
		return nil
	})
	if err != nil {
		return err
	}
	if updated {
		s.log.Infof("updated tool %s@%s", name, version)
	} else {
		s.log.Infof("added tool %s@%s", name, version)
	}
	return nil
}
