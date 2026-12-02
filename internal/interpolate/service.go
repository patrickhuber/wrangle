package interpolate

import (
	"encoding/json"
	"fmt"

	"github.com/go-viper/mapstructure/v2"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/patrickhuber/wrangle/internal/template"
	"github.com/patrickhuber/wrangle/internal/vaults"
)

type Service interface {
	Execute() (configv1.Config, error)
	Interpolate(value any) (any, error)
}

type service struct {
	configuration config.Service
	vaults        vaults.Service
}

func NewService(configuration config.Service, vaults vaults.Service) Service {
	return &service{
		configuration: configuration,
		vaults:        vaults,
	}
}

func (i *service) Execute() (configv1.Config, error) {
	cfg, err := i.configuration.Get()
	if err != nil {
		return configv1.Config{}, err
	}
	if len(cfg.Spec.Vaults) == 0 {
		return cfg, nil
	}

	// marshal spec to a map so the template evaluator (map/slice/string aware) can walk all fields
	specMap := map[string]any{}
	{
		bytes, err := json.Marshal(cfg.Spec)
		if err != nil {
			return configv1.Config{}, err
		}
		if err := json.Unmarshal(bytes, &specMap); err != nil {
			return configv1.Config{}, err
		}
	}

	value, err := i.interpolate(cfg, specMap)
	if err != nil {
		return configv1.Config{}, err
	}

	valueMap, ok := value.(map[string]any)
	if !ok {
		return configv1.Config{}, fmt.Errorf("unexpected evaluation result type %T", value)
	}

	var spec configv1.Spec
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{Result: &spec})
	if err != nil {
		return configv1.Config{}, err
	}
	if err := decoder.Decode(valueMap); err != nil {
		return configv1.Config{}, err
	}

	cfg.Spec = spec
	return cfg, nil
}

func (i *service) Interpolate(value any) (any, error) {
	cfg, err := i.configuration.Get()
	if err != nil {
		return nil, err
	}
	return i.interpolate(cfg, value)
}

func (i *service) interpolate(cfg configv1.Config, value any) (any, error) {
	layers, providers, err := i.createVariableProviders(cfg)
	if err != nil {
		return nil, err
	}
	if len(layers) == 0 {
		result, err := template.New(value).Evaluate()
		if err != nil {
			return nil, err
		}
		if len(result.Unresolved) > 0 {
			return nil, fmt.Errorf("unable to resolve the following variables %v", result.Unresolved)
		}
		return result.Value, nil
	}

	var lastResult *template.EvaluationResult

	var unresolved []string
	var accumulated []template.VariableProvider

	for _, layer := range layers {
		for _, name := range layer {
			accumulated = append(accumulated, providers[name])
		}

		var options []template.Option
		for _, vp := range accumulated {
			options = append(options, template.WithProvider(vp))
		}

		result, err := template.New(value, options...).Evaluate()
		if err != nil {
			return nil, err
		}

		lastResult = result
		unresolved = result.Unresolved

		value = result.Value

		if len(unresolved) == 0 {
			break
		}
	}

	if len(unresolved) > 0 {
		return nil, fmt.Errorf("unable to resolve the following variables %v", unresolved)
	}
	if lastResult == nil {
		return value, nil
	}
	return lastResult.Value, nil
}

func (i *service) createVariableProviders(cfg configv1.Config) ([][]string, map[string]template.VariableProvider, error) {
	layers, err := topologicalLayers(cfg.Spec.Vaults)
	if err != nil {
		return nil, nil, err
	}

	providers := map[string]template.VariableProvider{}
	for _, vault := range cfg.Spec.Vaults {
		s, err := i.vaults.Get(vault.Name)
		if err != nil {
			return nil, nil, err
		}
		providers[vault.Name] = vaultToProvider{vault: s}
	}

	return layers, providers, nil
}

type vaultToProvider struct {
	vault vaults.Vault
}

func (vp vaultToProvider) List() ([]string, error) {
	result, err := vp.vault.List()
	if err != nil {
		return nil, err
	}
	var names []string
	for _, l := range result {
		names = append(names, l.Data.Name)
	}
	return names, nil
}

func (vp vaultToProvider) Get(key string) (any, bool, error) {
	k, err := vaults.ParseKey(key)
	if err != nil {
		return nil, false, err
	}
	return vp.vault.Get(k)
}

func topologicalLayers(vaultsCfg []configv1.Vault) ([][]string, error) {
	graph := map[string][]string{}
	indegree := map[string]int{}

	for _, s := range vaultsCfg {
		graph[s.Name] = append(graph[s.Name], s.Dependencies...)
		if _, ok := indegree[s.Name]; !ok {
			indegree[s.Name] = 0
		}
		for _, dep := range s.Dependencies {
			indegree[s.Name] = indegree[s.Name] + 1
			if _, ok := indegree[dep]; !ok {
				indegree[dep] = 0
			}
		}
	}

	// detect missing dependencies
	for _, s := range vaultsCfg {
		for _, dep := range s.Dependencies {
			if _, ok := graph[dep]; !ok {
				return nil, fmt.Errorf("vault '%s' depends on unknown vault '%s'", s.Name, dep)
			}
		}
	}

	var layers [][]string
	processed := 0
	for {
		var layer []string
		for name, degree := range indegree {
			if degree == 0 {
				layer = append(layer, name)
			}
		}
		if len(layer) == 0 {
			break
		}

		layers = append(layers, layer)
		for _, name := range layer {
			// mark as processed by setting indegree to -1
			indegree[name] = -1
			for vaultName, deps := range graph {
				for _, dep := range deps {
					if dep == name {
						indegree[vaultName] = indegree[vaultName] - 1
					}
				}
			}
			processed++
		}
	}

	if processed != len(indegree) {
		return nil, fmt.Errorf("vault dependency cycle detected")
	}

	return layers, nil
}
