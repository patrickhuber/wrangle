package bootstrap

import (
	"fmt"

	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/go-cross/fs"
	"github.com/patrickhuber/go-log"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/patrickhuber/wrangle/internal/global"
	"github.com/patrickhuber/wrangle/internal/install"
)

type service struct {
	install       install.Service
	configuration *config.Repository
	defaults      config.SystemDefaultProvider
	logger        log.Logger        `inject:"logger"`
	fs            fs.FS             `inject:"fs"`
	path          filepath.Provider `inject:"filepath"`
}

type Request struct {
	Force bool
}

type Service interface {
	Execute(r *Request) error
}

func NewService(
	install install.Service,
	configuration *config.Repository,
	defaults config.SystemDefaultProvider,
	logger log.Logger,
	fs fs.FS,
	path filepath.Provider) Service {
	return &service{
		install:       install,
		configuration: configuration,
		defaults:      defaults,
		logger:        logger,
		fs:            fs,
		path:          path,
	}
}

// Execute executes the bootstrap request
// bootstrap
//   - creates the global configuration file if it doesn't exist
//     the file is then integrated into the current configuration
//   - creates the user configuration file if it doesn't exist
//     the file is then integrated into the current configuration
//   - installs any packages in the packages directory
func (b *service) Execute(r *Request) error {

	b.logger.Debugln("bootstrap")

	options, err := b.configuration.Options()
	if err != nil {
		return err
	}
	for _, file := range []string{options.SystemFile, options.UserFile} {
		if err := b.fs.MkdirAll(b.path.Dir(file), 0755); err != nil {
			return fmt.Errorf("create configuration directory for %q: %w", file, err)
		}
	}
	if err := config.WriteFileIfNotExists(b.fs, options.SystemFile, func() (config.Config, error) {
		return b.defaults.GetDefault(options.Root), nil
	}); err != nil {
		return fmt.Errorf("create system configuration: %w", err)
	}
	if err := config.WriteFileIfNotExists(b.fs, options.UserFile, func() (config.Config, error) {
		return config.Empty(), nil
	}); err != nil {
		return fmt.Errorf("create user configuration: %w", err)
	}

	cfg, err := b.configuration.LoadBase()
	if err != nil {
		return err
	}

	// make sure the bin directory exists
	binDirectory := cfg.Spec.Environment[global.EnvBin]
	err = b.fs.MkdirAll(binDirectory, 0755)
	if err != nil {
		return fmt.Errorf("BootstrapService : failed to create bin directory %s: %w", binDirectory, err)
	}

	return b.installPackages(cfg, r.Force)
}

func (b *service) installPackages(cfg config.Config, force bool) error {
	b.logger.Debugln("install packages")
	for _, pkg := range cfg.Spec.Packages {
		request := &install.Request{
			Package: pkg.Name,
			Version: pkg.Version,
			Force:   force,
		}
		b.logger.Debugf("install %s@%s", pkg.Name, pkg.Version)
		err := b.install.Execute(request)
		if err != nil {
			return fmt.Errorf("failed to install package %s@%s: %w", pkg.Name, pkg.Version, err)
		}
	}
	return nil
}
