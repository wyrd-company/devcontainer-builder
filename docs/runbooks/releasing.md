---
relationships:
  references: [release, recover-release, channels, receipts, recovery, config]
---

# Release publication

Intentional creates the release records from the reviewed release plan. The
bare code tag starts the Release workflow. The Go alias identifies the same
commit and does not start another build.

## Build and publish

Release, Release checks and Recover release publication use GitHub-hosted `ubuntu-latest` runners. `actions/setup-node` v7 requires a runner at version `2.327.1` or newer. The action installs Node.js 26 for the workflow steps.

The compatibility job proves the package-publisher contract. The build job
builds, stages and verifies all outputs, then retains all publication-ready
archives, packages, npm tarballs and metadata for 90 days. It also retains
the separate package handoff manifest.

The publication job downloads those exact bytes. A failed publication job can
be rerun with **Re-run failed jobs**. The successful build and compatibility
jobs do not run again. Publication verifies existing versions and refuses to
replace different bytes.

The publication steps in Release and Recover release publication pass the `NPM_TOKEN` secret as `NODE_AUTH_TOKEN` for npm's registry requests. Recovery packs local directories with npm's user config disabled before the publication step.

npm publication preflights every package, publishes missing native packages
and the launcher, then checks registry visibility. Missing metadata is polled
for up to ten minutes. A different integrity or an authorization failure stops
immediately. The job logs npm acceptance separately from byte verification.
Accepted identities and their integrities are saved as a workflow artifact,
including when verification fails. A job retry restores those receipts and
verifies accepted packages without another publish request.

When a newer stable version of a package already exists, npm publication uses the `release-<version>` dist-tag for the older version. This keeps the `latest` tag at its current version.

Homebrew runs after npm verification and refuses to replace a newer formula.
Documentation and package-repository submission follow a successful Release
workflow. A docs tag on the code release commit defers to that workflow; a
docs-only tag publishes separately.

## Recover an existing release

Use **Recover release publication** at the original release tag for a final GitHub release whose build outputs are already public. The tagged workflow uses the same package names as the original release.

```sh
gh workflow run recover-release.yml --ref 1.2.3 -f version=1.2.3
```

Recovery downloads the original archives, packages, checksums and manifest.
It checks out the original release tag for packaging metadata and the npm
launcher. The tag, manifest and assets must agree. It repacks npm tarballs
and renders Homebrew from the original binaries; it does not compile, move
release tags or replace GitHub assets. Already published npm bytes must match.

The tag publisher attaches npm provenance from the release commit. Recovery
omits npm provenance for missing packages: its workflow identity names the
tooling commit, while the package sources come from the original release tag.
Existing package attestations remain unchanged.

Recovery uses the same npm visibility checks and saved acceptance receipts.
Rerun its failed job to retain those receipts. A new manual recovery run has
its own receipt artifact. Check the successful run and the public registry,
then verify the installed CLI version and the corrected behavior.

Recovery publishes npm and Homebrew. The original Release workflow remains
the source of the retained downstream handoff. Documentation can also be
published through its manual workflow with the release tag as `ref`.
