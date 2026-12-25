---
title: Build and export images
product: dcb
order: 3
---

Use `dcb build` to turn a `devcontainer.json` and its Features into a container image, load it into Docker, push it to a registry, or export it through BuildKit exporters. Every option is listed in [Command line](command-line.md#dcb-build).

## Build and load a local image

Start from a Dockerfile or image configuration (see [dockerfile-devcontainer.json](examples/dockerfile-devcontainer.json) for a Dockerfile example) and build it into the local Docker daemon:

```sh
dcb build --workspace-folder . --image-name example:dev
```

`dcb build` loads the built image into Docker by default whenever neither `--push` nor `--output` is set, and writes one JSON result line with `"imageName":["example:dev"]`. Pass `--load=false` to build into the BuildKit cache only (`"cacheOnly":true`).

## Build and push a multi-platform image

Docker cannot load a multi-platform image list into the local image store, so pass `--push` (or an OCI `--output`) when repeating `--platform`:

```sh
dcb build --workspace-folder . \
  --image-name registry.example.com/team/dev:1.0 \
  --platform linux/amd64 --platform linux/arm64 \
  --push
```

Pass `--build-arg KEY=VALUE`, `--label KEY=VALUE`, `--cache-from`, `--cache-to`, `--no-cache`, `--pull`, `--skip-features`, or `--additional-features` to customize the build. `dcb up` accepts the same build flags except the export flags, using `--build-no-cache` instead of `--no-cache`.

## Export images with build exporters

Pass `--output` with either a directory path or a BuildKit CSV exporter specification (quote attributes that contain commas, such as `'type=image,"name=example.test/sample:one,example.test/sample:two"'`). `--output` cannot be combined with `--push` or `--load`.

| `--output` value | Result |
| --- | --- |
| `results` or `type=local,dest=results` | Image filesystem written to a local directory. |
| `type=tar,dest=result.tar` | Image filesystem as a tar archive. |
| `type=oci,dest=image.tar` | OCI image archive. |
| `type=oci,tar=false,dest=layout` | OCI image layout directory. |
| `type=docker,dest=image.tar` | Docker image archive via the Docker Engine API. |
| `type=docker` | Load into Docker (retains the JSON result line). |
| `type=image,name=example.test/sample:latest` | Export a named image. |
| `type=registry,name=example.test/sample:latest` | Push a named image using existing registry credentials. |
| `type=image,name=example.test/sample:latest,push=true` | Push a named image using existing registry credentials. |
| `type=cacheonly` | Keep the build result in the build cache only. |

`--image-name` supplies the default image name when `name=` is omitted, and `type=registry` is shorthand for `type=image,push=true`. The classic Docker image store does not provide the OCI exporter; enable Docker's containerd image store or use a separate BuildKit worker for OCI exports.

Streaming an archive to stdout (`--output -`, `dest=-`, or an omitted destination on `type=tar` or `type=oci`) writes only archive bytes on stdout with no JSON result line. Writing archive bytes directly to an interactive terminal is refused with exit code `2` and a JSON error result; redirect stdout to a file or pipe, or specify `dest=<path>`. Other explicit exports return `output` in the JSON result, and local exports also return `outputDir`.

## Use a separate BuildKit daemon

By default, builds run on the Docker daemon's built-in BuildKit. To target a standalone BuildKit daemon, set `BUILDKIT_HOST` or pass `--buildkit-addr` (the flag takes precedence):

```sh
BUILDKIT_HOST=tcp://buildkit.example.com:1234 \
  dcb build --workspace-folder . \
  --image-name registry.example.com/team/dev:1.0 \
  --push
```

Registry authentication reads `DOCKER_AUTH_CONFIG` and Docker's `config.json` automatically; see [Configuration](configuration.md#docker-buildkit-and-registry-credentials) for credential rules and helper behavior.

## Stage the VS Code server into an image

Add `--vscode-server` on `dcb build`, `dcb up`, or `dcb generate` to download, digest-verify, and stage the VS Code server at `~/.vscode-server/bin/<commit>/` of the remote user during the build:

```sh
dcb build --workspace-folder . \
  --image-name example:dev \
  --vscode-server \
  --vscode-quality stable
```

Use `--vscode-commit`, `--vscode-quality` (`stable` or `insider`), `--vscode-platform`, and `--vscode-alpine` when targeting a specific build or musl image.

## Inspect staged build artifacts without building

`dcb build` and `dcb up` remove temporary staged build artifacts after success or failure unless you pass `--keep` (including when using `--work-dir`; on failure, `contextDir` appears in the error JSON only when `--keep` retains it).

To inspect the generated Dockerfile, staged Features, or VS Code server archive directly without running a build:

```sh
dcb generate --workspace-folder . --work-dir ./generated
dcb features --workspace-folder . --out ./staged-features
dcb server --out ./server --platform linux/amd64
```

Verify the generated Dockerfile path in `dcb generate`'s JSON result (`dockerfile` and `contextDir`), and inspect `features` in `dcb features`'s JSON result.
