---
title: Embed hosts, registry credentials, and tooling
product: dcbuild
order: 20
---

Use these integration recipes to embed `dcbuild`'s Go packages in a service, CLI, or Kubernetes operator. Supply explicit clients, `RegistryAuth`, `LocalEnv`, and writers wherever you want isolation from process environment defaults (see [Build, host, and projection architecture](build-and-host-architecture.md#explicit-inputs-and-process-environment-fallbacks)). Look up full signatures in [Go libraries](go-library.md).

## Validate configurations and build images

Load a configuration with [`spec.Load`](go-library.md#pkgspec) or [`spec.LoadFromWorkspace`](go-library.md#pkgspec), then call [`DevContainer.ValidateSource`](go-library.md#pkgspec) before building or running (`spec.Load` accepts common-only documents for read operations; call `ValidateEnvironment` and `ValidateMounts` when constructing a `DevContainer` in memory).

Build an image with [`pkg/builder`](go-library.md#pkgbuilder):

```go
import "github.com/wyrd-company/devcontainer-builder/pkg/builder"

res, err := builder.New().Build(ctx, builder.Options{
	Workspace: "/path/to/workspace",
	Tags:      []string{"example:dev"},
	Load:      true,
	LocalEnv:  map[string]string{},
})
```

- Set `Options.Docker` to supply an explicit Engine client (otherwise `builder` falls back to `DOCKER_*` via `dockerclient.FromEnv`), and `Options.BuildKitAddress` to target a standalone BuildKit daemon (otherwise empty falls back to `BUILDKIT_HOST`, then the daemon's built-in BuildKit).
- `Options.LocalEnv` supplies `${localEnv:...}` values (a `nil` map supplies an empty environment; `builder` never reads `os.Environ()` for variable substitution). `Options.Substitution` supplies container workspace and identity context.
- Set `Options.Labels` for image labels that take precedence over `build.options --label`, and `Options.BuildArgs` for arguments that apply after `build.args` and `build.options --build-arg`.

## Run Docker and Compose hosts

For single-container workspaces, use [`pkg/host/docker`](go-library.md#pkghostdocker). For Compose workspaces, resolve files with [`dockercompose.ResolveComposeFiles`](go-library.md#pkghostdockercompose) and [`dockercompose.LoadProject`](go-library.md#pkghostdockercompose) (using `LocalEnv` for `COMPOSE_FILE` discovery when `dockerComposeFile` is an empty array), build the primary image with `dockercompose.BuildPrimaryImage`, and run `dockercompose.Host.Up`.

- **Host initialization:** Call [`local.Initialize`](go-library.md#pkghostlocal) explicitly before each `Up` if you want `initializeCommand` to run on the host; host packages do not run it internally. Set `InitializeOptions.Env` to a non-nil slice (such as `[]string{}`) when isolating `initializeCommand`, because a `nil` `Env` inherits the process environment.
- **Create without starting:** Set `NoStart: true` on `docker.UpRequest` or `dockercompose.UpRequest` to create containers without starting them, bind external resources, then call `Up` again with `NoStart: false`.
- **Stream writers and `--umask`:** Supply concurrent-safe `Stdout`/`Stderr` writers in `docker.Options` (nil discards output) and `Options.Stdin` when stdin is attached. When configurations use `runArgs --umask`, provide `docker.Options.NewCreateClient` returning an owned `github.com/moby/moby/client.Client` configured for the same daemon (the host closes each returned client after creation and umask confirmation; omitting it with `--umask` returns an error).
- **Lifecycle secrets:** Pass `RemoteEnv` and `Secrets` on `UpRequest`. `Up` does not store them or mask them in your `Stdout`/`Stderr` writers—mask secret values in your writers if output is displayed or persisted.
- **Project conflict protection:** `dockercompose.Host.Stop` and `Remove` refuse a Compose project containing containers labeled for another workspace.

## Place a workspace without running `git`

Use [`workspace.Resolve`](go-library.md#pkgworkspace) to compute the workspace mount, Git root, and linked worktree common directory mount:

```go
import (
	"runtime"

	"github.com/wyrd-company/devcontainer-builder/pkg/workspace"
)

placement, err := workspace.Resolve("/path/to/workspace/app", false, false, workspace.Options{
	MountGitRoot: true,
	Platform:     runtime.GOOS,
	GitPrefix:    "/usr",
})
```

`Options.GitPrefix` resolves `%(prefix)/` relative `include.path` directives (a relative `Options.GitPrefix` starts at the including file's folder). See [Git workspace discovery and process credentials](git-workspace-discovery.md) for the exact discovery rules.

## Share registry credentials

Create one credential source with [`pkg/registryauth`](go-library.md#pkgregistryauth) and pass it across `pkg/builder`, `pkg/host/docker`, and `pkg/host/dockercompose`:

```go
import (
	"github.com/wyrd-company/devcontainer-builder/pkg/builder"
	"github.com/wyrd-company/devcontainer-builder/pkg/host/docker"
	"github.com/wyrd-company/devcontainer-builder/pkg/host/dockercompose"
	"github.com/wyrd-company/devcontainer-builder/pkg/registryauth"
)

auth := registryauth.FromEnvironment()

_ = docker.New(cli, docker.Options{RegistryAuth: auth})
_ = dockercompose.New(cli, dockercompose.Options{RegistryAuth: auth})
_, _ = builder.New().Build(ctx, builder.Options{RegistryAuth: auth})
```

| Constructor | Reads | Runs credential helpers |
| --- | --- | --- |
| `registryauth.FromEnvironment()`, `registryauth.New(dir)` | `DOCKER_AUTH_CONFIG`, then `config.json` | Yes (`credsStore`, `credHelpers`) |
| `registryauth.NewWithoutHelpers(dir)` | `DOCKER_AUTH_CONFIG`, then `config.json` | No (returns `registryauth.ErrHelpersDisabled` when a helper is configured) |
| `registryauth.Collections{Store: store}` | `DEVCONTAINERS_OCI_AUTH`, then `store`, then `GITHUB_TOKEN` for `ghcr.io` unless `GITHUB_HOST` names a host other than `github.com` | As `store` does |
| `registryauth.Static{"ghcr.io": {...}}` | Caller-provided map only (Docker Hub aliases normalized; absent hosts stay anonymous) | No |

When `builder.Options.RegistryAuth` is `nil`, BuildKit reads the Docker client config and Feature/base-image reads use `Builder.Resolver.OCI`. When `dockercompose.Options.RegistryAuth` provides only `EngineAuth`, service builds use those values and never read the Docker client config.

## Project into Kubernetes

Use [`pkg/projection/kubernetes`](go-library.md#pkgprojectionkubernetes) to translate a single-container (`Project`) or Compose (`ProjectCompose`) configuration into a `*corev1.Pod` and volumes with no API calls, and [`pkg/host/kubernetes`](go-library.md#pkghostkubernetes) to run lifecycle commands over Pod exec:

```go
import "github.com/wyrd-company/devcontainer-builder/pkg/projection/kubernetes"

pj, err := kubernetes.Project(kubernetes.ProjectRequest{
	Spec:           dc,
	SpecPath:       dc.Path,
	LocalWorkspace: "/path/to/workspace",
	Image:          "registry.example.com/team/dev:1.0",
	Name:           "dev",
	Namespace:      "default",
	LocalEnv:       map[string]string{},
})
```

- Pass a non-nil `LocalEnv` map (such as `map[string]string{}`) to disable host environment lookup for bare `runArgs -e KEY` entries.
- For image-source projection with `overrideCommand: false` or unset `runArgs` environment keys, pass the built image's native OCI configuration in `ProjectRequest.ImageConfig` (or `host/kubernetes.UpRequest.ImageConfig`).
- For `ProjectCompose`, pass `ComposeProjectRequest.PrimaryImageConfig` when image command fallback or unset service environment checking is needed, and `ComposeProjectRequest.SidecarImageConfigs` keyed by service name for sidecars.
- Unsupported `runArgs` flags (such as `--rm=true` or enabled `--init`) return errors rather than being silently dropped.

## Call Feature and Template packages directly

[`pkg/features`](go-library.md#pkgfeatures) and [`pkg/templates`](go-library.md#pkgtemplates) expose the offline and OCI registry tooling used by the CLI:

- **Package local Features:** `features.Package(ctx, features.PackageOptions{Target: "./src", OutputDir: "./output"})` writes archives and `devcontainer-collection.json` and returns `*features.Collection`. Set `ForceCleanOutputDir: true` only when you want `Package` to delete an existing output directory before writing.
- **Test local Features:** `features.Test(ctx, features.TestOptions{ProjectFolder: ".", Host: host, Stdout: os.Stdout})` runs the tests of a collection and writes the report to `Stdout`. `Host` is your `features.TestHost`: it starts the container of a generated workspace folder, runs scripts in it, and lists and removes the test containers. When a test fails, the error matches `features.ErrTestsFailed` with `errors.Is`; another error ended the run early.
- **Publish local Features:** `features.Publish(ctx, client, features.PublishOptions{Target: "./src", Registry: "registry.example.com", Namespace: "example/collection"})` pushes the versions that the registry does not have. `Features` in the result holds the tags and digest of each Feature by ID (the zero value for a version that already exists), and `Order` their order. For the credentials that `dcbuild features publish` accepts, set the client's `Auth` to `registryauth.Collections{Store: registryauth.FromEnvironment()}`. An error can leave earlier Features published. `oci.Client.PushArtifact` pushes one manifest with its blobs and tags.
- **Generate READMEs:** `features.GenerateDocumentation(ctx, features.DocumentationOptions{ProjectFolder: "./src", Registry: "ghcr.io", Namespace: "example/collection"})` and `templates.GenerateDocumentation(...)` generate READMEs with optional `DocumentationValue` overrides for deferred JavaScript conversion semantics.
- **Check outdated versions:** `features.ReadVersionConfig(workspace, configPath)` and `features.LoadVersionInfo(ociClient, config)` return an ordered `VersionReport` (`nil` client uses Docker registry credentials; pass an `*oci.Client` for custom HTTP transport).
- **Inspect published Features and Templates:** `features.Info(ociClient, mode, identifier, format)` returns manifest, tag, dependency, or verbose reports (`features.ErrInfoUnavailable` accompanies upstream unavailability output); `templates.Metadata(ociClient, ref)` returns the `dev.containers.metadata` JSON annotation without fetching layers.
- **Resolve dependencies and upgrade lockfiles:** `features.ResolveDependencies(ociClient, workspace)` returns the Mermaid graph and pretty `installOrder` JSON; `features.New().Upgrade(ctx, features.UpgradeOptions{Workspace: folder, DryRun: true})` generates or rewrites the lockfile (`features.ValidateUpgradeOptions` validates paired `Feature` and `TargetVersion`).
