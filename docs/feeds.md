# Feeds

A feed is a Git repository containing tool manifests. Wrangle's default feed is
[patrickhuber/wrangle-feed](https://github.com/patrickhuber/wrangle-feed).
Use the [feed commands](commands/feed.md) to manage configured feeds or
generate manifests in a local checkout.

Git feeds use the remote's default branch unless a branch is specified, for
example `wrangle feed add --name preview --uri https://example.com/feed.git
--branch preview --scope local`. Update the branch with `wrangle feed update
--name preview --branch other --scope local`, or use `--branch ""` to return
to the default branch.

## Structure

The checkout has a top-level `feed` directory and a directory for each tool:

```text
feed/
  jq/
    resource.yml
    platforms.yml
    template.yml
    state.yml
    1.6/
      tool.yml
```

`resource.yml` describes where to find releases; `platforms.yml` provides
platform data for `template.yml`. Generation renders the template into a
version directory's `tool.yml` and records the latest version in `state.yml`.
When state is missing, generation starts with the latest matching version.
Tools without `resource.yml` are skipped during generation.

Generate manifests from a checkout with `wrangle feed generate --directory
<checkout>`. Use `--tool` to limit generation to one tool; see the
[command reference](commands/feed.md#generate) for details.

## GitHub release resources

For example, `feed/jq/resource.yml` can select releases from GitHub:

```yaml
resource:
  name: github-release
  type: github-release
  source:
    owner: jqlang
    repository: jq
    version_regex: '[0-9]+\.[0-9]+(\.[0-9]+)?'
```

| Source field | Required | Description |
| --- | --- | --- |
| `owner` | Yes | GitHub repository owner. |
| `repository` | Yes | GitHub repository name. |
| `version_regex` | No | Regular expression used to extract a version from a tag that is not itself a semantic version. `version-regex` is also accepted. |
| `tag_filter` | No | Regular expression that filters release tags. |
| `access_token` | No | GitHub access token; can use a [vault reference](vaults.md). |

If `tag_filter` is omitted, `version_regex` is also used as the tag filter. If
both are omitted, all tags are considered. For a tag that is not itself a
semantic version, `version_regex` can extract a version: the expression above
extracts `1.6` from `jq-1.6`. The match must extend to the end of the tag, so
include any desired prerelease suffix in the expression. The extracted text is
preserved for the generated manifest and state.

## Platforms and templates

For the resource above, `feed/jq/platforms.yml` could contain:

```yaml
platforms:
  - platform: linux
    architectures: [amd64]
```

`feed/jq/template.yml` is a Go template. Generation supplies `.version` and
`.platforms`; each platform has `platform` and `architectures` fields. For
example:

```yaml
tool:
  name: jq
  version: "{{ .version }}"
  targets:
    - platform: linux
      architecture: amd64
      executables: [jq]
      steps:
        - action: download
          with:
            url: https://github.com/jqlang/jq/releases/download/jq-{{ .version }}/jq-linux64
            out: jq
```

The template's release URL must match the upstream project's tag and asset
naming conventions. Templates may also use `.hashes` for caller-provided
hashes. GitHub release generation automatically adds a matching release
asset's API digest to a download step when one is available. Download actions
verify the file's SHA-256 against the manifest's `hash` value before
continuing; values may be written as a hex digest or as `sha256:<digest>`.
