---
title: Package and document local Features and Templates
product: dcbuild
order: 12
---

Use these steps to package a local Feature or Feature collection into release archives, generate `README.md` documentation for local Features or Templates, and inspect published OCI Template metadata. None of these commands requires a Docker daemon.

![Terminal recording showing dcbuild features package creating collection archives and dcbuild features generate-docs generating Feature README documentation.](assets/package-features.gif)

In this recording we package a local Feature collection with `dcbuild features package` and generate its `README.md` with `dcbuild features generate-docs`.

## Package a local Feature or collection

Point `dcbuild features package` at either a single Feature directory (containing `devcontainer-feature.json`) or a collection directory whose visible child folders each contain `devcontainer-feature.json` and `install.sh`:

```sh
dcbuild features package ./src --output-folder ./packaged
dcbuild features package ./src/sample -o ./packaged -f
```

- Each Feature must declare `id`, `version`, and `name` (unknown properties are retained; nonempty `legacyIds` adds `currentId`).
- `--output-folder` (`-o`) defaults to `./output` and fails if the directory already exists unless `--force-clean-output-folder` (`-f`) is passed.
- Verify that `./packaged` contains `devcontainer-collection.json` and `devcontainer-feature-<id>.tgz` (single Feature) or `devcontainer-feature-<folder>.tgz` (collection) as plain tar archives preserving modes and symlinks, and that stdout prints `"outcome":"success"` with the `features` metadata array.

To test local Features, see [Test local Features](test-features.md). To publish them, see [Publish Features to a registry](publish-features.md); that command takes the source folder and packages it itself.

![Terminal screenshot of dcbuild features package returning collection metadata JSON and dcbuild features generate-docs writing a Feature README.](assets/package-features.png)

In the capture above, `dcbuild features package` outputs the packaged Feature metadata JSON and writes `devcontainer-collection.json` plus `devcontainer-feature-hello.tgz`, and `dcbuild features generate-docs` writes `src/hello/README.md`.

## Generate Feature or Template READMEs

Generate `README.md` files from local `devcontainer-feature.json` or `devcontainer-template.json` metadata and optional `NOTES.md` files:

```sh
dcbuild features generate-docs --project-folder ./src --namespace example/collection
dcbuild templates generate-docs --project-folder ./templates
```

- `--project-folder` (`-p`, default `.`) names the folder containing visible Feature or Template subdirectories (hidden entries and children missing metadata or `id` are skipped; `src` is not appended automatically).
- `features generate-docs` requires `--namespace` (`-n`) and defaults `--registry` (`-r`) to `ghcr.io`. Pass both `--github-owner` and `--github-repo` to link each README to that repository's `main` branch metadata file.
- Existing `README.md` files are replaced (existing README symlinks are unlinked; dangling symlinks follow upstream behavior). `features generate-docs` writes a JSON result line on stdout; `templates generate-docs` writes no stdout on success and logs progress to stderr.
- Verify that each visible Feature or Template child now contains an updated `README.md` with its options table and notes.

## Read published Template metadata

Fetch the `dev.containers.metadata` annotation from a published OCI Template manifest without downloading Template layers:

```sh
dcbuild templates metadata ghcr.io/example/templates/sample:1
```

`templates metadata` writes the annotation JSON directly to stdout with no `dcbuild` result envelope. Missing references or missing metadata write `{}` and exit `1`.
