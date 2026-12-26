---
title: Pin, inspect, and upgrade Feature versions
product: dcbuild
order: 10
---

Use these steps to pin OCI Feature versions in `devcontainer-lock.json`, check for outdated Feature versions, and upgrade lockfiles or version requirements. Neither `dcb outdated` nor `dcb upgrade` requires a Docker daemon. For published Feature inspection (`dcb features info`), dependency-graph resolution (`dcb features resolve-dependencies`), and hidden upstream Feature compatibility flags, see [Command line](command-line.md).

![Terminal recording showing dcb outdated checking OCI Feature versions, dcb upgrade --dry-run previewing the lockfile, and dcb upgrade writing devcontainer-lock.json.](assets/feature-versions.gif)

In this recording we check an OCI Feature configuration with `dcb outdated`, preview the generated lockfile with `dcb upgrade --dry-run`, write `devcontainer-lock.json` with `dcb upgrade`, and inspect the resulting file.

## Pin Features with a lockfile

Pass the hidden upstream compatibility flags `--experimental-lockfile` and `--experimental-frozen-lockfile` on `dcb build` or `dcb up`:

```sh
dcb build --workspace-folder . --experimental-lockfile
dcb up --workspace-folder . --experimental-frozen-lockfile
```

- **Creating vs updating a lockfile:** `--experimental-lockfile` creates `devcontainer-lock.json` beside `devcontainer.json` (or `.devcontainer-lock.json` beside `.devcontainer.json`) when no lockfile exists yet. Once a lockfile already exists—even an empty file—a plain `dcb build` or `dcb up` automatically refreshes and rewrites it after the command succeeds, without requiring `--experimental-lockfile`.
- **Recorded fields and atomicity:** The lockfile records remote Feature versions, resolved references, integrity digests, and hard dependencies (local Features are omitted; HTTPS archives verify recorded archive digests). Publication is atomic and runs only after the command completes, so a failed or interrupted build leaves the existing lockfile unchanged.
- **Frozen mode:** `--experimental-frozen-lockfile` fails if the lockfile is missing or the resolved Feature graph differs (whitespace changes do not count as drift) and never writes, even when combined with `--experimental-lockfile`.
- **Moving to a newer version without `dcb upgrade`:** To resolve a newer version for an already-locked Feature reference during `build` or `up`, remove that Feature's entry from `devcontainer-lock.json` and run `dcb build` or `dcb up` again.

Verify that `devcontainer-lock.json` is written beside your configuration and that a subsequent run with `--experimental-frozen-lockfile` exits `0`.

## Check outdated Features and upgrade lockfiles

Report current (locked or wanted), wanted, and latest published OCI Feature versions as a text table or JSON without modifying lockfiles:

```sh
dcb outdated --workspace-folder .
dcb outdated --config .devcontainer/devcontainer.json --output-format json
```

To regenerate the lockfile or update a Feature version requirement in place, run `dcb upgrade`:

```sh
dcb upgrade --workspace-folder . --dry-run
dcb upgrade --workspace-folder .
dcb upgrade --config .devcontainer/devcontainer.json \
  --feature registry.example/collection/sample \
  --target-version 2
```

- `--dry-run` prints pretty lockfile JSON to stdout (it still writes a requested `--feature` change and refreshes an existing lockfile during resolution).
- Without `--dry-run`, `dcb upgrade` writes no stdout on success and rewrites the canonical lockfile beside `devcontainer.json`.
- The hidden paired flags `--feature` (`-f`) and `--target-version` (`-v`, accepting `x`, `x.y`, or `x.y.z`) update the first matching Feature requirement while preserving JSONC comments and formatting.

![Terminal screenshot showing dcb outdated printing current, wanted, and latest Feature versions, followed by dcb upgrade writing devcontainer-lock.json.](assets/feature-versions.png)

In the capture above, `dcb outdated` reports the current, wanted, and latest versions for the configured OCI Feature, `dcb upgrade --dry-run` previews the lockfile JSON, and `dcb upgrade` writes `.devcontainer/devcontainer-lock.json`.

Verify that `.devcontainer/devcontainer-lock.json` exists and that `dcb outdated --workspace-folder .` now reports the pinned version in its `Current` column.
