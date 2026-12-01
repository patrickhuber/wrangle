# Configuration

Wrangle combines system, user, and local configuration.

## Local configuration files

Wrangle looks for local files in the current directory and each parent
directory, stopping before the filesystem root. The filename must end in
`.wrangle` followed by one of these extensions:

| Extension | Examples |
| --- | --- |
| `.toml` | `.wrangle.toml`, `project.wrangle.toml` |
| `.yaml` or `.yml` | `.wrangle.yaml`, `project.wrangle.yml` |
| `.json` | `.wrangle.json`, `project.wrangle.json` |
| `.env` | `.wrangle.env`, `project.wrangle.env` |

For example:

```text
work/
  .wrangle.toml
  project/
    .wrangle.yaml
    api/                 # current directory
```

In `api`, Wrangle discovers `project/.wrangle.yaml` and
`work/.wrangle.toml`, in that order. It loads all matching local files, not
just the nearest one. If a directory contains multiple matches, they are
loaded in filename order.

`.wrangle.local.toml` is not a recognized local filename. Wrangle does not
provide a special personal-override file or precedence rule. If you use a
matching file for personal settings, keep it out of version control and
consider the merge and editing rules below.

Run `wrangle config sources` to list discovered paths in loading order and
their existence without displaying file contents.

## Loading and merging

Wrangle loads the system file first, then the user file, then local files from
the current directory upward. Normal configuration loading requires the
system and user files; run `wrangle bootstrap` to create them when missing.

For `spec.env`, the first loaded value for a key wins. Feeds, vaults, tools,
and variables are concatenated in reverse loading order without deduplicating
names. For example, with the directory layout above:

| File | `spec.env.EDITOR` | Tool |
| --- | --- | --- |
| System | `vim` | `git` |
| User | `code` | `node` |
| `project/.wrangle.yaml` | `emacs` | `jq` |
| `work/.wrangle.toml` | `nano` | `go` |

From `api`, the merged `EDITOR` is `vim`, and the tool list is `go`, `jq`,
`node`, `git`. If multiple files define the same tool name, both entries
remain in the list. Runtime path variables are handled separately as
described under [Runtime paths](#runtime-paths).

## File contents

This YAML example contains the main configuration sections:

```yaml
apiVersion: wrangle/v1
kind: Config
spec:
  feeds:
    - name: default
      type: git
      uri: https://github.com/patrickhuber/wrangle-packages
  vaults:
    - name: env
      type: env
      properties:
        include:
          - MY_API_TOKEN
  env:
    API_TOKEN: ((MY_API_TOKEN))
  tools:
    - name: jq
      version: "1.7"
  variables:
    - name: db-password
      type: password
      options:
        length: 32
```

## Managing configuration

Tools, feeds, vaults, and variables have `add`, `update`, `remove`, `show`,
and `list` commands. `show` and `list` read merged configuration; mutations
change only the selected configuration file. For example, from `api` in the
directory tree above:

```bash
wrangle feed add --name example --uri https://example.com/feed.git --scope local
wrangle feed list --output json
```

The add edits `project/.wrangle.yaml`; the list reads the merged configuration.
For configuration mutations, the scope selects the target:

| Scope | Target |
| --- | --- |
| `nearest` (default) | Nearest local file; otherwise the existing user file, then system file |
| `local` | Nearest local file; if none exists, `.wrangle.toml` in the current directory |
| `user` | User configuration file |
| `system` | System configuration file |

Add operations can create a missing target file; update and remove require it
to exist. `nearest` requires an existing configuration file. If the nearest
directory has multiple matching local files, editing fails rather than choosing
one. Local `.env` files can be read but not edited by these commands.
`tool install` edits configuration only when `--scope` is supplied.

See the [command reference](commands.md) for flags and examples, or run
`wrangle feed add --help` for command-line help.

## Runtime paths

Runtime paths are resolved separately from `spec.env`: explicit global flags
take precedence over their `WRANGLE_*` environment variables, which take
precedence over defaults. The effective paths are included in the exported
shell environment. `--root` also determines the default bin, tools, and
system-config paths unless individually overridden.

| Global flag | Environment variable | Purpose |
| --- | --- | --- |
| `--root` | `WRANGLE_ROOT` | Root directory |
| `--bin` | `WRANGLE_BIN` | Executable directory |
| `--tools` | `WRANGLE_TOOLS` | Installed tools directory |
| `--system` | `WRANGLE_SYSTEM_CONFIG` | System configuration file |
| `--user` | `WRANGLE_USER_CONFIG` | User configuration file |
