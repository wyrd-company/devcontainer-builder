---
title: Install dcbuild
product: dcbuild
order: 2
install: true
---

`dcbuild` is a single static binary for Linux and macOS on `amd64` and `arm64`. Container operations require a reachable Docker Engine through `DOCKER_HOST` or the default local socket; the `docker` CLI is not needed. See [Overview](overview.md#requirements).

## Homebrew

On macOS and Linux:

```sh
brew install wyrd-company/tools/dcbuild
```

## npm

The npm package installs the release binary for the current platform and requires Node.js 18 or later:

```sh
npm install --global @wyrd-company/dcbuild
```

Run it once without a global install:

```sh
npx @wyrd-company/dcbuild --help
```

The binary comes from a platform package installed as an optional dependency. Do not disable optional dependencies when installing this package.

## APT

On Debian and Ubuntu:

```sh
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL https://repo.wyrd.foo/pubkey.gpg | sudo tee /etc/apt/keyrings/wyrd-company.gpg >/dev/null
echo "deb [signed-by=/etc/apt/keyrings/wyrd-company.gpg] https://repo.wyrd.foo/apt stable main" | sudo tee /etc/apt/sources.list.d/wyrd-company.list >/dev/null
sudo apt update
sudo apt install dcbuild
```

## RPM

On Fedora and RHEL:

```sh
sudo curl -fsSL https://repo.wyrd.foo/wyrd.repo -o /etc/yum.repos.d/wyrd.repo
sudo dnf install dcbuild
```

## Arch User Repository

```sh
paru -S dcbuild-bin
```

DEB, RPM, and AUR packages install `/usr/bin/dcbuild`.

## Release archive

Each [GitHub release](https://github.com/wyrd-company/devcontainer-builder/releases) publishes `dcbuild_<version>_<linux|darwin>_<x86_64|aarch64>.tar.gz` archives and `SHA256SUMS` (releases through `0.5.0` published `checksums.txt`). Each archive holds the binary, the license, and the README. Replace `<version>` and the platform suffix with the archive you downloaded:

```sh
sha256sum --check --ignore-missing SHA256SUMS
tar -xzf dcbuild_<version>_linux_x86_64.tar.gz dcbuild
sudo install -m 0755 dcbuild /usr/local/bin/dcbuild
```

## From source

With Go 1.27 or later installed:

```sh
go install github.com/wyrd-company/devcontainer-builder/cmd/dcbuild@latest
```

A binary built from source reports `dev` from `dcbuild version`. Release builds report the release version.

## Upgrade from `dcb`

Run the command for the installer you used. APT and DNF remove the old package as part of installing `dcbuild`. The new command can reuse and remove the containers and Compose projects you already created.

| Installer | Upgrade command |
| --- | --- |
| Homebrew | `brew uninstall wyrd-company/tools/dcb && brew install wyrd-company/tools/dcbuild` |
| npm | `npm uninstall --global @wyrd-company/dcb && npm install --global @wyrd-company/dcbuild` |
| APT | `sudo apt update && sudo apt install dcbuild` |
| DNF | `sudo dnf install dcbuild` |
| AUR | `paru -R dcb-bin && paru -S dcbuild-bin` |
| Release archive | `sudo install -m 0755 dcbuild /usr/local/bin/dcbuild && sudo rm -f /usr/local/bin/dcb` |
| Go | `go install github.com/wyrd-company/devcontainer-builder/cmd/dcbuild@latest && rm -f "$HOME/go/bin/dcb"` |

For the archive command, verify and extract the new binary first as shown above. The Go command assumes the old binary was installed in the default Go bin directory, `$HOME/go/bin`.

If you installed the bundled agent skill, use the same skills directory to install the new skill and remove the old one. Replace `.agents/skills` with the directory you used.

```sh
dcbuild skills install --dir .agents/skills && rm -r -- .agents/skills/dcb
```

The default image is now named `dcbuild-<hash>:latest`, so you can remove the old `dcb-<hash>:latest` image with `docker image rm` once you no longer need it.

## Verify the installation

Run `dcbuild version`:

```sh
dcbuild version
```

```json
{"outcome":"success","version":"0.5.0"}
```

![Terminal screenshot showing dcbuild version returning a JSON success result and dcbuild --help listing commands.](assets/install.png)

`dcbuild version` prints a single JSON result line with `"outcome":"success"` and the installed version string, and `dcbuild --help` lists every available command. Next, walk through your first dev container in [Getting started](getting-started.md).
