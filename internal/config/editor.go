package config

import (
	"fmt"

	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
)

// Edit applies a change to one configuration source. Missing files are created
// only for add operations.
func (r *Repository) Edit(scope Scope, create bool, change func(*configv1.Config) error) error {
	if scope == "" {
		scope = ScopeNearest
	}
	file, err := r.Target(scope)
	if err != nil {
		return err
	}
	exists, err := r.fs.Exists(file)
	if err != nil {
		return fmt.Errorf("check configuration %q: %w", file, err)
	}
	cfg := configv1.Empty()
	if exists {
		cfg, err = ReadFile(r.fs, file)
		if err != nil {
			return fmt.Errorf("read configuration %q: %w", file, err)
		}
	} else if !create {
		return fmt.Errorf("configuration %q does not exist", file)
	}
	if err := change(&cfg); err != nil {
		return err
	}
	if !exists {
		if err := r.fs.MkdirAll(r.path.Dir(file), 0755); err != nil {
			return fmt.Errorf("create configuration directory for %q: %w", file, err)
		}
	}
	if err := WriteFile(r.fs, file, cfg); err != nil {
		return fmt.Errorf("write configuration %q: %w", file, err)
	}
	return nil
}
