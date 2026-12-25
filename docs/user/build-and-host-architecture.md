---
title: Build, host, and projection architecture
product: dcb
order: 13
---

`dcb` separates image building, workspace discovery, metadata merging, container hosting, and Kubernetes projection into composable Go packages under `pkg/`. Understanding these boundaries explains why host calls require explicit inputs and how `dcb` keeps single-container Docker, Docker Compose, and Kubernetes behavior aligned.

## Why host packages avoid implicit global state

Every host package (`pkg/host/docker`, `pkg/host/dockercompose`, `pkg/host/kubernetes`) and `pkg/builder` accepts its Docker or Kubernetes client, `LocalEnv` map, `RegistryAuth`, and `Stdout`/`Stderr` writers through request or option structs instead of reading `os.Environ()`, `DOCKER_HOST`, or `KUBECONFIG` directly. Keeping process-global state in `pkg/cli` makes the library packages safe to embed in multi-tenant services, HTTP handlers, and Kubernetes controller reconcile loops without cross-request leakage.

## How `pkg/builder` builds a BuildKit LLB graph

Rather than shelling out to `docker buildx`, `pkg/builder` builds a BuildKit LLB graph directly. Each Dev Container Feature compiles into its own `RUN` step: its staged files, option environment file (`devcontainer-features.env`), and install wrapper (`devcontainer-features-install.sh`) are assembled into a scratch layer mounted at `/tmp/dev-container-features/<id>` and executed as `root`:

```go
content := llb.Scratch().File(
	llb.Copy(localCtx, "_features/<id>", "/", &llb.CopyInfo{CopyDirContentsOnly: true}).
		Mkfile("/devcontainer-features.env", 0o644, optionValues).
		Mkfile("/devcontainer-features-install.sh", 0o755, installWrapper),
)
state = state.Run(
	llb.User("root"),
	llb.Args([]string{"/bin/sh", "-c", "cd /tmp/dev-container-features/<id> && ./devcontainer-features-install.sh"}),
	llb.AddMount("/tmp/dev-container-features/<id>", content),
).Root()
```

Because each Feature's mount depends only on its own files and option values, unchanged Features stay cached across builds; editing one Feature invalidates only that Feature and the Features installed after it.

Feature `containerEnv` entries are emitted as Dockerfile `ENV` instructions before each Feature's install step so `$NAME` and `${NAME:-default}` expand at build time against the base image and earlier Features. Configuration-level `containerEnv` is applied afterward without Dockerfile expansion so devcontainer variables expand once and remaining `$` values stay literal.

## `ImageBuilt` and metadata handoff

When `pkg/builder` builds an image, it writes the accumulated `devcontainer.metadata` label (base image metadata, each Feature in install order, then the configuration) onto the built image.

- Set `ImageBuilt: true` on `docker.UpRequest` or `dockercompose.UpRequest` when passing an image built by `pkg/builder` from the same spec and Features. The host trusts that the image label already holds those contributions and appends only runtime updates.
- When `ImageBuilt` is `false` (for example, running directly from a prebuilt image), the Docker and Compose hosts apply each Feature's `containerEnv` at container creation and `pkg/projection/kubernetes` adds it to the Pod spec; build-time Dockerfile `${PATH}` expansion does not happen in that path.

## Command wrapper and environment precedence across runtimes

| Runtime | Default `overrideCommand` | Entrypoint / command behavior | Environment precedence (highest first) |
| --- | --- | --- | --- |
| Single-container Docker | `true` | Always runs the pinned shell wrapper (even when `overrideCommand: false` with no Features, appending inspected image `Entrypoint` and `Cmd`). Authored `runArgs --entrypoint` is parsed and replaced by the wrapper. | Configuration `containerEnv` > ordered Features > image `Env` (bare `runArgs -e KEY` unsets image variables). |
| Docker Compose primary | `false` | Primary shell wrapper runs ordered Feature entrypoints, then the preserved service or image command (`overrideCommand: true` omits the original command). Empty service entrypoint suppresses image `Entrypoint` and `Cmd`; empty command suppresses image `Cmd`. | Configuration `containerEnv` > ordered Features > service `environment` > image `Env` (unset service keys remove image variables; generated override YAML escapes `$`, direct runtime values stay literal). |
| Docker Compose sidecars | n/a | Sidecars receive no primary or Feature overlays and use Docker Engine's native entrypoint reset (including `[""]`). | Service `environment` > image `Env`. |
| Kubernetes image projection | `true` | Shell wrapper runs Feature entrypoints; with `overrideCommand: false`, appends `ImageConfig` `Entrypoint` and `Cmd` (missing `ImageConfig` returns an error). Authored `runArgs --entrypoint` is replaced by the wrapper; `--rm=true` and enabled `--init` are rejected. | Configuration `containerEnv` > ordered Features > `runArgs` > image `Env` (Pod values escape `$`; removing an image-owned variable returns an error because Pod omission inherits image `Env`). |
| Kubernetes Compose projection (`ProjectCompose`) | `false` | Primary wrapper runs Feature entrypoints then service/image command (`PrimaryImageConfig` required for image fallback). Sidecars preserve service entrypoint/command defaults (`SidecarImageConfigs` for fallback/unset checks) with no primary/Feature overlays. | Configuration `containerEnv` > ordered Features > service `environment` > image `Env` (removing an image-owned variable returns an error unless replaced by a Feature or configuration overlay). |

## Lifecycle execution separation

In both Docker and Kubernetes, container creation is separate from lifecycle hook execution. `pkg/lifecycle` builds an ordered plan of hooks from merged `devcontainer.metadata`, and `pkg/host/runner` executes that plan with marker files, user environment probes, and dotfiles installation over any `runner.Execer` transport—Docker Engine exec for single containers and Compose, or Kubernetes Pod exec for Pods.
