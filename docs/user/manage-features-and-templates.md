---
title: Manage Features and Templates
product: dcb
order: 5
---

Use these commands to pin Feature versions with lockfiles, inspect outdated or published Features, resolve dependency graphs, package local Features, and generate Feature or Template documentation. None of `outdated`, `upgrade`, `features info`, `features resolve-dependencies`, `features package`, `features generate-docs`, `templates metadata`, or `templates generate-docs` requires a Docker daemon.

## Pin Features with a lockfile

Enable lockfile generation or frozen verification on `dcb build` and `dcb up` with the hidden upstream compatibility flags `--experimental-lockfile` and `--experimental-frozen-lockfile`:

```sh
dcb build --workspace-folder . --experimental-lockfile
dcb up --workspace-folder . --experimental-frozen-lockfile
```

When the configuration declares Features, `--experimental-lockfile` writes `devcontainer-lock.json` beside `devcontainer.json` (or `.devcontainer-lock.json` beside `.devcontainer.json`) atomically after the command succeeds, pinning OCI Feature digests, versions, and hard dependencies (local Features are omitted; HTTPS archives verify recorded archive digests). `--experimental-frozen-lockfile` fails if the lockfile is missing or the resolved graph drifts (ignoring whitespace) and never writes even if both flags are set.

## Check outdated Features and upgrade lockfiles

Report current (locked or wanted), wanted, and latest published OCI Feature versions as a table or JSON without modifying lockfiles:

```sh
dcb outdated --workspace-folder .
dcb outdated --config .devcontainer/devcontainer.json --output-format json
```

To regenerate the lockfile or update a Feature version requirement in place, run `dcb upgrade`:

```sh
dcb upgrade --workspace-folder .
dcb upgrade --workspace-folder . --dry-run
dcb upgrade --config .devcontainer/devcontainer.json \
  --feature registry.example/collection/sample \
  --target-version 2
```

The hidden paired flags `--feature` (`-f`) and `--target-version` (`-v`, accepting `x`, `x.y`, or `x.y.z`) update the first matching requirement while preserving JSONC comments and formatting. `--dry-run` prints the pretty-formatted lockfile JSON to stdout (it still applies a requested `--feature` update and refreshes an existing lockfile during resolution). Without `--dry-run`, success writes no stdout and rewrites the canonical lockfile.

## Inspect published Features and resolve dependencies

Query a published OCI Feature's manifest, tags, or dependency graph without staging files or writing lockfiles:

```sh
dcb features info manifest ghcr.io/example/collection/sample:1 --output-format json
dcb features info tags ghcr.io/example/collection/sample:1
dcb features info dependencies ghcr.io/example/collection/sample:1
dcb features info verbose ghcr.io/example/collection/sample:1
```

To inspect the full resolved dependency graph and installation order for a workspace's `devcontainer.json`, run:

```sh
dcb features resolve-dependencies --workspace-folder .
```

This command checks `.devcontainer.json` before `.devcontainer/devcontainer.json` and prints a Mermaid `flowchart` followed by pretty JSON containing `installOrder` (each entry with `id` and `options`, applying substitutions, lockfile pins, hard/soft dependencies, aliases, and `overrideFeatureInstallOrder`). A dependency cycle prints the graph and exits with code `1`; an absent or empty `features` object fails before printing.

## Package local Features

Package a single Feature directory (containing `devcontainer-feature.json`) or a collection directory whose visible child directories contain `devcontainer-feature.json` and `install.sh`:

```sh
dcb features package ./src --output-folder ./packaged
dcb features package ./src/sample -o ./packaged -f
```

`--output-folder` (`-o`) defaults to `./output` and fails if the directory already exists unless `--force-clean-output-folder` (`-f`) is passed. Packaging writes `devcontainer-collection.json` and `devcontainer-feature-<id>.tgz` (single Feature) or `devcontainer-feature-<folder>.tgz` (collection) as plain tar archives preserving modes and symlinks, retains unknown metadata properties, adds `currentId` when `legacyIds` is nonempty, and prints the JSON result with the `features` metadata array.

## Generate Feature and Template documentation

Generate `README.md` files from local `devcontainer-feature.json` (or `devcontainer-template.json`) metadata and optional `NOTES.md` files:

```sh
dcb features generate-docs --project-folder ./src --namespace example/collection
dcb templates generate-docs --project-folder ./templates
```

- `--project-folder` (`-p`, default `.`) names the directory containing visible Feature or Template subdirectories (hidden entries and children missing metadata or `id` are skipped; `src` is not appended automatically).
- `features generate-docs` requires `--namespace` (`-n`) and defaults `--registry` (`-r`) to `ghcr.io`. Supply both `--github-owner` and `--github-repo` to link each generated README to that repository's `main` branch metadata file.
- Existing READMEs are replaced (existing README symlinks are unlinked; dangling symlinks follow upstream behavior). `features generate-docs` writes a JSON success result on stdout; `templates generate-docs` writes no stdout on success and logs progress to stderr.

## Read published Template metadata

Fetch the `dev.containers.metadata` annotation from a published OCI Template manifest without downloading Template layers:

```sh
dcb templates metadata ghcr.io/example/templates/sample:1
```

`templates metadata` writes the annotation JSON directly to stdout without the `dcb` result envelope. Missing references or missing metadata write `{}` and exit `1`.

## Upstream compatibility feature controls

`dcb` also supports four hidden upstream compatibility flags (all default to `false`; see [Command line](command-line.md) for the exact command list):

```sh
dcb read-configuration --workspace-folder . --include-features-configuration --skip-feature-auto-mapping
dcb build --workspace-folder . --skip-persisting-customizations-from-features --omit-syntax-directive
dcb up --workspace-folder . --omit-config-remote-env-from-metadata
```

- `--skip-feature-auto-mapping` disables automatic mapping of bare legacy identifiers (`node`, `golang`, `common`) to upstream v1 Feature references (deprecated `gradle`, `maven`, and `jupyterlab` folding still applies).
- `--skip-persisting-customizations-from-features` omits Feature customizations from new image metadata while preserving inherited and configuration customizations.
- `--omit-config-remote-env-from-metadata` omits the current configuration's `remoteEnv` from new metadata labels while keeping it active at runtime.
- `--omit-syntax-directive` omits generated Dockerfile syntax directives and ignores authored syntax directives, using Docker's bundled Dockerfile frontend.
