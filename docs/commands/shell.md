# Shell command reference

Generate shell integration scripts. See [global flags](#global-flags) below.
Run `wrangle shell <command> --help` for command-line help.

## hook

Generate a hook script for a supported shell.

```bash
wrangle shell hook bash
```

| Argument | Required | Description |
| --- | --- | --- |
| `shell` | Yes | Shell to generate for: `bash` or `powershell`. |

This command has no command-specific flags. The generated hook currently
invokes `wrangle export`, which is not a registered command. Until that is
fixed, use [`wrangle config export`](config.md#export) directly to apply
environment changes.

## Global flags

Specify global flags before `shell`, for example `wrangle --root <path> shell hook bash`.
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
