---
relationships:
  references: [version, release, build, smoke, abandon, publish-docs, tag-go-module, config]
---

# Release publication

Releases run on Intentional Release's `release-chain` workflows (`version.yml`, `release.yml`, `build.yml`, `smoke.yml`, `publish-*.yml`, and `abandon.yml`).

## Automatic cuts (`version.yml`)

After `CI` succeeds on a push to `main` (or when `release.yml` / `abandon.yml` dispatches `version.yml` on `main`), `version.yml` checks for pending intents in `.intentional/intents/`. When intents are pending and no release is in flight, `version.yml` applies the intents directly on `main`, checks release hooks with `hooks.sh`, atomically pushes the version commit, annotated release tags (`{version}` for `dcb` and `dcb-docs@{version}` for `dcb-docs`), and the `intentional-release/in-flight` mark, then dispatches `release.yml` at the first unit's primary tag.

While `intentional-release/in-flight` exists, `version.yml` cuts nothing and leaves pending intents for the next release.

## Build, smoke, and publish (`release.yml`)

Each `Release` run executes at the release tag so every called workflow comes from the tagged commit:

1. **Claim (`claim`):** claims the in-flight release so only one run publishes it.
2. **Build and stage (`build.yml`):** verifies the release record with `intentional verify`, builds Linux (`x86_64`, `arm64`) and macOS (`x86_64`, `arm64`) archives plus Linux `.deb`/`.rpm` packages via `.github/actions/build-release`, collects `SHA256SUMS`, renders `Formula/dcbuild.rb` via `.github/actions/homebrew-formula`, packs all five npm tarballs via `.github/actions/build-npm`, stages all files on a draft GitHub Release, and attests build provenance.
3. **Smoke tests (`smoke.yml`):** downloads the staged files, verifies every SHA-256 digest against `build.yml`'s output, and smoke-tests each target (`github-release` archives, `npm` via local Verdaccio with npm and pnpm, `homebrew` from a local tap, and `linux-packages` on clean Debian/Fedora containers plus a dry-run of the `repo.wyrd.foo` submit action).
4. **Publish:** publishes the GitHub Release (`publish-github-release.yml`) and npm packages via OIDC trusted publishing (`publish-npm.yml`), then publishes the Homebrew formula (`publish-homebrew.yml`) and Linux packages (`publish-linux-packages.yml`).
5. **Release hooks:** after `publish-github-release` succeeds, `tag-go-module.yml` creates and pushes the annotated `v<version>` Go module alias tag pointing to the release commit. After all package targets succeed, `publish-docs.yml` publishes the product page (`dcb`) and/or documentation (`dcb-docs`) to `wyrd.foo`.
6. **Docs-only releases:** when a release carries only `dcb-docs`, `release.yml` skips the binary builds and all package targets, runs `publish-docs.yml` with `dcb-docs@<version>`, and `publish-notes` publishes a GitHub Release with the release notes (`--latest=false`, keeping GitHub's Latest release on `dcb`).
7. **End (`end`):** clears `intentional-release/in-flight` and the claim ref, then dispatches `version.yml` on `main` to pick up any intents that landed while the release was in flight.

## Retry a failed release

If a smoke test, publisher, or hook fails, open the failed `Release` workflow run and select **Re-run failed jobs**. Only the failed jobs and the jobs that depend on them run again, reusing the staged files on the draft GitHub Release and their verified SHA-256 digests without rebuilding.

If a release failed only in documentation publication, you can also republish docs manually for any tag or commit:

```sh
gh workflow run publish-docs.yml --ref main -f ref=1.2.3
```

## Abandon an in-flight release

If an in-flight release cannot be retried (for example, a build or packaging defect requires a new commit and version), abandon it on `main` using any version tag of that release:

```sh
gh workflow run abandon.yml --ref main -f release=1.2.3
```

`abandon.yml` deletes the `intentional-release/in-flight` branch and the release's claim ref, then dispatches `version.yml` on `main` so the next release can cut once the fix and a new intent land.
