---
title: Overview
product: dcbuild
order: 14
---

`dcbuild` builds and runs [development containers](https://containers.dev/) from a `devcontainer.json`. It reads the same configuration as the [Dev Container CLI](https://github.com/devcontainers/cli), installs the same OCI Features, and runs the same lifecycle commands.

- **Build.** `dcbuild build` turns a configuration into an image. It builds on the Docker daemon's built-in BuildKit, installs each Feature as a separate cached step, and can load, push, or export the result for one or more platforms.
- **Run.** `dcbuild up` builds the image when needed, creates and starts the container, and runs the lifecycle commands. `dcbuild exec` runs a command in it, and `dcbuild down` removes it. See [Dev container build and startup timeline](devcontainer-timeline.md).
- **Read.** Commands other than `outdated`, `upgrade`, `features info`, `features resolve-dependencies`, `features test`, `features publish`, `templates metadata`, and `templates generate-docs` write one JSON result line to stdout, except help, a valid `exec` invocation, and archive exports to stdout. Logs go to stderr. Exit codes separate operation failures (`1`) from invalid invocations (`2`).

## Relation to the Dev Container CLI

`dcbuild` is an independent Go implementation of the [Dev Container specification](https://containers.dev/implementors/spec/) targeting feature parity with `devcontainers/cli`: the same configuration produces the same image and container. Command names and flags follow upstream where the concept matches.

Containers carry the upstream labels (`devcontainer.local_folder`, `devcontainer.config_file`) and lifecycle marker files, so upstream tools and editors recognize containers that `dcbuild` creates and `dcbuild` recognizes containers created by upstream tools.

Parity is measured continuously by the repository's parity harness, which runs both CLIs against upstream test fixtures and compares the JSON result, image metadata, container environment, labels, mounts, user, working directory, and lifecycle and Feature output.

Differences from the upstream Dev Container CLI:

| `dcbuild` | Upstream CLI |
| --- | --- |
| Single static Go binary. | Node.js package. |
| Builds through the Docker Engine API on the daemon's built-in BuildKit. | Shells out to `docker` and `docker buildx`. |
| Writes one JSON result line for commands other than `outdated`, `upgrade`, `features info`, `features resolve-dependencies`, `features test`, `features publish`, `templates metadata`, and `templates generate-docs`, except help, a valid `exec` invocation, and archive exports to stdout. | Output format varies by command. |
| Docker Engine only. | Docker, or Podman through `--docker-path`. |
| Can stage the VS Code server into the image at build time with `--vscode-server`. | The editor installs the server on attach. |
| Adds `down`, `inspect`, `generate`, `server`, `skills`, and `up --no-start`. | Also includes additional Template commands. |
| Resolves Git workspace roots natively using the calling process's credentials and an explicit `--git-prefix`. | Invokes the host `git` binary. |

See [Git workspace discovery and process credentials](git-workspace-discovery.md) for the exact Git discovery rules, Linux account lookup behavior, and credential boundaries.

## Requirements

`dcbuild` requires a Docker Engine reachable through standard `DOCKER_HOST` and related environment variables. The `docker` command is not needed. Both the containerd image store and the classic image store work (OCI archive exports require the containerd image store or a separate BuildKit worker). Podman is not supported. Packaging and publishing local Features, documentation generation, `outdated`, `upgrade`, `features info`, `features resolve-dependencies`, and `templates metadata` do not require Docker.

Builds use the daemon's built-in BuildKit by default. To use a separate BuildKit daemon, set `BUILDKIT_HOST` or pass `--buildkit-addr`. See [Configuration](configuration.md#docker-buildkit-and-registry-credentials).

Release binaries target Linux and macOS on `amd64` and `arm64`.

## Go libraries

The Go packages behind `dcbuild` can be embedded directly in services and operators to build images, run containers on Docker or Kubernetes, or project configurations into Kubernetes Pods without shelling out. Start with [Go library tutorial](go-library-tutorial.md) or browse [Go libraries](go-library.md).
