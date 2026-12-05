# Command reference

Select a command for examples and flags:

- [Bootstrap](commands/bootstrap.md)
- [Initialize](commands/initialize.md)
- [Config commands](commands/config.md)
- [Tool commands](commands/tool.md)
- [Feed commands](commands/feed.md)
- [Vault commands](commands/vault.md)
- [Variable commands](commands/variable.md)
- [Secret commands](commands/secret.md)
- [Shell commands](commands/shell.md)

Run `wrangle help`, `wrangle help <command>`, or a command with `--help`,
such as `wrangle vault add --help`, for a quick reference.

## Names and output

Named operations accept a name via `--name` or as a positional argument, but
not both. `tool add` and `tool install` are exceptions: they require `--name`
and reject positional arguments. `show` and `list` read merged configuration
and accept `--output table`, `--output json`, or `--output yaml`; the default
is table.

For feed, vault, and variable add, an existing name in the target file is an
error. Update and remove require the name to exist in the target file.
`tool add` instead updates the version if the tool already exists there.
Updates replace supplied scalar fields; omitted fields remain unchanged.

## Property and option values

Vault `--property` and variable `--option` accept repeatable `key=value`
pairs. JSON values such as numbers, booleans, arrays, objects, and quoted
strings retain their types; other values are strings. These flags split on
commas, so JSON values containing commas must be configured in a file instead.
Updates merge supplied properties or options by key. Supplied vault
dependencies replace the existing list.
