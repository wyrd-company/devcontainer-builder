Output docs/user/assets/secrets.gif

Require dcb

Set Shell "bash"
Set Framerate 15
Set FontSize 15
Set Width 1100
Set Height 560
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 30ms
Set WaitTimeout 90s

Hide
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcb-secrets.XXXXXX) && mkdir -p "$DEMO_ROOT/dcb-secrets/.devcontainer"`
Enter
Type `cat <<'EOF' > "$DEMO_ROOT/dcb-secrets/.devcontainer/devcontainer.json"`
Enter
Type `{"name":"dcb-secrets","image":"mcr.microsoft.com/devcontainers/base:alpine","remoteUser":"vscode","postCreateCommand":"sh -c 'echo mode=$SAMPLE_MODE token=$DEMO_TOKEN'"}`
Enter
Type `EOF`
Enter
Type `cat <<'EOF' > "$DEMO_ROOT/dcb-secrets/secrets.json"`
Enter
Type `{"DEMO_TOKEN":"super-secret-value"}`
Enter
Type `EOF`
Enter
Type `cd "$DEMO_ROOT/dcb-secrets" && export PS1="$ " && clear`
Enter
Wait+Line /^\$$/
Show

Type "dcb up --workspace-folder . --remote-env SAMPLE_MODE=test --secrets-file ./secrets.json"
Enter
Wait+Screen /\*\*\*\*\*\*\*\*/
Wait+Line /^\$$/

Type `dcb exec --workspace-folder . -- sh -c 'printf "token=%s\n" "${DEMO_TOKEN:-unset}"'`
Enter
Wait+Screen /token=unset/
Wait+Line /^\$$/

Type "dcb down --workspace-folder ."
Enter
Wait+Line /^\$$/
Sleep 400ms

Screenshot docs/user/assets/secrets.png
Sleep 600ms

Hide
Type `dcb down --workspace-folder . >/dev/null 2>&1 || true; rm -rf "$DEMO_ROOT"`
Enter
Wait+Line /^\$$/
