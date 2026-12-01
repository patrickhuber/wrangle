# Wrangle

Wrangle manages development tools, configuration, and access to secrets across
system, user, and project scopes.

## Installation

### Install

Install the latest published version with Go:

```bash
go install github.com/patrickhuber/wrangle/cmd/wrangle@latest
```

Alternatively, clone the repository and install from its root:

```bash
git clone https://github.com/patrickhuber/wrangle.git
cd wrangle
go install ./cmd/wrangle
```

You can also download a binary from the
[releases page](https://github.com/patrickhuber/wrangle/releases). For a
downloaded archive, extract it and place the executable on your `PATH`.

### Bootstrap

After installing with Go or a downloaded binary, bootstrap the machine:

```bash
wrangle bootstrap
```

Bootstrap creates missing system and user configuration files and restores
tools from the merged configuration, including project-local tools. It does
not overwrite existing configuration files. Machine-wide paths may require
appropriate permissions.

### Install and Bootstrap in one step

These commands download and run the install scripts directly. Review the
scripts first if you need to verify what they do. The scripts run bootstrap
automatically.

**Linux and macOS** (requires `curl`, `jq`, `wget`, and `sudo`):

```bash
curl https://raw.githubusercontent.com/patrickhuber/wrangle/main/scripts/install.sh | bash
```

**Windows PowerShell:**

```powershell
iwr -useb 'https://raw.githubusercontent.com/patrickhuber/wrangle/main/scripts/install.ps1' | iex
```

## Using Tools

Create a configuration file in the current directory:

```bash
wrangle initialize # alias: wrangle init
```

Add a tool to configuration and restore it:

```bash
wrangle tool add --name jq --scope local --version 1.7
wrangle tool restore
```

Alternatively, install a tool directly:

```bash
wrangle tool install --name jq
wrangle tool install --name jq --scope local --version 1.7
```

`tool install` does not edit configuration unless `--scope` is supplied.
When supplied, it records the tool after a successful installation. The
default version is `latest`; specify another version with `--version`.
`tool add` and `tool install` require `--name`; neither accepts a positional
tool name.
`tool list` shows configured tools, while `tool search` lists tools available
from feeds.

## Configuration

Wrangle combines system, user, and local configuration for tools, feeds,
vaults, variables, and shell environment settings. See the
[configuration guide](docs/configuration.md) for details.

## Feeds

The default feed is
[patrickhuber/wrangle-packages](https://github.com/patrickhuber/wrangle-packages).
A feed is a Git repository with a top-level `feed` directory, a directory for
each tool, and a directory under that for each version, for example
`feed/wrangle/0.9.0`.

Generate or update manifests in a local checkout:

```bash
wrangle feed generate --directory <checkout>
wrangle feed generate --directory <checkout> --tool <name>
```

Omit `--directory` to use the current directory. `--tool` limits generation to
one tool.

## Vaults and interpolation

Wrangle resolves secret references such as `((MY_API_TOKEN))` using configured
vaults. See the [vaults guide](docs/vaults.md) for providers, interpolation,
and secret commands.

## Variables

Variables are named configuration definitions with a `type` and `options`.
Wrangle can add, update, list, show, and remove these definitions; the current
CLI does not generate secret values from them.

The configuration model documents BOSH-style `certificate`, `password`,
`rsa`, and `ssh` definitions. Example options include `common_name`,
`alternative_names`, `is_ca`, and `key_length` for certificates; `length` for
passwords; `key_length` for RSA; and `comment` for SSH.

```bash
wrangle variable add --name db-password --type password --option length=32
wrangle variable show --name db-password --output yaml
wrangle variable list
```

## Shell integration

Wrangle can generate shell hooks, but they currently invoke `wrangle export`,
which is not a registered command. Until that is fixed, use `config export`
directly as shown below. See the [shell command reference](docs/commands/shell.md)
for details.

Apply the configured environment to the current Bash shell:

```bash
eval "$(wrangle config export bash)"
```

Or apply it to the current PowerShell session:

```powershell
iex $(wrangle config export powershell | Out-String)
```

## Logging

Set `WRANGLE_LOG_LEVEL` to `debug`, `info`, `warn`, or `error`. The default is
`error`.
