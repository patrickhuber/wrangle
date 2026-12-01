package install

import (
	"fmt"
	"strings"

	"github.com/patrickhuber/go-log"

	"github.com/patrickhuber/go-cross/console"
	"github.com/patrickhuber/go-cross/filepath"
	"github.com/patrickhuber/go-cross/fs"
	"github.com/patrickhuber/go-cross/os"
	"github.com/patrickhuber/go-cross/platform"
	"github.com/patrickhuber/wrangle/internal/actions"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	toolsv1 "github.com/patrickhuber/wrangle/internal/api/tools/v1"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/patrickhuber/wrangle/internal/feed"
	"github.com/patrickhuber/wrangle/internal/oldfile"
	"github.com/patrickhuber/wrangle/internal/shim"
)

type service struct {
	configuration    config.Service
	fs               fs.FS
	serviceFactory   feed.ServiceFactory
	runner           actions.Runner
	opsys            os.OS
	metadataProvider actions.MetadataProvider
	path             filepath.Provider
	log              log.Logger
	shim             shim.Service
	console          console.Console
	oldFiles         *oldfile.Manager
}

type Request struct {
	Tool    string
	Version string
	Force   bool
}

type Service interface {
	Execute(r *Request) error
}

func NewService(
	fs fs.FS,
	serviceFactory feed.ServiceFactory,
	runner actions.Runner,
	o os.OS,
	configuration config.Service,
	metadataProvider actions.MetadataProvider,
	path filepath.Provider,
	oldFiles *oldfile.Manager,
	shim shim.Service,
	console console.Console,
	log log.Logger) Service {
	return &service{
		fs:               fs,
		serviceFactory:   serviceFactory,
		runner:           runner,
		opsys:            o,
		configuration:    configuration,
		metadataProvider: metadataProvider,
		path:             path,
		shim:             shim,
		console:          console,
		log:              log,
		oldFiles:         oldFiles,
	}
}

func (i *service) validate() error {
	if i.fs == nil {
		return fmt.Errorf("fs property must have a value")
	}
	if i.opsys == nil {
		return fmt.Errorf("opsys property must have a value")
	}
	if i.runner == nil {
		return fmt.Errorf("runner property must have a value")
	}
	if i.serviceFactory == nil {
		return fmt.Errorf("serviceFactory property must have a value")
	}
	if i.log == nil {
		return fmt.Errorf("log property must have a value")
	}
	if i.configuration == nil {
		return fmt.Errorf("configuration property must have a value")
	}
	if i.shim == nil {
		return fmt.Errorf("shim property must have a value")
	}
	if i.metadataProvider == nil {
		return fmt.Errorf("metadataProvider property must have a value")
	}
	if i.path == nil {
		return fmt.Errorf("path property must have a value")
	}
	if i.console == nil {
		return fmt.Errorf("console property must have a value")
	}
	if i.oldFiles == nil {
		return fmt.Errorf("oldFiles property must have a value")
	}
	return nil
}

func (i *service) Execute(r *Request) error {
	err := i.validate()
	if err != nil {
		return fmt.Errorf("InstallService : validation failed: %w", err)
	}

	i.log.Debugln("fetching configuration")
	cfg, err := i.configuration.Get()
	if err != nil {
		return fmt.Errorf("InstallService : unable to get configuration: %w", err)
	}

	i.log.Debugf("global configuration file contains %d feeds", len(cfg.Spec.Feeds))
	if len(cfg.Spec.Feeds) == 0 {
		return fmt.Errorf("InstallService : the global config file contains no feeds")
	}

	items, err := i.getItems(r.Tool, r.Version, &cfg)
	if err != nil {
		return fmt.Errorf("InstallService : unable to get tool items (tool:'%s', version:'%s'): %w", r.Tool, r.Version, err)
	}

	i.log.Debugf("found %d tools matching %s@%s", len(items), r.Tool, r.Version)
	if len(items) == 0 {
		return fmt.Errorf("InstallService : tool %s not found", r.Tool)
	}

	oneVersionMatched := false
	for _, item := range items {
		for _, v := range item.Tool.Versions {
			if v.Manifest == nil {
				i.log.Warnf("tool: %s, version: %s has no manifest", item.Tool.Name, v.Version)
				continue
			}

			i.log.Tracef("tool: %s, version: %s", v.Manifest.Tool.Name, v.Manifest.Tool.Version)
			oneVersionMatched = true

			// create a metadata object for the task runs so the task knows to which tool it belongs
			meta := i.metadataProvider.Get(&cfg, r.Tool, v.Version)

			// check if the tool version already exists
			exists, err := i.fs.Exists(meta.ToolVersionPath)
			if err != nil {
				return fmt.Errorf("InstallService : unable to check if tool version exists: %w", err)
			}

			if exists && !r.Force {
				i.log.Infof("tool %s@%s is already installed, skipping installation. Use --force to reinstall.", r.Tool, v.Version)
				continue
			}

			if exists && r.Force {
				i.log.Debugf("tool %s@%s already exists, will reinstall due to --force flag", r.Tool, v.Version)
				// Clean up any .old files in the directory before handling running executables
				i.log.Debugf("cleaning up *.old files in %s", meta.ToolVersionPath)
				err = i.oldFiles.Cleanup(meta.ToolVersionPath)
				if err != nil {
					i.log.Warnf("failed to cleanup old files: %v", err)
				}
				// Check if we need to handle currently running executable
				err = i.handleRunningExecutable(v.Manifest.Tool.Targets, meta)
				if err != nil {
					return err
				}
			}

			err = i.runTargets(
				v.Manifest.Tool.Name,
				v.Manifest.Tool.Version,
				v.Manifest.Tool.Targets,
				meta)

			if err != nil {
				return err
			}
		}
	}
	if !oneVersionMatched {
		return fmt.Errorf("InstallService : no tools were installed matching name '%s' and version '%s'", r.Tool, r.Version)
	}

	return nil
}

func (i *service) runTargets(
	toolName string,
	toolVersion string,
	targets []*toolsv1.ManifestTarget,
	meta *actions.Metadata) error {

	i.log.Debugf("InstallService : runTargets : current platform %s and architecture %s", i.opsys.Platform(), i.opsys.Architecture())

	var matchedTarget *toolsv1.ManifestTarget
	for _, target := range targets {

		// check if target matches, architecture and platform
		// we don't want to run windows actions on linux
		if !i.targetIsMatch(target) {
			i.log.Debugf("target %s %s does not match", target.Platform, target.Architecture)
			continue
		}

		i.log.Debugf("matched target %s %s", target.Platform, target.Architecture)
		matchedTarget = target

		// once we match a target, no need to process additional targets
		break
	}

	if matchedTarget == nil {
		return fmt.Errorf("no targets in the tool %s@%s match %s %s", toolName, toolVersion, i.opsys.Platform(), i.opsys.Architecture())
	}

	err := i.runSteps(matchedTarget.Steps, meta)
	if err != nil {
		return err
	}

	for _, exec := range matchedTarget.Executables {
		execPath := i.path.Join(meta.ToolVersionPath, exec)
		ok, err := i.fs.Exists(execPath)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		err = i.setExecutable(execPath)
		if err != nil {
			return err
		}
		err = i.shimExecutable(execPath)
		if err != nil {
			return err
		}
	}
	return nil
}

func (i *service) setExecutable(execPath string) error {
	// windows platform will throw path error so skip here
	if platform.IsWindows(i.opsys.Platform()) {
		return nil
	}
	return i.fs.Chmod(execPath, 0755)
}

func (i *service) shimExecutable(execPath string) error {
	shell := "bash"
	if platform.IsWindows(i.opsys.Platform()) {
		shell = "powershell"
	}
	return i.shim.Execute(&shim.Request{
		Shell:       shell,
		Executables: []string{execPath},
	})
}

func (i *service) runSteps(steps []*toolsv1.ManifestStep, meta *actions.Metadata) error {
	i.log.Debugf("found %d steps", len(steps))
	for _, step := range steps {
		i.log.Debugf("running task %s", step.Action)
		action := i.transformManifestStepToAction(step)
		err := i.runner.Run(action, meta)
		if err != nil {
			return err
		}
	}
	return nil
}

func (i *service) getItems(name string, version string, cfg *configv1.Config) ([]*feed.Item, error) {
	items := []*feed.Item{}
	for _, f := range cfg.Spec.Feeds {
		svc, err := i.serviceFactory.Create(f)
		if err != nil {
			return nil, err
		}
		request := i.createListItemRequest(name, version)
		response, err := svc.List(request)
		if err != nil {
			return nil, err
		}
		if len(response.Items) == 0 {
			continue
		}
		items = response.Items
		break
	}
	return items, nil
}

func (i *service) targetIsMatch(target *toolsv1.ManifestTarget) bool {
	return i.opsys.Architecture() == target.Architecture && i.opsys.Platform() == target.Platform
}

func (i *service) transformManifestStepToAction(action *toolsv1.ManifestStep) *actions.Action {
	parameters := map[string]any{}
	for k, p := range action.With {
		parameters[k] = p
	}
	return &actions.Action{
		Type:       action.Action,
		Parameters: parameters,
	}
}

func (i *service) createListItemRequest(name, version string) *feed.ListRequest {
	predicate := &feed.ItemReadExpandToolPredicate{}
	version = strings.TrimSpace(version)
	if strings.EqualFold(version, configv1.TagLatest) || strings.EqualFold(version, "") {
		predicate.Latest = true
	} else {
		predicate.Version = version
	}
	return &feed.ListRequest{
		Where: []*feed.ItemReadAnyOf{
			{
				AnyOf: []*feed.ItemReadAllOf{
					{
						AllOf: []*feed.ItemReadPredicate{
							{
								Name: name,
							},
						},
					},
				},
			},
		},
		Expand: &feed.ItemReadExpand{
			Tool: &feed.ItemReadExpandTool{
				Where: []*feed.ItemReadExpandToolAnyOf{
					{
						AnyOf: []*feed.ItemReadExpandToolAllOf{
							{
								AllOf: []*feed.ItemReadExpandToolPredicate{
									predicate,
								},
							},
						},
					},
				},
			},
		},
	}
}

func (i *service) handleRunningExecutable(targets []*toolsv1.ManifestTarget, meta *actions.Metadata) error {
	// Get the currently running executable path
	currentExe, err := i.console.Executable()
	if err != nil {
		return fmt.Errorf("InstallService : unable to get current executable path: %w", err)
	}

	i.log.Debugf("current executable: %s", currentExe)

	// Check if any of the executables in the targets match the current executable
	for _, target := range targets {
		if !i.targetIsMatch(target) {
			continue
		}

		for _, exec := range target.Executables {
			execPath := i.path.Join(meta.ToolVersionPath, exec)

			i.log.Debugf("comparing current executable %s with target executable %s", currentExe, execPath)

			// Check if this is the same file as the currently running executable
			isSame, err := i.oldFiles.SameFile(currentExe, execPath)
			if err != nil {
				i.log.Debugf("unable to compare files: %v", err)
				continue
			}

			if isSame {
				i.log.Infof("detected that %s is the currently running executable, renaming before reinstall", execPath)

				// Rename the executable with a .old suffix
				oldPath, err := i.oldFiles.Rotate(execPath)
				if err != nil {
					return fmt.Errorf("InstallService : unable to rename running executable: %w", err)
				}
				i.log.Debugf("renamed %s to %s", execPath, oldPath)
			}
		}
	}
	return nil
}
