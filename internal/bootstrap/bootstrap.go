package bootstrap

import (
	"fmt"

	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/go-cross/fs"
	"github.com/patrickhuber/go-log"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/patrickhuber/wrangle/internal/global"
	"github.com/patrickhuber/wrangle/internal/restore"
)

type service struct {
	restore       restore.Service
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
	restore restore.Service,
	configuration *config.Repository,
	defaults config.SystemDefaultProvider,
	logger log.Logger,
	fs fs.FS,
	path filepath.Provider) Service {
	return &service{
		restore:       restore,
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
//   - installs any tools in the tools directory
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
	if err := config.WriteFileIfNotExists(b.fs, options.SystemFile, func() (configv1.Config, error) {
		return b.defaults.GetDefault(options.Root), nil
	}); err != nil {
		return fmt.Errorf("create system configuration: %w", err)
	}
	if err := config.WriteFileIfNotExists(b.fs, options.UserFile, func() (configv1.Config, error) {
		return configv1.Empty(), nil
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

	return b.restore.Execute(&restore.Request{Force: r.Force})
}
