---
title: Git workspace discovery and process credentials
product: dcbuild
order: 16
---

When `--mount-workspace-git-root` is enabled (the default in single-container mode), `dcbuild` locates the workspace's Git working tree directly from the filesystem and Git configuration files without running the `git` command. Doing discovery natively keeps `dcbuild` self-contained and lets Go library callers run it without spawning subprocesses, while introducing a small set of deliberate differences from the upstream Dev Container CLI.

## Why `dcbuild` follows the latest stable Git behavior

The upstream Dev Container CLI invokes whichever `git` binary is installed on the host. Different Git releases can interpret the same configuration or path differently—for example, Git 2.32 opens `GIT_CONFIG_SYSTEM` as given so `link/../system.cfg` resolves through `link`, whereas newer Git releases normalize `.` and `..` path components before touching the filesystem.

Rather than probing the installed `git` version or supporting every historical release quirk, `dcbuild` targets one compatibility posture: the latest stable Git release, with repository-extension rules matching Git 2.55 built without Rust. When your host has an older `git` installed, the upstream CLI and `dcbuild` can occasionally choose different workspace roots for edge-case configurations.

## Why `--git-prefix` is explicit

A Git configuration file can include another file with an `include.path` starting with `%(prefix)/` followed by a relative path. Git expands `%(prefix)/` using the build prefix compiled into the `git` binary itself (for example `/usr` for `/usr/bin/git` or `/opt/homebrew/opt/git` for Homebrew). Because no standard file or environment variable records that prefix and one machine can have multiple Git builds with different prefixes, guessing a compiled-in prefix or deriving it from `PATH` would silently point at the wrong directory.

Instead, `dcbuild` exposes `--git-prefix` on the CLI (and `Options.GitPrefix` in `pkg/workspace`):

- **With `--git-prefix`:** `dcbuild` expands `%(prefix)/` relative includes beneath the given prefix, matching Git. A relative `--git-prefix` starts at the command's current working directory; a relative `Options.GitPrefix` in Go starts at the including file's folder (command-line includes have no including file, so relative expanded paths are rejected).
- **Without `--git-prefix`:** `dcbuild` skips `%(prefix)/` relative includes as if the target file were missing. This matches Git in the common case where no file exists there, and differs only when a file exists under the host Git's prefix and Git would reject it (causing the upstream CLI to fall back to mounting the workspace folder alone while `dcbuild` mounts the Git root).
- `--git-prefix` applies only to `include.path` entries; it does not select a compiled-in system config file such as `/etc/gitconfig` or expand `%(prefix)/` in other configuration keys.

## Summary of differences from the upstream CLI

| `dcbuild` | Upstream CLI |
| --- | --- |
| Reads Git files with the credentials of its own process. See [Process credentials](#process-credentials). | Spawns `git`, which can execute with different credentials. |
| Follows the latest stable Git release rules and Git 2.55 (non-Rust) repository extension checks regardless of host `git`. | Runs the installed host `git`, whose version and build decide accepted formats. |
| Linux static release builds look up `~name/` accounts in `/etc/passwd` only, skipping unknown accounts as missing files. Builds with cgo and macOS builds query host account services. | Runs `git`, which queries every host account service (such as LDAP or systemd) and rejects unknown account names, falling back to the workspace folder. |
| Expands `%(prefix)/` relative `include.path` values only when `--git-prefix` (or `Options.GitPrefix`) is set; otherwise treats them as missing. | Runs `git`, which expands `%(prefix)/` against its compiled build prefix and has no `--git-prefix` flag. |

## How native Git discovery works

### Configuration files and includes

1. **System and global config:** `dcbuild` reads `GIT_CONFIG_SYSTEM` unless `GIT_CONFIG_NOSYSTEM` is true (a non-boolean `GIT_CONFIG_NOSYSTEM` yields no Git root). Path components `.` and `..` in `GIT_CONFIG_SYSTEM` are normalized lexically before opening, matching modern Git. Without `GIT_CONFIG_SYSTEM`, `dcbuild` does not read a compiled-in `/etc/gitconfig`. Next it reads `GIT_CONFIG_GLOBAL`, or else `$XDG_CONFIG_HOME/git/config` (falling back to `$HOME/.config/git/config` when `XDG_CONFIG_HOME` is empty or unset) followed by `$HOME/.gitconfig`. Relative paths start at the workspace folder.
2. **Post-setup re-read and environment config:** After finding a repository, `dcbuild` re-reads system, global, repository (`config`, plus `config.worktree` when `extensions.worktreeConfig` is enabled), and environment command-line config (`GIT_CONFIG_COUNT` / `GIT_CONFIG_KEY_<i>` / `GIT_CONFIG_VALUE_<i>` pairs and `GIT_CONFIG_PARAMETERS` supporting both `'key=value'` and `'key'='value'`). Relative paths during the post-setup read start at the resolved working tree (or the workspace folder if outside it).
3. **Streams and includes:** Special files such as FIFOs are read as streams until EOF (waiting for a writer with no timeout, as Git does). Both reads follow `include.path` up to 10 nested levels: relative paths resolve from the including file's folder, `~/` from `HOME`, `~name/` from account lookup, `%(prefix)/` + absolute path directly, and `%(prefix)/` + relative path from `--git-prefix`. Command-line includes must expand to an absolute path. Missing included files are skipped; syntax errors, directories, unreadable files, empty includes, unexpandable `~`, or >10 nested includes yield no Git root.
4. **Boolean validation:** After the full read completes, invalid boolean values in `core.ignorecase`, `core.filemode`, `core.symlinks`, `core.trustctime`, `core.quotepath`, `core.ignorestat`, `core.sparseCheckout`, `core.sparseCheckoutCone`, `core.protectHFS`, `core.protectNTFS`, `core.precomposeUnicode`, `core.fsyncObjectFiles`, `core.safecrlf` (also accepts `warn`), `core.autocrlf` (also accepts `input`), `core.lockfilePid`, `sparse.expectFilesOutsideOfPatterns`, `pager.color`, `color.pager`, `user.useConfigOnly`, `advice.detachedHead`, or `advice.statusHints` yield no Git root even if a later entry is valid. Keys without values are `true`; empty values are `false`. `includeIf` conditions are not evaluated.

### Parent walk, gitfiles, and repository admission

Discovery walks physical parent folders after resolving symlinks in the workspace path, while preserving the workspace path's logical spelling for the resulting Git root.

- **`GIT_CEILING_DIRECTORIES` and filesystem boundaries:** Parent walking stops before any listed absolute ceiling directory (symlinks in entries are resolved until an empty path-list entry disables symlink resolution for later entries; a ceiling equal to the starting folder does not stop discovery) and stops when crossing to a different filesystem device unless `GIT_DISCOVERY_ACROSS_FILESYSTEM` is true.
- **`.git` entries and gitfiles:** Missing `.git` entries (including broken symlinks) allow parent walking to continue; other `stat` errors such as symlink loops or unreadable parents yield no Git root. A non-directory `.git` must be a gitfile (`gitdir: <path>`, at most 1 MiB, trimming only trailing CR/LF). Relative gitfile targets resolve from the gitfile's directory.
- **Repository admission:** A candidate administrative directory must contain a valid `HEAD` (starting with `ref: refs/` or a 40-hex object ID within the first 255 bytes, or a symlink pointing to `refs/...`) and executable access on `objects` (or `GIT_OBJECT_DIRECTORY`) and `refs` in the common directory (resolved via `GIT_COMMON_DIR` or a `commondir` pointer). If the workspace sits inside a bare repository or `.git` folder, the workspace folder itself becomes the Git root (`safe.bareRepository` is not read).
- **Explicit `GIT_DIR` and `GIT_WORK_TREE`:** A valid `GIT_DIR` selects the repository without parent walking; an empty or invalid `GIT_DIR` yields no Git root. `GIT_WORK_TREE` overrides the working tree (relative to the workspace folder; trailing whitespace trimmed for outside-tree overrides).

### Repository format and extensions

The repository format check reads the common `config` (and `config.worktree` when `extensions.worktreeConfig` is set) without following includes, validating `core.repositoryformatversion` (`0` or `1`, parsed using C23 integer rules with optional `k`/`m`/`g` units), `core.bare`, `core.worktree`, `extensions.worktreeConfig`, `extensions.preciousObjects`, `extensions.partialClone`, `extensions.objectFormat` (`sha1` or `sha256`), `extensions.compatObjectFormat` (`sha1` or `sha256`, rejected at version 1 or if duplicated), `extensions.refStorage` (`files` or `reftable`, optionally with `://` payload), `extensions.relativeWorktrees`, and `extensions.submodulePathConfig`. Unknown extensions fail at version 1; `extensions.noop-v1` and version-1 extensions fail at version 0.

When `core.bare` is true (ignored for linked worktrees and `GIT_COMMON_DIR`), the workspace folder is used as the Git root. Otherwise `core.worktree` (when `GIT_WORK_TREE` is unset) selects the working tree relative to the repository folder; on Linux, path resolution handles deep paths via `/proc`, unshared working-folder threads, or component-by-component lookup when seccomp blocks `unshare`.

## Process credentials

`dcbuild` and its Go packages read workspace, configuration, and Git files using the credentials the calling process holds at the moment of each read: its user, groups, and (on Linux) capabilities. They never elevate or modify process credentials.

Because the upstream Dev Container CLI spawns an external `git` executable, starting `git` can alter effective credentials in ways `dcbuild` does not replicate:

- A `root` process that cleared its effective capabilities can regain them in `git` unless `SECBIT_NOROOT` is set.
- With `SECBIT_NOROOT`, `git` started by `root` inherits only the process's ambient capabilities.
- File capabilities, set-user-ID/set-group-ID bits on `git`, or a security module domain transition on `exec` also change `git`'s credentials.

When running from a normal interactive shell where neither `dcbuild` nor `git` carries special file capabilities, setuid/setgid bits, or security domain transitions, process credentials cause no difference between `dcbuild` and the upstream CLI.
