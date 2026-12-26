---
title: Configure workspace mounts, Compose projects, and ID labels
product: dcbuild
order: 9
---

Use these steps to control how `dcbuild` mounts your workspace and Git root, names and isolates Docker Compose projects, and selects containers with `--id-label`. For full flag signatures, see [Command line](command-line.md); for how native Git discovery works without spawning `git`, see [Git workspace discovery and process credentials](git-workspace-discovery.md).

![Terminal recording showing dcbuild read-configuration printing workspace mounts, followed by dcbuild up, dcbuild exec, and dcbuild down selecting the container with --id-label.](assets/workspace-mounts.gif)

In this recording we inspect resolved workspace mounts with `dcbuild read-configuration`, start a container with a custom `--id-label`, run a command in it by label with `dcbuild exec --id-label`, and remove it with `dcbuild down --id-label`.

## Control workspace mounts and extra binds

In single-container mode, `dcbuild up` mounts the workspace's Git working tree root at `/workspaces/<repo>` by default (`--mount-workspace-git-root=true`). Check what `dcbuild` will mount before creating a container:

```sh
dcbuild read-configuration --workspace-folder .
```

Adjust workspace placement with these flags on `up`, `exec`, `read-configuration`, and `run-user-commands`:

- `--mount-workspace-git-root=false`: bind-mounts only the workspace folder instead of the enclosing Git root.
- `--mount-git-worktree-common-dir`: for linked worktrees created with `git worktree add --relative-paths`, also mounts the repository's common Git directory (applies only when Git-root mounting is enabled).
- `--git-prefix <path>`: specifies the host Git build prefix for `%(prefix)/` relative `include.path` directives (relative paths resolve from the current working directory).
- `--workspace-mount-consistency` (`up` only): sets `consistent`, `cached` (default), or `delegated` on macOS and Windows hosts (ignored on Linux).
- `--mount type=<bind|volume>,source=<source>,target=<target>[,external=<true|false>]` (`up` only, repeatable): adds extra mounts (also applied to the primary Compose service; `external=true` marks a Compose named volume as external).

Verify the calculated `workspace.workspaceFolder`, `workspace.workspaceMount`, and `workspace.additionalMountString` fields in `dcbuild read-configuration`'s JSON result.

![Terminal screenshot showing dcbuild read-configuration returning resolved workspace mounts, dcbuild up creating a labeled container, dcbuild exec printing the remote user's home directory when targeting the container by --id-label alone, and dcbuild down removing it.](assets/workspace-mounts.png)

In the capture above, `dcbuild read-configuration` prints the resolved `workspaceFolder` and `workspaceMount`, and `dcbuild up`, `dcbuild exec`, and `dcbuild down` create, target (printing `/home/vscode` because `--id-label` without workspace flags ignores `devcontainer.json`), and remove the container using `--id-label demo.slot=alpha`.

## Name and isolate Docker Compose projects

Place [compose-devcontainer.json](examples/compose-devcontainer.json) as `.devcontainer/devcontainer.json` alongside [compose.yaml](examples/compose.yaml) as `.devcontainer/compose.yaml`.

`dcbuild` determines `composeProjectName` in upstream CLI precedence order:

1. `COMPOSE_PROJECT_NAME` in the host environment.
2. `COMPOSE_PROJECT_NAME` in the workspace's `.env` file.
3. Top-level `name:` in the Compose file (an authored `name: devcontainer` is retained).
4. Otherwise, `<workspace basename>_devcontainer` when the first Compose file lives in `<workspace>/.devcontainer`, or the basename of the first Compose file's directory elsewhere.

Project names are lowercased and retain `-`, `_`, letters, and digits. Workspace-only operations (`down`, `inspect`, `exec`) recover a running or stopped project's captured name from its container labels even if the configuration file was later removed.

Because two workspaces with the same basename can derive the same default project name, `dcbuild up` refuses by default when the target project already holds a container labeled for another workspace. The error lists each conflicting container's name, full ID, and owning `devcontainer.local_folder` on stderr and returns `composeProjectName` and `projectConflicts` in the JSON error result.

To keep two workspaces isolated, set a distinct top-level `name:` in each workspace's `.devcontainer/compose.yaml` (and make sure `COMPOSE_PROJECT_NAME` in the host environment or workspace `.env` is not overriding it):

```yaml
name: sample-alpha
services:
  app:
    image: mcr.microsoft.com/devcontainers/base:alpine
    volumes:
      - ..:/workspaces/app:cached
    command: sleep infinity
```

To opt into upstream reuse behavior on `up`, pass `dcbuild up --allow-project-conflict --workspace-folder .` (this logs a warning and allows containers in the project to be reused or recreated). `dcbuild down` and the Go library's `Stop`/`Remove` always refuse to tear down a project that contains a container labeled for another workspace, even if `--allow-project-conflict` was used on `up`.

> **Named volumes on `dcbuild down`:** Unlike plain `docker compose down`, `dcbuild down` on a Compose workspace deletes the project's named volumes as well as its containers and networks. Back up or bind-mount any data that must survive `dcbuild down`.

## Select containers with `--id-label`

Repeatable `--id-label <name>=<value>` labels derive `${devcontainerId}` in place of `devcontainer.local_folder` and `devcontainer.config_file`. Container selection and teardown rules differ between single-container mode and Docker Compose mode:

### Single-container mode

- `dcbuild up --id-label <name>=<value>` reuses a container carrying every given label, or creates one with exactly those labels and no workspace labels.
- `dcbuild up --remove-existing-container --id-label <name>=<value>` removes only a container carrying every given label (containers with only a subset of the labels are untouched).
- `dcbuild inspect --id-label ...`, `dcbuild exec --id-label ...`, `dcbuild read-configuration --id-label ...`, `dcbuild run-user-commands --id-label ...`, and `dcbuild down --id-label ...` select only a container carrying every given label.

### Docker Compose mode

- `dcbuild up` always selects the primary container by its Compose project and service and reuses it regardless of its labels. `--id-label` values are written only when `up` creates the primary container beside the workspace labels; changing an `--id-label` does not recreate the container.
- When a Compose configuration is loaded (including via default workspace discovery), `dcbuild up --remove-existing-container` and `dcbuild down` remove the workspace's entire Compose project (including its containers, networks, and named volumes) regardless of `--id-label` values—labels do not narrow or widen project removal. The cross-workspace project-conflict refusal still applies.
- When `dcbuild down` is invoked with `--id-label` and **no** `--workspace-folder`, `--config`, or `--override-config`, it reads no configuration from the current directory, selects the container carrying every given label, and—if that container is a Compose primary carrying a workspace ownership label—removes that container's Compose project (failing if no workspace ownership label is present).

In both modes, passing `--id-label` to `inspect`, `exec`, `read-configuration`, `run-user-commands`, or `down` without `--workspace-folder`, `--config`, or `--override-config` selects strictly by label and ignores any `devcontainer.json` in the current directory.
