---
title: Pass secrets and ephemeral variables at startup
product: dcbuild
order: 6
---

Use these steps to inject ephemeral environment variables and secrets into lifecycle commands and dotfiles without baking them into image metadata, container labels, or configuration snapshots. Look up flag types and defaults in [Command line](command-line.md).

![Terminal recording showing dcbuild up with --secrets-file and --remote-env masking secret values in stderr while exposing them to lifecycle hooks, then cleaning up with dcbuild down.](assets/secrets.gif)

In this recording we create a local `secrets.json` file, run `dcbuild up` with `--secrets-file` and `--remote-env`, verify that the secret value is masked in stderr logs while still reaching the lifecycle hook, and remove the container with `dcbuild down`.

## Create a configuration and secrets file

Configure a lifecycle hook in `.devcontainer/devcontainer.json` that reads the ephemeral variable and secret, then write a JSON or JSONC secrets file mapping environment variable names to strings, numbers, or booleans (or pass a pipe such as `/dev/stdin`):

```sh
mkdir dcbuild-secrets && cd dcbuild-secrets && mkdir .devcontainer &&
cat <<'EOF' > .devcontainer/devcontainer.json &&
{
  "name": "dcbuild-secrets",
  "image": "mcr.microsoft.com/devcontainers/base:alpine",
  "remoteUser": "vscode",
  "postCreateCommand": "sh -c 'echo mode=$SAMPLE_MODE token=$DEMO_TOKEN'"
}
EOF
cat <<'EOF' > secrets.json
{
  "DEMO_TOKEN": "super-secret-value"
}
EOF
```

The `&&` at the end of a line stops the block when a step fails, so it writes no file when `dcbuild-secrets` already exists.

## Pass `--secrets-file` and `--remote-env` on startup

Supply `--secrets-file <path>` (`up`, `run-user-commands`) and repeatable `--remote-env KEY=VALUE` (`up`, `run-user-commands`, `set-up`):

```sh
dcbuild up --workspace-folder . \
  --remote-env SAMPLE_MODE=test \
  --secrets-file ./secrets.json
```

Precedence is `--secrets-file` over configuration `remoteEnv` over `--remote-env`. Neither `--remote-env` nor secrets are persisted in container config, labels, or configuration snapshots, and later `dcbuild exec` calls do not receive them. `dcbuild` masks secret values—and their quoted, JSON-escaped, base64, and URL-escaped forms—as `********` in stderr output and JSON results.

![Terminal screenshot showing dcbuild up --secrets-file masking the secret as asterisks in stderr while reporting outcome success, followed by dcbuild down.](assets/secrets.png)

In the capture above, `postCreateCommand` prints both `SAMPLE_MODE` and `DEMO_TOKEN`; `dcbuild` replaces the secret value with `********` on stderr while returning `"outcome":"success"`.

## Verify isolation and clean up

Confirm that later `dcbuild exec` sessions do not inherit startup secrets, then remove the container:

```sh
dcbuild exec --workspace-folder . -- sh -c 'printf "token=%s\n" "${DEMO_TOKEN:-unset}"'
dcbuild down --workspace-folder .
```

The `dcbuild exec` command prints `token=unset`, and `dcbuild down` prints `{"outcome":"success"}`.
