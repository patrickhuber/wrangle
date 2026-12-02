package config

import (
	"fmt"
	"sort"
	"strings"

	"github.com/patrickhuber/wrangle/internal/global"
)

type Scope string

const (
	ScopeNearest Scope = "nearest"
	ScopeLocal   Scope = "local"
	ScopeUser    Scope = "user"
	ScopeSystem  Scope = "system"
)

type Source struct {
	Scope  Scope
	Path   string
	Exists bool
}

func ValidateScope(scope Scope) error {
	switch scope {
	case ScopeNearest, ScopeLocal, ScopeUser, ScopeSystem:
		return nil
	default:
		return fmt.Errorf("invalid scope %q (expected nearest, local, user, or system)", scope)
	}
}

func (r *Repository) Sources() ([]Source, error) {
	options, err := r.Options()
	if err != nil {
		return nil, err
	}
	return r.sources(options, true)
}

func (r *Repository) sources(options Options, local bool) ([]Source, error) {
	sources := []Source{{Scope: ScopeSystem, Path: options.SystemFile}, {Scope: ScopeUser, Path: options.UserFile}}
	if local {
		files, err := r.LocalFiles()
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			sources = append(sources, Source{Scope: ScopeLocal, Path: file})
		}
	}
	for i := range sources {
		exists, err := r.fs.Exists(sources[i].Path)
		if err != nil {
			return nil, fmt.Errorf("check configuration %q: %w", sources[i].Path, err)
		}
		sources[i].Exists = exists
	}
	return sources, nil
}

// LocalFiles returns matching files from the current directory upward.
func (r *Repository) LocalFiles() ([]string, error) {
	dir, err := r.os.WorkingDirectory()
	if err != nil {
		return nil, fmt.Errorf("get working directory: %w", err)
	}
	var files []string
	for {
		parent := r.path.Dir(dir)
		if parent == dir {
			break
		}
		entries, err := r.fs.ReadDir(dir)
		if err != nil {
			return nil, fmt.Errorf("read configuration directory %q: %w", dir, err)
		}
		var matches []string
		for _, entry := range entries {
			name := entry.Name()
			ext := r.path.Ext(name)
			if !entry.IsDir() && strings.HasSuffix(strings.TrimSuffix(name, ext), ".wrangle") {
				switch ext {
				case ".toml", ".yml", ".yaml", ".json", ".env":
					matches = append(matches, r.path.Join(dir, name))
				}
			}
		}
		sort.Strings(matches)
		files = append(files, matches...)
		dir = parent
	}
	return files, nil
}

func (r *Repository) Target(scope Scope) (string, error) {
	if err := ValidateScope(scope); err != nil {
		return "", err
	}
	if scope == ScopeNearest || scope == ScopeLocal {
		files, err := r.LocalFiles()
		if err != nil {
			return "", err
		}
		if len(files) > 0 {
			dir := r.path.Dir(files[0])
			if len(files) > 1 && r.path.Dir(files[1]) == dir {
				return "", fmt.Errorf("multiple local config files in %q; cannot choose one", dir)
			}
			if r.path.Ext(files[0]) == ".env" {
				return "", fmt.Errorf("cannot edit local config file %q: .env format is not supported", files[0])
			}
			return files[0], nil
		}
		if scope == ScopeLocal {
			dir, err := r.os.WorkingDirectory()
			if err != nil {
				return "", err
			}
			return r.path.Join(dir, global.LocalConfigurationFileName), nil
		}
	}
	options, err := r.Options()
	if err != nil {
		return "", err
	}
	if scope == ScopeSystem {
		return options.SystemFile, nil
	}
	if scope == ScopeUser {
		return options.UserFile, nil
	}
	for _, file := range []string{options.UserFile, options.SystemFile} {
		exists, err := r.fs.Exists(file)
		if err != nil {
			return "", err
		}
		if exists {
			return file, nil
		}
	}
	return "", fmt.Errorf("no existing local, user, or system config file found")
}
