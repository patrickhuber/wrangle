# Initialize command reference

Create a local configuration file. See [global flags](#global-flags) below.

## initialize

Create an empty `.wrangle.toml` in the current directory. The command fails if
that file already exists unless `--force` is supplied. `init` is an alias.

```bash
wrangle initialize
```

| Flag | Required | Description |
| --- | --- | --- |
| `--force`, `-f` | No | Overwrite the existing `.wrangle.toml`. |

## Global flags

Specify global flags before `initialize`, for example `wrangle --root <path> initialize`.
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
