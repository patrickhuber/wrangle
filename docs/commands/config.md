# Config command reference

Inspect merged configuration and export environment changes. See
[global flags](#global-flags) below. Run `wrangle config <command> --help`
for command-line help.

## export

Print shell commands for applying the calculated environment changes. Evaluate
the output in the current shell to apply them.

```bash
eval "$(wrangle config export bash)"
```

| Argument | Required | Description |
| --- | --- | --- |
| `shell` | Yes | Output shell: `bash` or `powershell`. |

This command has no command-specific flags.

## interpolate

Print merged configuration with vault references resolved as YAML. The alias
is `int`. Output can contain secrets; handle it accordingly.

```bash
wrangle config interpolate
```

This command has no command-specific flags. Its output is YAML regardless of
the root-level output option.

## sources

List discovered configuration sources in loading order, including their scope,
found/missing status, and path. File contents are not printed.

```bash
wrangle config sources
```

This command has no command-specific flags.

## Global flags

Specify global flags before `config`, for example `wrangle --root <path> config sources`.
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
| `--output`, `-o` | | Root-level output option: `table`, `json`, or `yaml` (default `table`); command support varies. |
| `--help`, `-h` | | Show help. |
