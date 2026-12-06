# Feed command reference

Manage configured feeds and generate manifests in a local checkout. See
[scopes](#scopes) and [global flags](#global-flags) below. Run
`wrangle feed <command> --help` for command-line help.

## add

Add a feed to the selected configuration file.

```bash
wrangle feed add --name example --uri https://example.com/feed.git --scope local
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | No | Feed name; required unless supplied positionally. |
| `--uri` | Yes | Feed URI. |
| `--type` | No | Feed type; defaults to `git`. |
| `--branch` | No | Git branch to clone; defaults to the remote's default branch. |
| `--scope` | No | Configuration scope; defaults to `nearest`. |

## generate

Generate manifests in a local checkout. This does not edit a configured feed.

```bash
wrangle feed generate --directory <checkout> --tool <name>
```

| Flag | Required | Description |
| --- | --- | --- |
| `--directory`, `-d` | No | Checkout directory; defaults to the current directory. |
| `--tool` | No | Generate only this tool. |

See the [feed guide](../feeds.md) for feed structure and resource settings.

## list

List feeds in merged configuration.

```bash
wrangle feed list --output json
```

| Flag | Required | Description |
| --- | --- | --- |
| `--output` | No | Output format: `table` (default), `json`, or `yaml`. |

## remove

Remove a feed from the selected configuration file.

```bash
wrangle feed remove --name example --scope local
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | No | Feed name; required unless supplied positionally. |
| `--scope` | No | Configuration scope; defaults to `nearest`. |

## show

Show a feed from merged configuration.

```bash
wrangle feed show --name example --output yaml
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | No | Feed name; required unless supplied positionally. |
| `--output` | No | Output format: `table` (default), `json`, or `yaml`. |

## update

Update a feed in the selected configuration file.

```bash
wrangle feed update --name example --uri https://example.com/new-feed.git --scope local
```

| Flag | Required | Description |
| --- | --- | --- |
| `--name` | No | Feed name; required unless supplied positionally. |
| `--uri` | No | New feed URI. |
| `--type` | No | New feed type. |
| `--branch` | No | Git branch to clone; pass an empty value to use the remote's default branch. |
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

Specify global flags before `feed`, for example `wrangle --root <path> feed list`.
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
