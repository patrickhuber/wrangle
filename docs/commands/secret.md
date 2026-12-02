# Secret command reference

Read and write values in configured vaults. See [global flags](#global-flags)
below and [Vaults and interpolation](../vaults.md)
for provider configuration. Run `wrangle secret <command> --help` for
command-line help.

## get

Print a value from a configured vault. Output can contain a secret; handle it
accordingly.

```bash
wrangle secret get --vault local --key api-token
```

| Flag | Required | Description |
| --- | --- | --- |
| `--vault`, `-s` | Yes | Configured vault name. |
| `--key`, `-k` | Yes | Secret key. |

## set

Write a value to a configured vault that supports writes.

```bash
wrangle secret set --vault local --key api-token --value "$SECRET_VALUE"
```

Command-line values may be visible to other processes or recorded in shell
history; use appropriate precautions when supplying secrets.

| Flag | Required | Description |
| --- | --- | --- |
| `--vault`, `-s` | Yes | Configured vault name. |
| `--key`, `-k` | Yes | Secret key. |
| `--value`, `-v` | Yes | Nonempty secret value. |

## Global flags

Specify global flags before `secret`, for example `wrangle --root <path> secret get --vault local --key api-token`.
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
