---
title: Install dotfiles on container startup
product: dcbuild
order: 7
---

Use these steps to clone and install a personal dotfiles repository inside a dev container after `postCreateCommand` and before `postStartCommand`. Look up flag types and defaults in [Command line](command-line.md).

![Terminal recording showing dcb up --dotfiles-repository installing a dotfiles repository inside the container, verifying the installed file with dcb exec, and removing the container with dcb down.](assets/dotfiles.gif)

In this recording we pass a dotfiles repository and install script to `dcb up`, verify that the script ran inside the container with `dcb exec`, and clean up with `dcb down`.

## Install dotfiles with `dcb up`

Pass `--dotfiles-repository` (and optionally `--dotfiles-install-command` and `--dotfiles-target-path`) on `up`, `run-user-commands`, or `set-up`:

```sh
dcb up --workspace-folder . \
  --dotfiles-repository https://example.com/example-owner/dotfiles.git \
  --dotfiles-install-command install.sh
```

- A shorthand repository such as `example-owner/dotfiles` (no `:` and not starting with `/`, `./`, or `../`) resolves to GitHub.
- Without `--dotfiles-install-command`, `dcb` runs the first existing script among `install.sh`, `install`, `bootstrap.sh`, `bootstrap`, `script/bootstrap`, `setup.sh`, `setup`, and `script/setup`, or symlinks top-level dotfiles into the home folder.
- `--dotfiles-target-path` defaults to `~/dotfiles` (an existing target directory is reused without cloning).
- The container must have `git`. `dcb` clones into a temporary sibling directory, moves it atomically into place, and writes its completion marker only after install succeeds (failed installs warn on stderr and retry on the next `up`).

![Terminal screenshot showing dcb up installing dotfiles from a repository, dcb exec confirming the installed file in the home directory, and dcb down removing the container.](assets/dotfiles.png)

In the capture above, `dcb up` clones the dotfiles repository and runs `install.sh`, `dcb exec` confirms the installed file exists under the remote user's home directory, and `dcb down` removes the container.

## Verify the installation and clean up

Check that your dotfiles target directory and installed files exist inside the container, then remove the container:

```sh
dcb exec --workspace-folder . -- sh -c 'ls -la ~/dotfiles'
dcb down --workspace-folder .
```

`dcb exec` lists the cloned dotfiles directory and exits `0`, and `dcb down` prints `{"outcome":"success"}`.
