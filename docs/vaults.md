# Vaults and interpolation

Vaults provide values for references such as `((MY_API_TOKEN))`. Use secret
commands to write and read values from a configured vault:

```bash
wrangle secret set --vault <name> --key <key> --value <value>
wrangle secret get --vault <name> --key <key>
```

## Environment variables

The read-only `env` vault exposes process environment variables by name; its
configured `name` does not become a prefix in references. By default it
exposes all variables. Restrict them with `include` and `exclude` glob lists:
an explicitly empty `include` exposes none, and `exclude` takes precedence.
Patterns support `*`, `?`, and character classes.

```yaml
apiVersion: wrangle/v1
kind: Config
spec:
  vaults:
    - name: env
      type: env
      properties:
        include:
          - MY_API_TOKEN
          - GITHUB_TOKEN
        exclude:
          - GITHUB_TOKEN_DEBUG_*
  env:
    API_TOKEN: ((MY_API_TOKEN))
```

`spec.env` defines shell variables to export; it is separate from the `env`
vault. For example, the configuration above maps the process variable
`MY_API_TOKEN` to the exported `API_TOKEN`. Values can also be interpolated by
commands that use vaults, such as a feed generation resource's
`access_token: ((GITHUB_TOKEN))`.

## Azure Key Vault

Use the `azure.keyvault` type with the required Key Vault URI:

```yaml
spec:
  vaults:
    - name: azure
      type: azure.keyvault
      properties:
        uri: https://example.vault.azure.net
```

## Keyring

Use the `keyring` type and a required `service` name:

```yaml
spec:
  vaults:
    - name: local
      type: keyring
      properties:
        service: wrangle
```

Optional properties include `allowed_backends`, `file.directory`,
`file.password`, `pass.directory`, `pass.command`, and
`pass.prefix`. Supported backend names include `file`, `secret-service`,
`keychain`, `keyctl`, `kwallet`, `wincred`, and `pass`. Avoid putting
passwords directly in configuration files. The current keyring factory expects
`allowed_backends` as a string slice; YAML and JSON configuration arrays are
not accepted by that factory.

## HashiCorp Vault

Use the `vault` type with a required `address` and optional KV v2 mount `path`
(default `secret`). Provide a token, AppRole credentials, or environment-based
authentication. AppRole (`role_id` and `secret_id`) takes precedence over
`token`; if neither is supplied, the Vault client can use `VAULT_TOKEN`.
The configuration still requires `address`, even when `VAULT_ADDR` is set.

```yaml
spec:
  vaults:
    - name: secrets
      type: vault
      properties:
        address: http://127.0.0.1:8200
        path: secret
```
