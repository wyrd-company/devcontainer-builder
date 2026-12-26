---
title: Go library tutorial
product: dcbuild
order: 19
---

In this tutorial we write a small Go program that uses `pkg/spec`, `pkg/workspace`, and `pkg/host/docker` to load the same synthetic `devcontainer.json` workspace from [Getting started](getting-started.md), bring up the container through the Docker Engine API, execute a command inside it to verify the user, workspace path, and lifecycle marker, and remove the container. It takes about five minutes.

Before we start, make sure you have Go 1.27 or later installed, a reachable Docker Engine, and the `dcbuild-demo` workspace from [Getting started](getting-started.md) containing `.devcontainer/devcontainer.json` ([minimal-devcontainer.json](examples/minimal-devcontainer.json)).

## Initialize a Go module

Start from the parent directory that holds `dcbuild-demo` (if you are still inside `dcbuild-demo`, run `cd ..` first), then create a sibling Go module:

```sh
mkdir dcbuild-embed-demo && cd dcbuild-embed-demo
go mod init example.com/dcbuild-embed-demo
```

## Load the configuration, start the container, exec, and clean up

Now we write `main.go`. It loads `.devcontainer/devcontainer.json` with [`spec.LoadFromWorkspace`](go-library.md#pkgspec), resolves the container workspace path with [`workspace.Resolve`](go-library.md#pkgworkspace), starts the container with [`docker.Host.Up`](go-library.md#pkghostdocker), runs a command with [`docker.Host.Exec`](go-library.md#pkghostdocker), and removes the container with [`docker.Host.Remove`](go-library.md#pkghostdocker):

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	dockerclient "github.com/docker/docker/client"
	"github.com/wyrd-company/devcontainer-builder/pkg/host/docker"
	"github.com/wyrd-company/devcontainer-builder/pkg/spec"
	"github.com/wyrd-company/devcontainer-builder/pkg/workspace"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatalf("usage: %s <workspace-folder>", os.Args[0])
	}
	if err := run(os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func run(workspaceDir string) error {
	absWorkspace, err := filepath.Abs(workspaceDir)
	if err != nil {
		return err
	}

	ctx := context.Background()
	dc, err := spec.LoadFromWorkspace(absWorkspace)
	if err != nil {
		return err
	}
	if err := dc.ValidateSource(); err != nil {
		return err
	}

	placement, err := workspace.Resolve(absWorkspace, dc.WorkspaceFolder != "", dc.DeclaresWorkspaceMount(), workspace.Options{
		MountGitRoot: true,
		Platform:     runtime.GOOS,
	})
	if err != nil {
		return err
	}

	cli, err := dockerclient.NewClientWithOpts(dockerclient.FromEnv, dockerclient.WithAPIVersionNegotiation())
	if err != nil {
		return err
	}
	defer cli.Close()

	host := docker.New(cli, docker.Options{})
	upRes, err := host.Up(ctx, docker.UpRequest{
		Spec:               dc,
		SpecPath:           dc.Path,
		LocalWorkspace:     absWorkspace,
		ContainerWorkspace: placement.WorkspaceFolder,
		Image:              dc.BaseImage(),
		LocalEnv:           map[string]string{},
	})
	if err != nil {
		return err
	}
	defer func() {
		if rmErr := host.Remove(ctx, absWorkspace); rmErr != nil {
			log.Printf("cleanup failed: %v", rmErr)
		}
	}()

	fmt.Printf("container=%s created=%t phases=%v\n", upRes.ContainerID[:12], upRes.CreatedThisCall, upRes.PhasesRun)

	execRes, err := host.Exec(ctx, docker.ExecRequest{
		ContainerID: upRes.ContainerID,
		Cmd:         []string{"sh", "-c", "whoami && pwd && cat /tmp/dcbuild-ready"},
		User:        dc.RemoteUser,
		WorkDir:     placement.WorkspaceFolder,
	})
	if err != nil {
		return err
	}
	fmt.Printf("exit=%d\n%s", execRes.ExitCode, string(execRes.Stdout))
	return nil
}
```

Passing an empty `LocalEnv` map keeps host environment variables out of variable substitution; passing `nil` writers in `ExecRequest` captures stdout and stderr into `execRes.Stdout` and `execRes.Stderr`. See [Build, host, and projection architecture](build-and-host-architecture.md) for how client and environment boundaries work across `dcbuild`'s Go packages.

## Resolve dependencies and run the program

Now we record `github.com/wyrd-company/devcontainer-builder` and its transitive dependencies in `go.mod` and `go.sum`:

```sh
go get github.com/wyrd-company/devcontainer-builder@latest
go mod tidy
```

Now we run our program against the sibling `dcbuild-demo` workspace:

```sh
go run . ../dcbuild-demo
```

We see the created container's short ID, the executed `postCreateCommand` lifecycle phase, exit code `0`, and the verified user, workspace path, and lifecycle marker output, after which `defer host.Remove` cleans up the container:

```text
container=3f1c8a9b2d0e created=true phases=[postCreateCommand]
exit=0
vscode
/workspaces/dcbuild-demo
ready
```

## Where to go next

- Configure `pkg/builder`, `pkg/registryauth`, `pkg/host/dockercompose`, and `pkg/projection/kubernetes` in [Embed hosts, registry credentials, and tooling](embed-hosts-and-registry-auth.md).
- Understand BuildKit LLB layering, metadata merging, and host/Kubernetes projection in [Build, host, and projection architecture](build-and-host-architecture.md).
- Look up every exported package, struct, field, function, and method in [Go libraries](go-library.md).
