---
title: Build, host, and projection architecture
product: dcbuild
order: 21
---

`dcbuild` separates image building, workspace discovery, metadata merging, container hosting, and Kubernetes projection into composable Go packages under `pkg/`. Understanding these boundaries explains which inputs embedders must supply explicitly, which helpers fall back to process environment variables, and how `dcbuild` keeps single-container Docker, Docker Compose, and Kubernetes behavior aligned.

## Explicit inputs and process-environment fallbacks

Core host constructors accept explicit clients and writers instead of reading global stdout/stderr: `pkg/host/docker.New` and `pkg/host/dockercompose.New` take a Docker Engine client, `RegistryAuth`, and `Stdout`/`Stderr` writers, while `pkg/host/kubernetes.New` takes a Kubernetes clientset, an optional `*rest.Config`, and `Stdout`/`Stderr` writers (`kubernetes.Options` has no `RegistryAuth` field). Several packages still read process environment variables by default or as fallbacks when optional fields are omitted, or by design for specific configuration options:

| Package | What reads the process environment | How an embedder controls or isolates it |
| --- | --- | --- |
| `pkg/builder` & `pkg/buildkit` | `buildkit.Connect` and `builder.BaseMetadata` fall back to `BUILDKIT_HOST` when `Options.BuildKitAddress` is empty and to `dockerclient.FromEnv` (`DOCKER_*`) when `Options.Docker` is `nil`. When `Options.RegistryAuth` is `nil`, BuildKit reads Docker client config (`DOCKER_AUTH_CONFIG`, `DOCKER_CONFIG`, `~/.docker`). In addition, `build.options` flags that inherit from the caller by design—bare `--build-arg KEY` (without `=VALUE`), environment-sourced `--secret`, and default `--ssh`—read the process environment directly. `Options.LocalEnv` is never populated from `os.Environ()` (`nil` means empty). | Pass explicit `Options.Docker`, `Options.BuildKitAddress` (when targeting remote BuildKit), `Options.RegistryAuth` (for example `registryauth.Static{}`), and `Options.LocalEnv`. Those fields do **not** isolate bare `--build-arg KEY`, environment-sourced `--secret`, or default `--ssh` in `build.options`; callers handling untrusted configurations must reject or strip those flags before calling `Build`. |
| `pkg/host/local` | A `nil` `InitializeOptions.Env` passes the full process environment (`os.Environ()`) to `initializeCommand`. | Pass a non-nil `InitializeOptions.Env` slice (such as `[]string{}` for an empty environment) to isolate host initialization commands. |
| `pkg/host/docker` | Never reads `DOCKER_HOST` or `os.Environ()` (`UpRequest.LocalEnv` defaults to empty; pulls are anonymous when `Options.RegistryAuth` is `nil`). | Supply `dockerclient.Client`, `Options.RegistryAuth`, `UpRequest.LocalEnv`, and `UpRequest.RemoteUserUIDUpdate`. |
| `pkg/host/dockercompose` | `Up` uses `UpRequest.LocalEnv` and `Options.RegistryAuth`. However, `Host.Inspect`, `Host.InspectPrimary`, `Host.Stop`, and `Host.Remove` fall back to copying `os.Environ()` via `projectForWorkspace` when no labeled container exists and they re-read `devcontainer.json` to discover `COMPOSE_FILE` / `COMPOSE_PROJECT_NAME`. | Use `RemoveProject` / `StopByName` when you already know the project name, or isolate the process environment before workspace-based fallback lookups and teardown. |
| `pkg/projection/kubernetes` | In `Project` (`runArgs -e KEY` with no `=VALUE`), a `nil` `ProjectRequest.LocalEnv` falls back to `os.LookupEnv(KEY)`. | Pass a non-nil empty map (`LocalEnv: map[string]string{}`) to disable host environment inheritance for bare `runArgs` keys. |
| `pkg/workspace` | Reads host `GIT_*` (`GIT_CONFIG_SYSTEM`, `GIT_CONFIG_GLOBAL`, `GIT_CEILING_DIRECTORIES`, `GIT_DIR`, `GIT_WORK_TREE`, etc.), `XDG_CONFIG_HOME`, and `HOME` from the process environment during native Git discovery. | Disable Git-root discovery with `Options.MountGitRoot: false`, or control the process environment when calling `workspace.Resolve`. |
| `pkg/oci` | `NewClient()` initializes `Auth` with `registryauth.FromEnvironment()`, reading Docker client configuration (`DOCKER_AUTH_CONFIG`, `DOCKER_CONFIG`, `~/.docker`) by default. | Use `WithAuth` or construct `&oci.Client{Auth: ...}` (`nil` for anonymous access, or `registryauth.Static{}`) to isolate registry credentials. |
| `pkg/features` (`Publish`) & `registryauth.Collections` | `Publish` falls back to `oci.NewClient()` when passed a `nil` `*oci.Client`. `registryauth.Collections` reads `DEVCONTAINERS_OCI_AUTH`, `GITHUB_TOKEN`, and `GITHUB_HOST` by design. | Pass an explicit `*oci.Client` to `Publish`, and use another credential source than `Collections` to leave those variables unread. |
| `pkg/features` (`ResolveDependencies`, `Upgrade`) | Both `ResolveDependencies` and `Upgrade` always substitute `${localEnv:...}` from `os.Environ()`. `ResolveDependencies` falls back to `oci.NewClient()` when passed a `nil` `*oci.Client`; `Upgrade` takes no `*oci.Client` argument and reads registry credentials through `Resolver.OCI` (which defaults to `oci.NewClient()`). | No explicit env-map override exists today for `${localEnv:...}` substitution in `ResolveDependencies` or `Upgrade`. For registry credentials, pass an explicit `*oci.Client` to `ResolveDependencies` and set `Resolver.OCI` on the `*features.Resolver` used for `Upgrade`. |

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
