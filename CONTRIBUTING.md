---
relationships:
  references: [taskfile, AGENTS]
---

# Contributing

Propose a focused change through a pull request. Discuss changes to supported
commands or upstream compatibility before implementation. Use a conventional
commit title and explain the resulting behavior and validation.

Use the repository devcontainer for Go, Docker, Task, Intentional, Actionlint,
and Lefthook. Run `task check` before review. Docker integration checks require
a working Docker daemon; Kubernetes validation uses kubeconform without a cluster.
Hosted test and Docker runners permit unprivileged user namespace mounts so
that workspace tests can hide `/proc` in their own namespaces. The CI setting
applies only to disposable runners.
Optional upstream fixture tests run when the reference submodules are initialized.
The Git account-lookup test builds a C fixture and runs when a C compiler is installed.
`task test` also runs the workspace tests with the `gitthreadcwd` tag, which
uses the macOS lookup of relative Git config file names on Linux.
`task parity` compares `dcb` with the upstream CLI; see the
[parity harness](test/parity/README.md). Report a parity change in the pull request.
`task parity:authoring` does so for the Feature authoring commands.
`task docs:generate` regenerates the CLI, configuration, and Go library reference pages in `docs/user/`. `task docs:captures` regenerates the terminal recordings and screenshots in `docs/user/assets/` from `docs/demo/*.tape` with VHS (`getting-started.gif`, `up-exec-down.png`, and `install.png`). `task docs:check` checks public Markdown, generated reference freshness, published links, `docs/user/docs.yml` asset/navigation coverage, downloadable examples, and the Go library tutorial build. `DESIGN.md` describes the logo, favicon, and social image, and `task docs:social` renders the social image.
The docs publish to wyrd.foo through the `Publish docs` workflow, which calls
the wyrd.foo `publish-docs` workflow, pinned to a commit SHA. It runs
after a successful `Release` run for a release tag, on a `dcb-docs@X.Y.Z`
record, and on a manual run with a `ref`. A push to `main` does not publish.
The `dcb-docs` unit is tag-only and has no GitHub Release. Keep `version` and
`docs-version` in `docs/user/docs.yml` as Intentional writes them.
Task lists the individual checks, tool installation, and reference setup verbs.

CLI Docker tests run in name shards from `scripts/cli-integration-shards.tsv`.
Use `task integration:cli` for all shards or `task integration:cli -- users` for
one shard. The Docker, build, and host integration routes run every CLI shard.
CI uses the same Docker route. Each shard has the shared 20-minute Go test
budget. Add each new Docker test to exactly one shard; `task test` checks coverage.
The test bodies stay in `cmd/dcb` so that test additions need no package move.

Add a regression test for behavior changes. Keep reference submodules unchanged.
The project uses Intentional for release notes; retain one initial-release intent
until the first release. After that, include an intent for user-facing changes.

The owning organization's community health policies apply, including its code of
conduct, support guidance, and private security reporting policy.

See [release operations](docs/runbooks/releasing.md) for publication retries
and recovery from existing GitHub release assets.
