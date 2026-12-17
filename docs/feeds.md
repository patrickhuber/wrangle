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
version directory's `tool.yml` and records the latest stable version in
`state.yml`. When state is missing, generation starts with the latest matching
stable version. Subsequent runs generate missing eligible releases newer than
the current stable version, including prereleases by default. Existing
manifests are not overwritten. Generation does not backfill older versions.
Tools without `resource.yml` are skipped during generation.

To exclude prereleases from generation for a tool, set
`resource.include_prereleases: false` in its `resource.yml`. Omitting the setting
preserves the default of including them. This setting does not remove existing
manifests. When a matching stable release is available, the state version is
stable regardless of the setting: both a SemVer prerelease suffix and the
GitHub prerelease flag identify a prerelease.
Build metadata such as `1.2.3+build.1` does not. When a matching stable release
is unavailable, generation warns and leaves state and manifests unchanged.
An existing prerelease state is replaced with the latest matching stable
release when one is available.

Generate manifests from a checkout with `wrangle feed generate --directory
<checkout>`. Use `--tool` to limit generation to one tool; see the
[command reference](commands/feed.md#generate) for details.

## GitHub release resources

For example, `feed/jq/resource.yml` can select releases from GitHub:

```yaml
resource:
  name: github-release
  type: github-release
  include_prereleases: false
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
naming conventions.
