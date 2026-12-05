package restore

import (
	"fmt"

	"github.com/patrickhuber/go-log"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/patrickhuber/wrangle/internal/install"
)

type Request struct {
	Force bool
}

type Service interface {
	Execute(r *Request) error
}

type service struct {
	configuration config.Service
	install       install.Service
	log           log.Logger
}

func NewService(
	configuration config.Service,
	install install.Service,
	log log.Logger,
) Service {
	return &service{
		configuration: configuration,
		install:       install,
		log:           log,
	}
}

func (s *service) Execute(r *Request) error {
	cfg, err := s.configuration.Get()
	if err != nil {
		return fmt.Errorf("RestoreService : unable to get configuration: %w", err)
	}

	if len(cfg.Spec.Tools) == 0 {
		s.log.Infof("no tools found in configuration")
		return nil
	}

	var errors []error
	for _, tool := range cfg.Spec.Tools {
		s.log.Infof("restoring tool %s@%s", tool.Name, tool.Version)
		err := s.install.Execute(&install.Request{
			Tool:    tool.Name,
			Version: tool.Version,
			Force:   r.Force,
		})
		if err != nil {
			s.log.Warnf("failed to restore tool %s@%s: %v", tool.Name, tool.Version, err)
			errors = append(errors, fmt.Errorf("tool %s@%s: %w", tool.Name, tool.Version, err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("RestoreService : %d tool(s) failed to restore", len(errors))
	}
	return nil
}
