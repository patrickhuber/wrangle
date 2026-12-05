# Bootstrap command reference

Set up system and user configuration and restore configured tools. See
[global flags](#global-flags) below.

## bootstrap

Create missing system and user configuration files and restore tools from the
merged configuration, including local configuration. Existing configuration
files are not overwritten. Machine-wide paths may require elevated permissions.

```bash
wrangle bootstrap
```

| Flag | Required | Description |
| --- | --- | --- |
| `--force`, `-f` | No | Force reinstall of restored tools; does not overwrite existing configuration files. |

## Global flags

Specify global flags before `bootstrap`, for example `wrangle --root <path> bootstrap`.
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
