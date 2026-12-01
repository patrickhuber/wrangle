# Variable command reference

Manage variable definitions in configuration. These commands do not generate
secret values. See [scopes](#scopes) and [global flags](#global-flags) below,
and the [configuration command reference](../commands.md) for option values.
Run `wrangle variable <command> --help` for command-line help.

## add

Add a variable definition to the selected configuration file.

```bash
wrangle variable add --name password --type password --option length=32 --scope local
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | No | Variable name; required unless supplied positionally. |
| `--type` | Yes | Variable type. |
| `--option` | No | Option as `key=value`; repeatable. |
| `--scope` | No | Configuration scope; defaults to `nearest`. |

## list

List variable definitions in merged configuration.

```bash
wrangle variable list --output json
```

| Flag | Required | Description |
| --- | --- | --- |
| `--output` | No | Output format: `table` (default), `json`, or `yaml`. |

## remove

Remove a variable definition from the selected configuration file.

```bash
wrangle variable remove --name password --scope local
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | No | Variable name; required unless supplied positionally. |
| `--scope` | No | Configuration scope; defaults to `nearest`. |

## show

Show a variable definition from merged configuration.

```bash
wrangle variable show --name password --output yaml
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | No | Variable name; required unless supplied positionally. |
| `--output` | No | Output format: `table` (default), `json`, or `yaml`. |

## update

Update a variable definition in the selected configuration file. Options are
merged by key.

```bash
wrangle variable update --name password --option length=64 --scope local
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | No | Variable name; required unless supplied positionally. |
| `--type` | No | New variable type. |
| `--option` | No | Option as `key=value`; repeatable. |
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

Specify global flags before `variable`, for example `wrangle --root <path> variable list`.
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
