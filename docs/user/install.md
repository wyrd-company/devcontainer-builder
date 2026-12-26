---
title: Install dcb
product: dcbuild
order: 2
install: true
---

`dcb` is a single static binary for Linux and macOS on `amd64` and `arm64`. Container operations require a reachable Docker Engine through `DOCKER_HOST` or the default local socket; the `docker` CLI is not needed. See [Overview](overview.md#requirements).

## Homebrew

On macOS and Linux:

```sh
brew install wyrd-company/tools/dcb
```

## npm

The npm package installs the release binary for the current platform and requires Node.js 18 or later:

```sh
npm install --global @wyrd-company/dcb
```

Run it once without a global install:

```sh
npx @wyrd-company/dcb --help
```

The binary comes from a platform package installed as an optional dependency. Do not disable optional dependencies when installing this package.

## APT

On Debian and Ubuntu:

```sh
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL https://repo.wyrd.foo/pubkey.gpg | sudo tee /etc/apt/keyrings/wyrd-company.gpg >/dev/null
echo "deb [signed-by=/etc/apt/keyrings/wyrd-company.gpg] https://repo.wyrd.foo/apt stable main" | sudo tee /etc/apt/sources.list.d/wyrd-company.list >/dev/null
sudo apt update
sudo apt install dcb
```

## RPM

On Fedora and RHEL:

```sh
sudo curl -fsSL https://repo.wyrd.foo/wyrd.repo -o /etc/yum.repos.d/wyrd.repo
sudo dnf install dcb
```

## Arch User Repository

```sh
paru -S dcb-bin
```

DEB, RPM, and AUR packages install `/usr/bin/dcb`.

## Release archive

Each [GitHub release](https://github.com/wyrd-company/devcontainer-builder/releases) publishes `dcb_<version>_<linux|darwin>_<x86_64|aarch64>.tar.gz` archives and `checksums.txt`. Each archive holds the binary, the license, and the README. Replace `<version>` and the platform suffix with the archive you downloaded:

```sh
sha256sum --check --ignore-missing checksums.txt
tar -xzf dcb_<version>_linux_x86_64.tar.gz dcb
sudo install -m 0755 dcb /usr/local/bin/dcb
```

## From source

With Go 1.27 or later installed:

```sh
go install github.com/wyrd-company/devcontainer-builder/cmd/dcb@latest
```

A binary built from source reports `dev` from `dcb version`. Release builds report the release version.

## Verify the installation

Run `dcb version`:

```sh
dcb version
```

```json
{"outcome":"success","version":"0.4.0"}
```

![Terminal screenshot showing dcb version returning a JSON success result and dcb --help listing commands.](assets/install.png)

`dcb version` prints a single JSON result line with `"outcome":"success"` and the installed version string, and `dcb --help` lists every available command. Next, walk through your first dev container in [Getting started](getting-started.md).
