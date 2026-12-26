---
title: Build and export images
product: dcbuild
order: 3
---

Use `dcbuild build` to turn a `devcontainer.json` and its Features into a container image, load it into Docker, push it to a registry, or export it through BuildKit exporters. Every flag and default is listed in [Command line](command-line.md#dcbuild-build).

![Terminal recording showing dcbuild generate inspecting staged build output and dcbuild build loading a Dockerfile devcontainer image into Docker.](assets/build-and-export.gif)

In this recording we stage a Dockerfile devcontainer with `dcbuild generate` and build and load it into Docker with `dcbuild build`.

## Build and load a local image

Place [dockerfile-devcontainer.json](examples/dockerfile-devcontainer.json) as `.devcontainer/devcontainer.json` alongside [Dockerfile](examples/Dockerfile) as `.devcontainer/Dockerfile`, then build and load the image into the local Docker daemon:

```sh
dcbuild build --workspace-folder . --image-name example:dev
```

`dcbuild build` loads the image into Docker by default whenever neither `--push` nor `--output` is set, and prints one JSON result line:

```json
{"imageName":["example:dev"],"outcome":"success"}
```

Pass `--load=false` to build into the BuildKit cache only (`"cacheOnly":true`).

![Terminal screenshot of dcbuild build showing BuildKit build steps and the JSON success line.](assets/build-and-export.png)

In the capture above, `dcbuild build` runs the Dockerfile steps through BuildKit, loads `dcbuild-guide:dev` into Docker, and returns `{"imageName":["dcbuild-guide:dev"],"outcome":"success"}`.

## Build and push a multi-platform image

Docker cannot load a multi-platform image list into the local image store, so pass `--push` (or an OCI `--output`) when repeating `--platform`:

```sh
dcbuild build --workspace-folder . \
  --image-name registry.example.com/team/dev:1.0 \
  --platform linux/amd64 --platform linux/arm64 \
  --push
```

Pass `--build-arg KEY=VALUE`, `--label KEY=VALUE`, `--cache-from`, `--cache-to`, `--no-cache`, `--pull`, `--skip-features`, or `--additional-features` to customize the build. `dcbuild up` accepts the same build flags except the export flags, using `--build-no-cache` instead of `--no-cache`.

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
  dcbuild build --workspace-folder . \
  --image-name registry.example.com/team/dev:1.0 \
  --push
```

Registry authentication reads `DOCKER_AUTH_CONFIG` and Docker's `config.json` automatically; see [Configuration](configuration.md#docker-buildkit-and-registry-credentials).

## Stage the VS Code server and inspect build artifacts

Add `--vscode-server` on `dcbuild build`, `dcbuild up`, or `dcbuild generate` to download, digest-verify, and stage the VS Code server at `~/.vscode-server/bin/<commit>/` of the remote user (tune with `--vscode-commit`, `--vscode-quality`, `--vscode-platform`, and `--vscode-alpine`).

`dcbuild build` and `dcbuild up` delete temporary staged build files after success or failure unless you pass `--keep`. To inspect staged artifacts directly without building:

```sh
dcbuild generate --workspace-folder . --work-dir ./generated
dcbuild features --workspace-folder . --out ./staged-features
dcbuild server --out ./server --platform linux/amd64
```

Verify that `dcbuild generate` returns `"outcome":"success"` with the `dockerfile` and `contextDir` paths, and `dcbuild features` lists the staged entries under `features`.
