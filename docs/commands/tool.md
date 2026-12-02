# Tool command reference

Manage configured tools and install them from feeds. See [scopes](#scopes)
and [global flags](#global-flags) below. Run `wrangle tool <command> --help`
for command-line help.

## add

Add a tool to configuration without installing it. If the tool already exists
in the target file, its version is updated.

```bash
wrangle tool add --name jq --version 1.7 --scope local
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | Yes | Tool name. Positional names are not accepted. |
| `--version`, `-v` | No | Version to configure; defaults to `latest`. |
| `--scope` | No | Configuration scope; defaults to `nearest`. |

## install

Install a tool. Configuration is changed only when `--scope` is supplied, and
only after installation succeeds. An existing configured tool is updated.

```bash
wrangle tool install --name jq --version 1.7 --scope local
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | Yes | Tool name. Positional names are not accepted. |
| `--version`, `-v` | No | Version to install; defaults to `latest`. |
| `--scope` | No | Also record the tool in this configuration scope. |
| `--force`, `-f` | No | Reinstall even if already installed. |

## list

List tools in merged configuration.

```bash
wrangle tool list --output json
```

| Flag | Required | Description |
| --- | --- | --- |
| `--output` | No | Output format: `table` (default), `json`, or `yaml`. |

## remove

Remove a tool from the selected configuration file.

```bash
wrangle tool remove --name jq --scope local
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | No | Tool name; required unless supplied positionally. |
| `--scope` | No | Configuration scope; defaults to `nearest`. |

## restore

Restore all tools in merged configuration.

```bash
wrangle tool restore
```

| Flag | Required | Description |
| --- | --- | --- |
| `--force`, `-f` | No | Reinstall even if already installed. |

## search

List tools available from configured feeds.

```bash
wrangle tool search --output json
```

| Flag | Required | Description |
| --- | --- | --- |
| `--output` | No | Output format: `table` (default), `json`, or `yaml`. |

## show

Show a tool from merged configuration.

```bash
wrangle tool show --name jq --output yaml
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | No | Tool name; required unless supplied positionally. |
| `--output` | No | Output format: `table` (default), `json`, or `yaml`. |

## update

Update a tool in the selected configuration file.

```bash
wrangle tool update --name jq --version 1.8 --scope local
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | No | Tool name; required unless supplied positionally. |
| `--version`, `-v` | No | New version. |
| `--scope` | No | Configuration scope; defaults to `nearest`. |

## Scopes

Configuration changes target one file:

| Scope | Target |
| --- | --- |
| `nearest` (default for add, update, and remove) | Nearest local file, or an existing user file, then system file |
| `local` | Nearest local file, or `.wrangle.toml` in the current directory if none exists |
| `user` | User configuration file |
| `system` | System configuration file |

`tool install` changes configuration only when `--scope` is supplied. Add and
install can create a missing target; update and remove require it to exist.
`nearest` requires an existing file. If multiple local files are in the
nearest directory, Wrangle reports an error instead of choosing one. Local
`.env` files cannot be edited.

## Global flags

Specify global flags before `tool`, for example `wrangle --root <path> tool list`.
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
