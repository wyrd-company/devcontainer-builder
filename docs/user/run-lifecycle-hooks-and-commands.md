---
title: Run lifecycle hooks and shell commands
product: dcbuild
order: 5
---

Use these steps to separate container startup from in-container lifecycle execution, stop lifecycle hooks at a chosen stage, and run interactive or scripted commands inside a running dev container with `dcb exec`. Look up every flag, default, GPU/probe/folder setting, and compatibility option in [Command line](command-line.md).

![Terminal recording showing dcb up --skip-post-create followed by dcb run-user-commands with --remote-env and --stop-for-personalization, then dcb exec and dcb down.](assets/lifecycle-hooks.gif)

In this recording we start a container with lifecycle hooks skipped, run the lifecycle hooks separately with `dcb run-user-commands --remote-env GREETING=hello --stop-for-personalization`, verify the hook output with `dcb exec`, and clean up with `dcb down`.

## Separate startup from lifecycle hooks

By default `dcb up` runs `initializeCommand` on the host, then `onCreateCommand`, `updateContentCommand`, `postCreateCommand`, dotfiles installation, `postStartCommand`, and `postAttachCommand` inside the container, writing marker files so reused containers skip creation hooks. See [Dev container build and startup timeline](devcontainer-timeline.md) for the exact order.

Start from a workspace using `.devcontainer/devcontainer.json` from [Getting started](getting-started.md) ([minimal-devcontainer.json](examples/minimal-devcontainer.json)), whose `postCreateCommand` writes `ready` to `/tmp/dcb-ready`. Start the container without running in-container hooks, then run hooks explicitly up to the personalization boundary:

```sh
dcb up --workspace-folder . --skip-post-create
dcb run-user-commands --workspace-folder . \
  --remote-env GREETING=hello \
  --stop-for-personalization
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

When multiple stop flags combine, the earliest stop point wins (`waitFor` at `postCreateCommand` precedes dotfiles; `--stop-for-personalization` follows dotfiles; `waitFor` at `initializeCommand` skips all container hooks). Verify which hooks ran and where execution stopped from `phasesRun` and `result` (`skipNonBlocking`, `prebuild`, `stopForPersonalization`, or `done`) in `dcb run-user-commands`'s JSON result:

```json
{"containerId":"3f1c...","outcome":"success","phasesRun":[{"hook":"postCreateCommand","origin":"devcontainer.json"}],"remoteUser":"vscode","remoteWorkspaceFolder":"/workspaces/dcb-life","result":"stopForPersonalization"}
```

![Terminal screenshot showing dcb up --skip-post-create, dcb run-user-commands with --remote-env and --stop-for-personalization returning phasesRun and result stopForPersonalization, and dcb exec verifying /tmp/dcb-ready.](assets/lifecycle-hooks.png)

In the capture above, `dcb up --skip-post-create` starts the container without running hooks, `dcb run-user-commands --remote-env GREETING=hello --stop-for-personalization` runs `postCreateCommand` and reports `"result":"stopForPersonalization"`, and `dcb exec` prints `ready`.

## Run commands in the container with `dcb exec`

`dcb exec` stops parsing `dcb` flags at the container command so all subsequent arguments pass through unchanged:

```sh
dcb exec --workspace-folder . -- cat /tmp/dcb-ready
```

Override user, working directory, environment, or terminal allocation with `--user`, `--remote-workspace-folder`, `--remote-env KEY=VALUE` (configuration `remoteEnv` takes precedence for matching keys), and `--tty`. A running command exits with its own exit code and no JSON envelope; invalid invocations exit `2` with a JSON error line and empty stderr; operation failures before the command starts exit `1` with empty stdout and an error diagnostic on stderr (`dcb: error:` in text mode or `{"type":"diagnostic","level":"error",...}` in JSON mode).

When you are finished, remove the container with `dcb down --workspace-folder .`.
