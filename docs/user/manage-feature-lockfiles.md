---
title: Pin, inspect, and upgrade Feature versions
product: dcb
order: 7
---

Use these steps to pin OCI Feature versions with a lockfile, check for outdated Features, upgrade version requirements, inspect published Features, and resolve Feature dependency graphs. None of `outdated`, `upgrade`, `features info`, or `features resolve-dependencies` requires a Docker daemon.

![Terminal screenshot showing dcb features resolve-dependencies printing a Mermaid dependency graph and ordered installOrder JSON.](assets/feature-versions.png)

In the capture above, `dcb features resolve-dependencies --workspace-folder .` resolves a local Feature configuration and prints the Mermaid flowchart followed by the ordered `installOrder` JSON.

## Pin Features with a lockfile

Pass the hidden upstream compatibility flags `--experimental-lockfile` and `--experimental-frozen-lockfile` on `dcb build` or `dcb up`:

```sh
dcb build --workspace-folder . --experimental-lockfile
dcb up --workspace-folder . --experimental-frozen-lockfile
```

- When Features exist, `--experimental-lockfile` writes `devcontainer-lock.json` beside `devcontainer.json` (or `.devcontainer-lock.json` beside `.devcontainer.json`) atomically after the command succeeds, recording remote Feature versions, resolved references, integrity digests, and hard dependencies (local Features are omitted; HTTPS archives verify recorded archive digests).
- `--experimental-frozen-lockfile` fails if the lockfile is missing or the resolved Feature graph differs (whitespace changes do not count as drift) and never writes, even when combined with `--experimental-lockfile`.
- Verify that `devcontainer-lock.json` is written beside your configuration and that a subsequent run with `--experimental-frozen-lockfile` exits `0`.

## Check outdated Features and upgrade lockfiles

Report current (locked or wanted), wanted, and latest published OCI Feature versions as a text table or JSON without modifying lockfiles:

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

The hidden paired flags `--feature` (`-f`) and `--target-version` (`-v`, accepting `x`, `x.y`, or `x.y.z`) update the first matching Feature requirement while preserving JSONC comments and formatting. `--dry-run` prints pretty lockfile JSON to stdout (it still writes a requested `--feature` change and refreshes an existing lockfile during resolution); without `--dry-run`, success writes no stdout and rewrites the canonical lockfile.

## Inspect published Features and resolve dependencies

Query a published OCI Feature's manifest, tags, or dependency graph without staging files or writing lockfiles:

```sh
dcb features info manifest ghcr.io/example/collection/sample:1 --output-format json
dcb features info tags ghcr.io/example/collection/sample:1
dcb features info dependencies ghcr.io/example/collection/sample:1
dcb features info verbose ghcr.io/example/collection/sample:1
```

Inspect the resolved Feature dependency graph and installation order for a workspace configuration:

```sh
dcb features resolve-dependencies --workspace-folder .
```

`features resolve-dependencies` checks `.devcontainer.json` before `.devcontainer/devcontainer.json` and prints a Mermaid `flowchart` followed by pretty JSON with an ordered `installOrder` array (applying substitutions, lockfile pins, hard/soft dependencies, aliases, and `overrideFeatureInstallOrder`). A dependency cycle prints the graph and exits `1`; an absent or empty `features` object fails before graph output.

## Toggle upstream compatibility feature controls

Four hidden upstream compatibility flags (all default to `false`; see [Command line](command-line.md) for which commands accept each) adjust legacy mapping, metadata persistence, and Dockerfile syntax directives:

```sh
dcb read-configuration --workspace-folder . --include-features-configuration --skip-feature-auto-mapping
dcb build --workspace-folder . --skip-persisting-customizations-from-features --omit-syntax-directive
dcb up --workspace-folder . --omit-config-remote-env-from-metadata
```

- `--skip-feature-auto-mapping`: disables automatic mapping of bare legacy identifiers (`node`, `golang`, `common`) to v1 OCI references (deprecated `gradle`, `maven`, and `jupyterlab` folding still applies).
- `--skip-persisting-customizations-from-features`: omits referenced Feature customizations from new image metadata while keeping inherited and configuration customizations.
- `--omit-config-remote-env-from-metadata`: omits the current configuration's `remoteEnv` from new metadata labels while keeping it active at runtime.
- `--omit-syntax-directive`: omits generated Dockerfile syntax directives and ignores authored syntax directives, using Docker's bundled Dockerfile frontend.
