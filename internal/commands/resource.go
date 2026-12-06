package commands

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/patrickhuber/go-cross/console"
	"github.com/patrickhuber/go-di"
	configv1 "github.com/patrickhuber/wrangle/internal/api/config/v1"
	"github.com/patrickhuber/wrangle/internal/app"
	"github.com/patrickhuber/wrangle/internal/config"
	"github.com/patrickhuber/wrangle/internal/structio"
	"github.com/urfave/cli/v2"
)

func resourceName(ctx *cli.Context) (string, error) {
	if ctx.Args().Len() > 1 {
		return "", fmt.Errorf("expected at most one name argument")
	}
	name := ctx.String("name")
	if name != "" && ctx.Args().Len() != 0 {
		return "", fmt.Errorf("specify either --name or a positional name, not both")
	}
	if name == "" {
		name = ctx.Args().First()
	}
	if strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("name is required")
	}
	return name, nil
}

func optionOnlyName(ctx *cli.Context) (string, error) {
	if ctx.Args().Len() != 0 {
		return "", fmt.Errorf("tool %s does not accept positional arguments; use --name", ctx.Command.Name)
	}
	name := ctx.String("name")
	if strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("tool name is required")
	}
	return name, nil
}

func resourceCommands(kind string) []*cli.Command {
	var commands []*cli.Command
	for _, operation := range []string{"add", "remove", "show", "list", "update"} {
		if kind == "tool" && operation == "add" || kind == "variable" && operation == "list" {
			continue
		}
		flags := []cli.Flag{}
		if operation != "list" {
			flags = append(flags, &cli.StringFlag{Name: "name", Usage: "resource name (or positional argument)"})
		}
		if operation == "add" || operation == "update" || operation == "remove" {
			flags = append(flags, &cli.StringFlag{Name: "scope", Usage: "configuration scope: nearest, local, user, or system"})
		}
		if operation == "show" || operation == "list" {
			flags = append(flags, &cli.StringFlag{Name: "output", Usage: "output format: table, json, or yaml"})
		}
		if operation == "add" || operation == "update" {
			switch kind {
			case "tool":
				flags = append(flags, &cli.StringFlag{Name: "version", Aliases: []string{"v"}})
			case "feed":
				flags = append(flags, &cli.StringFlag{Name: "type"}, &cli.StringFlag{Name: "uri"}, &cli.StringFlag{Name: "branch", Usage: "Git branch (empty uses the remote default)"})
			case "vault":
				flags = append(flags, &cli.StringFlag{Name: "type"}, &cli.StringSliceFlag{Name: "property"}, &cli.StringSliceFlag{Name: "dependency"})
			case "variable":
				flags = append(flags, &cli.StringFlag{Name: "type"}, &cli.StringSliceFlag{Name: "option"})
			}
		}
		op := operation
		commands = append(commands, &cli.Command{
			Name: op, Usage: op + " configured " + kind + "s", Flags: flags,
			Action: func(ctx *cli.Context) error { return runResource(ctx, kind, op) },
		})
	}
	return commands
}

func runResource(ctx *cli.Context, kind, operation string) error {
	var name string
	if operation != "list" {
		var err error
		name, err = resourceName(ctx)
		if err != nil {
			return err
		}
	} else if ctx.Args().Len() != 0 {
		return fmt.Errorf("list does not accept a name")
	}
	resolver, err := app.GetResolver(ctx)
	if err != nil {
		return err
	}
	if operation == "show" || operation == "list" {
		service, err := di.Resolve[config.Service](resolver)
		if err != nil {
			return err
		}
		con, err := di.Resolve[console.Console](resolver)
		if err != nil {
			return err
		}
		cfg, err := service.Get()
		if err != nil {
			return err
		}
		value, err := configuredResource(cfg, kind, name)
		if err != nil {
			return err
		}
		return structio.NewWriter(con.Out(), ctx.String("output")).Write(value)
	}
	repository, err := di.Resolve[*config.Repository](resolver)
	if err != nil {
		return err
	}
	return repository.Edit(config.Scope(ctx.String("scope")), operation == "add", func(cfg *configv1.Config) error {
		return changeResource(cfg, kind, operation, name, ctx)
	})
}

func configuredResource(cfg configv1.Config, kind, name string) (any, error) {
	switch kind {
	case "tool":
		return findResource(cfg.Spec.Tools, name, func(v configv1.Tool) string { return v.Name })
	case "feed":
		return findResource(cfg.Spec.Feeds, name, func(v configv1.Feed) string { return v.Name })
	case "vault":
		return findResource(cfg.Spec.Vaults, name, func(v configv1.Vault) string { return v.Name })
	case "variable":
		return findResource(cfg.Spec.Variables, name, func(v configv1.Variable) string { return v.Name })
	default:
		return nil, fmt.Errorf("unknown resource type %q", kind)
	}
}

func findResource[T any](items []T, name string, getName func(T) string) (any, error) {
	if name == "" {
		return items, nil
	}
	for _, item := range items {
		if getName(item) == name {
			return item, nil
		}
	}
	return nil, fmt.Errorf("resource %q not found in configuration", name)
}

func changeNamed[T any](items *[]T, name, operation string, getName func(T) string, update func(*T) error) error {
	index := -1
	for i, item := range *items {
		if getName(item) == name {
			index = i
			break
		}
	}
	if operation == "add" {
		if index >= 0 {
			return fmt.Errorf("resource %q already exists in target configuration", name)
		}
		var value T
		if err := update(&value); err != nil {
			return err
		}
		*items = append(*items, value)
		return nil
	}
	if index < 0 {
		return fmt.Errorf("resource %q not found in target configuration", name)
	}
	if operation == "remove" {
		*items = append((*items)[:index], (*items)[index+1:]...)
		return nil
	}
	return update(&(*items)[index])
}

func changeResource(cfg *configv1.Config, kind, operation, name string, ctx *cli.Context) error {
	switch kind {
	case "tool":
		return changeNamed(&cfg.Spec.Tools, name, operation, func(v configv1.Tool) string { return v.Name }, func(v *configv1.Tool) error {
			v.Name = name
			if ctx.IsSet("version") {
				v.Version = ctx.String("version")
			} else if operation == "add" {
				v.Version = configv1.TagLatest
			}
			if v.Version == "" {
				return fmt.Errorf("version is required")
			}
			return nil
		})
	case "feed":
		return changeNamed(&cfg.Spec.Feeds, name, operation, func(v configv1.Feed) string { return v.Name }, func(v *configv1.Feed) error {
			v.Name = name
			if ctx.IsSet("type") {
				v.Type = ctx.String("type")
			} else if operation == "add" {
				v.Type = "git"
			}
			if ctx.IsSet("uri") {
				v.URI = ctx.String("uri")
			}
			if ctx.IsSet("branch") {
				v.Branch = ctx.String("branch")
			}
			if v.Type == "" || v.URI == "" {
				return fmt.Errorf("feed type and uri are required")
			}
			return nil
		})
	case "vault":
		return changeNamed(&cfg.Spec.Vaults, name, operation, func(v configv1.Vault) string { return v.Name }, func(v *configv1.Vault) error {
			v.Name = name
			if ctx.IsSet("type") {
				v.Type = ctx.String("type")
			}
			if v.Type == "" {
				return fmt.Errorf("vault type is required")
			}
			if ctx.IsSet("dependency") {
				v.Dependencies = ctx.StringSlice("dependency")
			}
			return applyValues(&v.Properties, ctx.StringSlice("property"))
		})
	case "variable":
		return changeNamed(&cfg.Spec.Variables, name, operation, func(v configv1.Variable) string { return v.Name }, func(v *configv1.Variable) error {
			v.Name = name
			if ctx.IsSet("type") {
				v.Type = ctx.String("type")
			}
			if v.Type == "" {
				return fmt.Errorf("variable type is required")
			}
			return applyValues(&v.Options, ctx.StringSlice("option"))
		})
	default:
		return fmt.Errorf("unknown resource type %q", kind)
	}
}

func applyValues(target *map[string]any, values []string) error {
	for _, pair := range values {
		key, text, ok := strings.Cut(pair, "=")
		if !ok || strings.TrimSpace(key) == "" {
			return fmt.Errorf("expected key=value, got %q", pair)
		}
		var value any
		if !json.Valid([]byte(text)) {
			if strings.HasPrefix(strings.TrimSpace(text), "[") || strings.HasPrefix(strings.TrimSpace(text), "{") || strings.HasPrefix(strings.TrimSpace(text), "\"") {
				return fmt.Errorf("invalid JSON value for %q", key)
			}
			value = text
		} else {
			decoder := json.NewDecoder(strings.NewReader(text))
			decoder.UseNumber()
			if err := decoder.Decode(&value); err != nil {
				return fmt.Errorf("decode value for %q: %w", key, err)
			}
			var err error
			value, err = normalizeJSONNumbers(value)
			if err != nil {
				return fmt.Errorf("decode value for %q: %w", key, err)
			}
		}

		if *target == nil {
			*target = map[string]any{}
		}
		(*target)[key] = value
	}
	return nil
}

func normalizeJSONNumbers(value any) (any, error) {
	switch v := value.(type) {
	case json.Number:
		if !strings.ContainsAny(string(v), ".eE") {
			return v.Int64()
		}
		return v.Float64()
	case []any:
		for i, item := range v {
			var err error
			v[i], err = normalizeJSONNumbers(item)
			if err != nil {
				return nil, err
			}
		}
	case map[string]any:
		for key, item := range v {
			var err error
			v[key], err = normalizeJSONNumbers(item)
			if err != nil {
				return nil, err
			}
		}
	}
	return value, nil
}
