---
title: Control lifecycle hooks, dotfiles, and secrets
product: dcb
order: 5
---

Use these steps to run commands in a workspace container, stop lifecycle execution at a chosen hook, install dotfiles, pass ephemeral environment variables and secrets, or configure terminal dimensions, probes, GPUs, data folders, and bundled agent skills. Look up every flag and default in [Command line](command-line.md).

![Terminal recording showing dcb up --skip-post-create followed by dcb run-user-commands with --remote-env and --stop-for-personalization, then dcb exec and dcb down.](assets/lifecycle-and-secrets.gif)

In this recording we start a container with lifecycle hooks skipped, run the lifecycle hooks separately with `dcb run-user-commands --remote-env`, verify the result with `dcb exec`, and clean up with `dcb down`.

## Control which lifecycle hooks run

By default `dcb up` runs `initializeCommand` on the host, then `onCreateCommand`, `updateContentCommand`, `postCreateCommand`, dotfiles installation, `postStartCommand`, and `postAttachCommand` inside the container, writing marker files so reused containers skip creation hooks. See [Dev container build and startup timeline](devcontainer-timeline.md) for the exact order.

To separate container startup from lifecycle execution, skip hooks during `up` and run them explicitly with `dcb run-user-commands`:

```sh
dcb up --workspace-folder . --skip-post-create
dcb run-user-commands --workspace-folder . --stop-for-personalization
```

Key lifecycle control flags (all booleans, defaulting to `false`):

- `--skip-post-create`: skips all container lifecycle hooks and dotfiles.
- `--skip-post-attach`: skips only `postAttachCommand`.
- `--skip-non-blocking-commands` (`up`, `run-user-commands`, `set-up`): stops after the merged `waitFor` hook (`updateContentCommand` by default).
- `--prebuild` (`up`, `run-user-commands`): reruns `updateContentCommand` even when its marker is current and stops there.
- `--stop-for-personalization` (`run-user-commands`): stops after `postCreateCommand` and dotfiles, before `postStartCommand`.
- `--remove-existing-container` (`up`): replaces the existing workspace container for a fresh lifecycle.
- `--expect-existing-container` (`up`): fails before building or removing if the container does not exist.
- `dcb set-up --container-id <container-id> --workspace-folder .`: applies a configuration's lifecycle hooks to a container `dcb` did not create, where `<container-id>` is the Docker container ID.

When multiple stop flags combine, the earliest stop point wins (`waitFor` at `postCreateCommand` precedes dotfiles; `--stop-for-personalization` follows dotfiles; `waitFor` at `initializeCommand` skips all container hooks). Verify which hooks ran and where execution stopped from `phasesRun` and `result` (`skipNonBlocking`, `prebuild`, `stopForPersonalization`, or `done`) in `dcb run-user-commands`'s JSON result.

![Terminal screenshot showing dcb run-user-commands returning phasesRun and result stopForPersonalization, followed by dcb exec output.](assets/lifecycle-and-secrets.png)

In the capture above, `dcb up --skip-post-create` starts the container without running hooks, `dcb run-user-commands --stop-for-personalization` executes `postCreateCommand` and reports `"result":"stopForPersonalization"`, and `dcb exec` confirms the hook ran.

## Pass remote environment variables and lifecycle secrets

Pass ephemeral variables to lifecycle commands and dotfiles with repeatable `--remote-env KEY=VALUE` (`up`, `run-user-commands`, `set-up`) and `--secrets-file <path>` (`up`, `run-user-commands`), where `<path>` is a JSON/JSONC file (or pipe such as `/dev/stdin`) mapping names to strings, numbers, or booleans:

```sh
dcb up --workspace-folder . \
  --remote-env SAMPLE_MODE=test \
  --secrets-file ./secrets.json
```

Precedence is `--secrets-file` over configuration `remoteEnv` over `--remote-env`. Neither `--remote-env` nor secrets are persisted in container config, labels, or configuration snapshots, and later `dcb exec` calls do not receive them. `dcb` masks secret values (and their quoted, JSON-escaped, base64, and URL-escaped forms) as `********` in stderr and JSON results.

## Install dotfiles

Clone and install a dotfiles repository after `postCreateCommand` and before `postStartCommand` on `up`, `run-user-commands`, or `set-up`:

```sh
dcb up --workspace-folder . \
  --dotfiles-repository https://example.com/example-owner/dotfiles.git \
  --dotfiles-install-command install.sh
```

A shorthand such as `example-owner/dotfiles` (no `:` and not starting with `/`, `./`, or `../`) resolves to GitHub. Without `--dotfiles-install-command`, `dcb` runs the first existing script among `install.sh`, `install`, `bootstrap.sh`, `bootstrap`, `script/bootstrap`, `setup.sh`, `setup`, and `script/setup`, or symlinks top-level dotfiles into the home folder. `--dotfiles-target-path` defaults to `~/dotfiles` (existing directories are reused without cloning). The container must have `git`; `dcb` clones into a temporary sibling directory, moves it atomically, and writes its completion marker only after install succeeds (failed installs warn on stderr and retry on the next `up`).

## Run commands in a container with `dcb exec`

`dcb exec` stops parsing `dcb` flags at the container command so all subsequent arguments pass through unchanged:

```sh
dcb exec --workspace-folder . -- sh -c 'whoami && pwd'
```

Override user, working directory, environment, or terminal allocation with `--user`, `--remote-workspace-folder`, `--remote-env KEY=VALUE` (configuration `remoteEnv` takes precedence for matching keys), and `--tty`. A running command exits with its own exit code and no JSON envelope; invalid invocations exit `2` with a JSON error line and empty stderr; operation failures before the command starts exit `1` with empty stdout and an error diagnostic on stderr (`dcb: error:` in text mode or `{"type":"diagnostic","level":"error",...}` in JSON mode).

## Tune GPUs, data folders, terminal dimensions, probes, and snapshots

- **GPU availability:** `--gpu-availability` on `up` defaults to `detect` (checks the Engine NVIDIA runtime when `hostRequirements.gpu` is set), or accepts `all` or `none` (explicit `runArgs` and Compose GPU settings are always preserved).
- **Data folders:** Set `--user-data-folder` for host staging and Compose materialized configs/secrets (removed automatically by `dcb down`), `--container-data-folder` for lifecycle/dotfiles markers (default `~/.devcontainer`), `--container-system-data-folder` for one-time `/etc/environment` and `/etc/profile` patch markers (default `/var/devcontainer`), and `--container-session-data-folder` to cache user environment probe results (`env-<probe-mode>.json`).
- **Terminal size and probes:** Supply `--terminal-columns` and `--terminal-rows` together on `up`, `set-up`, `run-user-commands`, `read-configuration`, `exec`, or `outdated` to size PTYs (Engine API 1.42+; zero leaves size unspecified). Override the default `loginInteractiveShell` probe with `--default-user-env-probe` (`none`, `interactiveShell`, `loginShell`, `loginInteractiveShell`; 10-second timeout).
- **Configuration snapshots:** Pass `--include-configuration` or `--include-merged-configuration` on `up` or `set-up`, or run `dcb read-configuration --workspace-folder . --include-merged-configuration --include-features-configuration`.

## Install the bundled agent skill

Install the bundled skill describing `dcb`'s commands, JSON envelopes, and exit codes:

```sh
dcb skills --list
dcb skills dcb
dcb skills install --dir .agents/skills
```

Verify that `.agents/skills/dcb/SKILL.md` appears in the `installed` array of the JSON result.
