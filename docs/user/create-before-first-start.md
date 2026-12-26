---
title: Create a container before first start
product: dcbuild
order: 4
---

Use `dcbuild up --no-start` when an external tool needs to attach networks, bind sockets, or inspect a created dev container before PID 1 starts and before any in-container lifecycle hooks run. This mode extends the upstream CLI without changing ordinary `dcbuild up`.

![Terminal recording showing dcbuild up --no-start creating a container with started false, followed by dcbuild up starting it and running lifecycle hooks, then dcbuild down removing it.](assets/create-before-start.gif)

In this recording we create a container without starting it, start and initialize it with a second `dcbuild up`, and remove it with `dcbuild down`.

## Create the container without starting it

Run `dcbuild up --no-start` in the workspace directory:

```sh
dcbuild up --no-start --workspace-folder .
```

`dcbuild` runs `initializeCommand` on the host, builds or pulls the image if needed, creates the container with the same names, mounts, labels, run arguments, and metadata as ordinary `up`, and exits before starting the container:

```json
{"containerId":"3f1c...","outcome":"success","remoteUser":"vscode","remoteWorkspaceFolder":"/workspaces/dcbuild-demo","started":false}
```

Repeating `dcbuild up --no-start` reuses the existing container and never stops a container that is already running. Container setup, UID remapping, probes, dotfiles, image entrypoints, and in-container lifecycle hooks wait for the later ordinary `up`.

## Bind external resources and start the container

After attaching your external networks, sockets, or inspection hooks to the reported `containerId`, run ordinary `dcbuild up`:

```sh
dcbuild up --workspace-folder .
```

`dcbuild` runs `initializeCommand` on the host again (matching upstream repeated `up`), starts the existing container, remaps `remoteUser` UID/GID if enabled, and runs the configured lifecycle commands:

```json
{"containerId":"3f1c...","outcome":"success","remoteUser":"vscode","remoteWorkspaceFolder":"/workspaces/dcbuild-demo"}
```

## Remove the container

When you are done, remove the container with `dcbuild down`:

```sh
dcbuild down --workspace-folder .
```

`dcbuild` stops and removes the container and prints:

```json
{"outcome":"success"}
```

![Terminal screenshot showing dcbuild up --no-start returning started false, ordinary dcbuild up starting the container and running postCreateCommand, and dcbuild down removing it.](assets/create-before-start.png)

In the capture above, `dcbuild up --no-start` creates the container and returns `"started":false`, the follow-up `dcbuild up` starts the same container ID and runs `postCreateCommand`, and `dcbuild down` removes it.

## Compose and bind-mount requirements

- **Docker Compose:** Creates all selected services in dependency order without starting them; health and completion dependency checks run on the later ordinary `up`. Runtime namespace dependencies that require a running peer can still prevent creation, and changing the Compose configuration between create and start can recreate a service.
- **Bind sources:** Every bind mount source—including Docker Compose bind volumes and short volume syntax—must exist before creation. `dcbuild` does not create missing bind directories in `--no-start` mode.
- **Unsupported mount options in `--no-start`:** Create-only mode rejects SELinux `z`/`Z` relabel options on Compose and Docker `runArgs` bind mounts and rejects `bind-create-src`, because the strict Docker Engine mount API cannot preserve them. Ordinary `dcbuild up` continues to support them.

Go library callers can use the same two-step flow with `UpRequest.NoStart` on `pkg/host/docker` and `pkg/host/dockercompose` (see [Embed hosts, registry credentials, and tooling](embed-hosts-and-registry-auth.md#run-docker-and-compose-hosts)).
