# Vault command reference

Manage configured vaults. See [scopes](#scopes) and
[global flags](#global-flags) below, the [configuration command reference](../commands.md)
for property values, and [Vaults and interpolation](../vaults.md)
for provider configuration. Run `wrangle vault <command> --help` for command-line help.

## add

Add a vault to the selected configuration file.

```bash
wrangle vault add --name env --type env --property 'include=["MY_API_TOKEN"]' --scope local
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | No | Vault name; required unless supplied positionally. |
| `--type` | Yes | Vault type. |
| `--property` | No | Property as `key=value`; repeatable. |
| `--dependency` | No | Vault dependency; repeatable. |
| `--scope` | No | Configuration scope; defaults to `nearest`. |

## list

List vaults in merged configuration.

```bash
wrangle vault list --output json
```

| Flag | Required | Description |
| --- | --- | --- |
| `--output` | No | Output format: `table` (default), `json`, or `yaml`. |

## remove

Remove a vault from the selected configuration file.

```bash
wrangle vault remove --name env --scope local
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | No | Vault name; required unless supplied positionally. |
| `--scope` | No | Configuration scope; defaults to `nearest`. |

## show

Show a vault from merged configuration.

```bash
wrangle vault show --name env --output yaml
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | No | Vault name; required unless supplied positionally. |
| `--output` | No | Output format: `table` (default), `json`, or `yaml`. |

## update

Update a vault in the selected configuration file. Properties are merged by
key; supplied dependencies replace the existing list.

```bash
wrangle vault update --name env --property 'exclude=["DEBUG_TOKEN"]' --scope local
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | No | Vault name; required unless supplied positionally. |
| `--type` | No | New vault type. |
| `--property` | No | Property as `key=value`; repeatable. |
| `--dependency` | No | Replacement vault dependency; repeatable. |
| `--scope` | No | Configuration scope; defaults to `nearest`. |

## Scopes

Configuration changes target one file:

| Scope | Target |
| --- | --- |
| `nearest` (default) | Nearest local file, or an existing user file, then system file |
| `local` | Nearest local file, or `.wrangle.toml` in the current directory if none exists |
| `user` | User configuration file |
| `system` | System configuration file |

Add can create a missing target; update and remove require it to exist.
`nearest` requires an existing file. If multiple local files are in the
nearest directory, Wrangle reports an error instead of choosing one. Local
`.env` files cannot be edited.

## Global flags

Specify global flags before `vault`, for example `wrangle --root <path> vault list`.
Explicit path flags take precedence over their environment variables and
defaults. `--root` determines the default bin, tools, and system-config paths
unless individually overridden.

| Flag | Environment variable | Description |
| --- | --- | --- |
| `--root`, `-r` | `WRANGLE_ROOT` | Root directory. |
| `--bin`, `-b` | `WRANGLE_BIN` | Executable directory. |
| `--tools`, `-t` | `WRANGLE_TOOLS` | Installed tools directory. |
| `--system`, `-g` | `WRANGLE_SYSTEM_CONFIG` | System configuration file. |
| `--user`, `-u` | `WRANGLE_USER_CONFIG` | User configuration file. |
| `--output`, `-o` | | Root-level output option: `table`, `json`, or `yaml` (default `table`). Use the subcommand's `--output` when available. |
| `--help`, `-h` | | Show help. |
