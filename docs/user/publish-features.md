---
title: Publish Features to a registry
product: dcbuild
order: 13
---

Use these steps to publish a local Feature or Feature collection to an OCI registry with `dcbuild features publish`. The command takes the source folder, packages it in a temporary folder, and pushes the result. It does not need a Docker daemon.

![Terminal recording showing dcbuild features publish pushing a Feature with its version tags to a local registry, then skipping the same version when run again.](assets/publish-features.gif)

In this recording we publish a collection with one Feature to a registry on `localhost`, list its tags with `dcbuild features info tags`, and publish again to see that the existing version is skipped.

## Before you publish

- Give each Feature an `id`, `version`, and `name`, as for [packaging](package-and-document-features.md#package-a-local-feature-or-collection). In a collection, the folder of a Feature must have the name of its `id`.
- Raise `version` for every change. A version that the registry already has is skipped.
- Supply credentials that can write packages. `dcbuild` uses the first of these that has credentials for the registry:
  1. `DEVCONTAINERS_OCI_AUTH`, with `registry|user|token` entries separated by commas.
  2. The Docker client configuration, which `docker login` writes.
  3. For `ghcr.io`, `GITHUB_TOKEN`, unless `GITHUB_HOST` names a host other than `github.com`.

## Publish

1. Publish a collection to `ghcr.io`, or one Feature to another registry:

   ```sh
   dcbuild features publish ./src --namespace example/collection
   dcbuild features publish ./src/sample --registry registry.example.com --namespace example/collection
   ```

   Each Feature goes to `<registry>/<namespace>/<id>`, and the collection metadata at `<registry>/<namespace>:latest` is replaced. A registry on `localhost` is reached over plain HTTP.

2. Read the result on stdout. It is one JSON object keyed by Feature ID, as the Dev Container CLI writes it, in place of the usual `dcbuild` result line. A skipped Feature has an empty object:

   ```json
   {"sample":{"publishedTags":["1","1.2","1.2.3","latest"],"digest":"sha256:0f1e","version":"1.2.3"},"other":{}}
   ```

3. Check the tags in the registry, with the registry, namespace, and Feature ID that you published. For the two commands of step 1:

   ```sh
   dcbuild features info tags ghcr.io/example/collection/sample
   dcbuild features info tags registry.example.com/example/collection/sample
   ```

   `dcbuild features info` reads credentials only from the Docker client configuration, not from `DEVCONTAINERS_OCI_AUTH` or `GITHUB_TOKEN`. When the package is private, run `docker login` for the registry first.

![Terminal screenshot of dcbuild features publish returning the published tags and digest, dcbuild features info listing the tags, and a second publish returning an empty object.](assets/publish-features.png)

In the capture above, the first publish returns the tags `1`, `1.0`, `1.0.0`, and `latest`, `dcbuild features info tags` lists them, and the second publish returns an empty object for `hello`.

## Which tags a version gets

Version `1.2.3` is published as `1`, `1.2`, `1.2.3`, and `latest`. A tag stays where it is when the registry already has a newer version in its range: publishing `1.2.3` after `2.0.0` moves `1` and `1.2`, but not `latest`.

When a version is published, it is also published under each ID in `legacyIds`. Each legacy ID gets the tags that its own versions in the registry call for: when `legacy-sample` already has `2.0.0`, publishing `1.2.3` leaves `legacy-sample:latest` at `2.0.0`. A legacy ID that already has the version is skipped. `publishedLegacyIds` in the result lists the legacy IDs that were published, and is absent when there are none.

## When publishing fails

The command writes the error to stderr, writes nothing to stdout, and exits `1`. Features that were pushed before the error stay published. Run it again to publish the rest.

A version whose own tag was already written is skipped, also when its `latest` tag or legacy IDs are missing. Publish a new version to repair those.

See [Command line](command-line.md#dcbuild-features-publish) for every option.
