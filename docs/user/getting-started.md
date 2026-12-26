---
title: Getting started
product: dcbuild
order: 1
---

In this tutorial we create a disposable workspace with a `devcontainer.json`, start a development container with `dcbuild up`, run a command inside it to verify the remote user, workspace path, and lifecycle hook output, and then remove the container with `dcbuild down`. It takes about five minutes.

Before we start, install `dcbuild` ([Install dcbuild](install.md)) and make sure a Docker Engine is reachable through `DOCKER_HOST` or the default local socket.

![Terminal recording showing dcbuild up starting a dev container, dcbuild exec verifying the remote user, workspace path, and postCreateCommand marker, and dcbuild down removing the container.](assets/getting-started.gif)

In this recording we run the complete `dcbuild up`, `dcbuild exec`, and `dcbuild down` workflow on the sample workspace below.

## Create a sample workspace

First we create an empty directory and add `.devcontainer/devcontainer.json` (you can also download [minimal-devcontainer.json](examples/minimal-devcontainer.json)):

```sh
mkdir dcbuild-demo && cd dcbuild-demo && mkdir .devcontainer &&
cat <<'EOF' > .devcontainer/devcontainer.json
{
  "name": "dcbuild-quickstart",
  "image": "mcr.microsoft.com/devcontainers/base:alpine",
  "remoteUser": "vscode",
  "postCreateCommand": "echo ready > /tmp/dcbuild-ready"
}
EOF
```

This configuration selects the official Alpine devcontainer base image, sets `remoteUser` to `vscode`, and runs `postCreateCommand` after the container starts to write `/tmp/dcbuild-ready`. See [Dev container build and startup timeline](devcontainer-timeline.md) for how each stage runs.

## Start the container

Now we start the development container from the workspace directory:

```sh
dcbuild up --workspace-folder .
```

`dcbuild up` pulls the image if needed, binds `dcbuild-demo` into `/workspaces/dcbuild-demo`, starts the container, runs `postCreateCommand`, and writes a single JSON result line to stdout (logs go to stderr):

```json
{"containerId":"3f1c...","outcome":"success","remoteUser":"vscode","remoteWorkspaceFolder":"/workspaces/dcbuild-demo"}
```

Notice `"outcome":"success"`, `"remoteUser":"vscode"`, and `"remoteWorkspaceFolder":"/workspaces/dcbuild-demo"`.

## Run a command inside the container

Now we run a command in the container with `dcbuild exec` to verify the active user, the mounted workspace directory, and the file created by `postCreateCommand`:

```sh
dcbuild exec --workspace-folder . -- sh -c 'whoami && pwd && cat /tmp/dcbuild-ready'
```

`dcbuild exec` passes the container command's stdout and stderr straight through with no JSON wrapper and exits with the command's exit code:

```text
vscode
/workspaces/dcbuild-demo
ready
```

We see `vscode` as the active user, `/workspaces/dcbuild-demo` as the working directory, and `ready` from `/tmp/dcbuild-ready`.

![Terminal output of dcbuild up and dcbuild down, each ending in a JSON result line, and of dcbuild exec printing the remote user, workspace path, and lifecycle marker.](assets/up-exec-down.png)

In the capture above, `dcbuild up` returns its JSON result with `containerId`, `remoteUser`, and `remoteWorkspaceFolder`, `dcbuild exec` prints `vscode`, `/workspaces/dcbuild-demo`, and `ready`, and `dcbuild down` returns `{"outcome":"success"}`.

## Remove the container

Now we stop and remove the workspace container:

```sh
dcbuild down --workspace-folder .
```

`dcbuild down` writes one JSON result line:

```json
{"outcome":"success"}
```

Verify that the container is gone by inspecting the workspace:

```sh
dcbuild inspect --workspace-folder .
```

`dcbuild inspect` exits with code `1` and reports that no container exists for the workspace:

```json
{"description":"dcbuild could not complete the requested command","message":"docker host: container not found","outcome":"error"}
```

## Where to go next

- Build, push, and export custom images in [Build and export images](build-and-export-images.md).
- Stage a container before first start in [Create a container before first start](create-before-first-start.md).
- Control lifecycle hooks and run container commands in [Run lifecycle hooks and shell commands](run-lifecycle-hooks-and-commands.md), pass secrets in [Pass secrets and ephemeral variables at startup](pass-secrets-at-startup.md), install dotfiles in [Install dotfiles on container startup](install-dotfiles-on-startup.md), or install the bundled skill in [Install the bundled agent skill](install-agent-skill.md).
- Configure workspace mounts, Compose project naming, and `--id-label` selection in [Configure workspace mounts, Compose projects, and ID labels](configure-workspace-mounts-and-labels.md).
- Pin, inspect, and upgrade Features in [Pin, inspect, and upgrade Feature versions](manage-feature-lockfiles.md).
- Write your own Features: [test them](test-features.md), [package and document them](package-and-document-features.md), and [publish them](publish-features.md).
- Look up every command and flag in [Command line](command-line.md) and every `devcontainer.json` property in [Configuration](configuration.md).
- Embed `dcbuild` from Go in [Go library tutorial](go-library-tutorial.md).
