---
title: Manage containers and lifecycle
product: dcb
order: 4
---

Use these workflows to run commands inside a dev container, control lifecycle hooks and dotfiles, pass secrets and environment overrides, customize workspace mounts and container selection, or stage containers before first start. For every flag and default, see [Command line](command-line.md).

## Run commands in a workspace container

`dcb exec` stops parsing `dcb` flags at the container command so all later arguments pass through unchanged (both with and without `--`):

```sh
dcb exec --workspace-folder . -- ls -la /workspaces
```

Override the user, working directory, or environment for one command with `--user`, `--remote-workspace-folder`, and repeatable `--remote-env KEY=VALUE` (configuration `remoteEnv` takes precedence over `--remote-env` for matching keys, matching upstream). Pass `--tty` to allocate a pseudo-terminal.

`dcb exec` has three outcomes:

- **Command runs:** No JSON result line is written; stdout and stderr pass through and `dcb` exits with the container command's exit code.
- **Invalid invocation:** Exit code `2`, one JSON error line on stdout, and empty stderr at the default log level.
- **Operation failure before the command starts:** Exit code `1`, empty stdout, and an error diagnostic on stderr (`dcb: error:` in text mode, or `{"type":"diagnostic","level":"error",...}` with `--log-format json`).

## Control lifecycle hooks

`dcb up` runs `initializeCommand` on the host, then `onCreateCommand`, `updateContentCommand`, `postCreateCommand`, dotfiles installation, `postStartCommand`, and `postAttachCommand` inside the container, recording marker files so reused containers skip creation hooks. See [Dev container build and startup timeline](devcontainer-timeline.md) for the full sequence.

- Skip all container lifecycle hooks and dotfiles with `--skip-post-create`, or skip only `postAttachCommand` with `--skip-post-attach`.
- Stop after the merged `waitFor` hook (`updateContentCommand` by default) with `--skip-non-blocking-commands` on `up`, `run-user-commands`, or `set-up`.
- Rerun `updateContentCommand` and stop there for prebuilt images with `--prebuild` on `up` or `run-user-commands`.
- Stop after `postCreateCommand` and dotfiles (before `postStartCommand`) with `--stop-for-personalization` on `run-user-commands`.
- Replace an existing workspace container with `--remove-existing-container`, or require an existing container before building or removing with `--expect-existing-container` on `up`.
- Apply a configuration's lifecycle hooks to an externally created container with `dcb set-up --container-id <container-id> --workspace-folder .`, where `<container-id>` is the Docker container ID.

When multiple stop controls are combined, the earliest stop point wins (`waitFor` at `postCreateCommand` precedes dotfiles; `--stop-for-personalization` follows dotfiles; `waitFor` at `initializeCommand` skips all container hooks). `dcb run-user-commands` reports the stop point in its JSON `result` field (`skipNonBlocking`, `prebuild`, `stopForPersonalization`, or `done`) and lists executed hooks in `phasesRun`.

## Create a container before first start

Run `dcb up --no-start` when an external tool needs to bind sockets or resources to the container before PID 1 starts:

```sh
dcb up --no-start --workspace-folder .
```

The JSON result includes `containerId`, `"outcome":"success"`, and `"started":false`. Repeating `--no-start` reuses the existing container and never stops an already running one. After binding resources, run `dcb up --workspace-folder .` to start the container and run UID remapping, probes, dotfiles, and lifecycle hooks. `initializeCommand` still runs on the host on each `up` invocation.

Create-only mode requires all bind mount sources (including Docker Compose bind volumes) to exist before creation and rejects SELinux `z`/`Z` relabel options and `bind-create-src` because the strict Docker Engine mount API cannot preserve them.

## Install dotfiles

Pass `--dotfiles-repository` on `up`, `run-user-commands`, or `set-up` to clone and install dotfiles after `postCreateCommand` and before `postStartCommand`:

```sh
dcb up --workspace-folder . \
  --dotfiles-repository https://example.com/example-owner/dotfiles.git \
  --dotfiles-install-command install.sh
```

A shorthand such as `example-owner/dotfiles` (no `:` and not starting with `/`, `./`, or `../`) resolves to GitHub. Without `--dotfiles-install-command`, `dcb` runs the first existing script among `install.sh`, `install`, `bootstrap.sh`, `bootstrap`, `script/bootstrap`, `setup.sh`, `setup`, and `script/setup`, or symlinks top-level dotfiles into the home directory. `--dotfiles-target-path` defaults to `~/dotfiles` (an existing directory is reused without cloning). The container must have `git`; `dcb` clones into a temporary sibling directory, moves it atomically, and writes its completion marker only after install succeeds (failed installs warn on stderr and retry on the next `up`).

## Pass remote environment variables and lifecycle secrets

Supply ephemeral variables for lifecycle hooks and dotfiles with `--remote-env KEY=VALUE` (`up`, `run-user-commands`, `set-up`) and `--secrets-file <path>` (`up`, `run-user-commands`), where `<path>` is a JSON/JSONC file (or pipe such as `/dev/stdin`) mapping names to strings, numbers, or booleans:

```sh
dcb up --workspace-folder . \
  --remote-env SAMPLE_MODE=test \
  --secrets-file ./secrets.json
```

Precedence is `--secrets-file` over configuration `remoteEnv` over `--remote-env`. Neither `--remote-env` nor secrets are stored in container config, labels, or configuration snapshots, and later `dcb exec` calls do not inherit them. `dcb` masks secret values (plus quoted, JSON-escaped, base64, and URL-escaped forms) as `********` across stderr and JSON results.

## Configure workspace mounts and container selection

In single-container mode, `dcb up` mounts the workspace's Git working tree root by default (`--mount-workspace-git-root=true`). Use `--mount-workspace-git-root=false` to bind only the workspace folder, `--mount-git-worktree-common-dir` for linked worktrees created with `git worktree add --relative-paths`, `--git-prefix <path>` to resolve `%(prefix)/` relative Git includes (see [Git workspace discovery and process credentials](git-workspace-discovery.md)), `--workspace-mount-consistency` on macOS/Windows, and repeatable `--mount type=<bind|volume>,source=<source>,target=<target>[,external=<true|false>]` for extra mounts.

To select containers by custom labels instead of workspace labels, pass repeatable `--id-label <name>=<value>` on `up`, `exec`, `read-configuration`, `run-user-commands`, `down`, and `inspect`. When `inspect`, `exec`, `read-configuration`, `run-user-commands`, or `down` receives `--id-label` without `--workspace-folder`, `--config`, or `--override-config`, it selects purely by label and reads no configuration from the current directory.

For Compose workspaces (see [compose-devcontainer.json](examples/compose-devcontainer.json)), `dcb up` refuses by default when another workspace already owns a container in the same `composeProjectName` (listing conflicts in `projectConflicts`). Give each workspace a distinct top-level `name:` in its Compose file, or pass `--allow-project-conflict` on `up` to allow upstream reuse. `dcb down` always refuses to tear down a project containing another workspace's containers.

## Control GPUs, data folders, terminal size, and probes

- **GPUs:** `--gpu-availability` on `dcb up` defaults to `detect` (checks the Docker Engine NVIDIA runtime when `hostRequirements.gpu` is set), or accepts `all` (request unconditionally) or `none` (suppress automatic requests while preserving explicit `runArgs` or Compose GPU config).
- **Data folders:** Set `--user-data-folder` for host staging and Compose materialized configs/secrets (cleaned up automatically by `dcb down`), `--container-data-folder` for container lifecycle/dotfiles markers (default `~/.devcontainer`), `--container-system-data-folder` for one-time `/etc/environment` and `/etc/profile` patch markers (default `/var/devcontainer`), and `--container-session-data-folder` to cache user environment probe results (`env-<probe-mode>.json`).
- **Terminal dimensions:** Pass `--terminal-columns` and `--terminal-rows` together on `up`, `set-up`, `run-user-commands`, `read-configuration`, `exec`, or `outdated` to size lifecycle and `--tty` exec PTYs (requires Docker Engine API 1.42+; zero in either dimension leaves the size unspecified).
- **User environment probe:** Override the default `loginInteractiveShell` probe with `--default-user-env-probe` (`none`, `interactiveShell`, `loginShell`, `loginInteractiveShell`; configuration `userEnvProbe` still wins, and probes time out with a warning after 10 seconds).
- **Configuration snapshots:** Pass `--include-configuration` or `--include-merged-configuration` on `up` or `set-up`, or run `dcb read-configuration --workspace-folder . --include-merged-configuration --include-features-configuration` to inspect substituted and merged configuration JSON.

## Install the bundled agent skill

`dcb` ships an agent skill describing its commands, JSON envelopes, and exit codes:

```sh
dcb skills --list
dcb skills dcb
dcb skills install --dir .agents/skills
```

Verify that `.agents/skills/dcb/SKILL.md` is reported in the `installed` array of the JSON result.
