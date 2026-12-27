# Changelog

## 0.1.5

### Features

- The `dcb` command and packages are now called `dcbuild`. Follow the [installation guide](https://wyrd.foo/docs/dcbuild/install#upgrade-from-dcb) to upgrade your package and agent skill. Your existing containers and Compose projects still work.

## 0.1.4

### Features

- `dcb features test` runs the tests, scenarios and duplicate tests of a Feature collection in containers. `--preserve-other-test-containers` limits its cleanup to the containers of the run. Go programs can call `features.Test`.
- The documentation is reorganized into tutorials, how-to guides, explanation and reference, for users and for Go developers. The `usage` page is replaced by [Command line](command-line.md) and the how-to guides, and the `library` page by [Go libraries](go-library.md) and [Embed hosts, registry credentials, and tooling](embed-hosts-and-registry-auth.md).
- `dcb features publish` packages local Features and publishes them, with their semantic version tags and collection metadata, to an OCI registry. Go programs can call `features.Publish`.

### Fixes

- CLI help shows the optional true or false value for boolean flags, and invalid boolean values report which values to use.
- Dockerfile parsing rejects unknown flags on `ARG` and `STOPSIGNAL` that older versions ignored. Remove the offending flags before building with dcb.
- Update Compose loading to resolve nested include paths, apply deploy restart policies with their retry counts, and report invalid memory sizes, bind sources, file modes and YAML syntax.

## 0.1.3

### Fixes

- Explain the dev container build and startup timeline, including Features, mounts, user accounts, and lifecycle commands.

## 0.1.2

### Fixes

- Give Go library documentation its own Developers navigation section.

## 0.1.1

### Fixes

- Add the dcb logo (light and dark), favicon and social image to the published docs.
- Honor Docker container names supplied through runArgs, including reuse and explicit recreation.
- Honor read-only options in Docker mount object targets and reject non-spec mount object properties.
- Publish the public docs from docs/user in the wyrd.foo v2 format, with install methods per platform, highlights and a terminal capture.
