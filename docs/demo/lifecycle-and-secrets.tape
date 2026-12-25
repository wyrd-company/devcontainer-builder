Output docs/user/assets/lifecycle-and-secrets.gif

Require dcb

Set Shell "bash"
Set Framerate 15
Set FontSize 15
Set Width 1100
Set Height 560
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 30ms

Hide
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcb-life.XXXXXX) && mkdir -p "$DEMO_ROOT/dcb-life/.devcontainer" && cp docs/user/examples/minimal-devcontainer.json "$DEMO_ROOT/dcb-life/.devcontainer/devcontainer.json" && cd "$DEMO_ROOT/dcb-life"`
Enter
Type `export PS1="$ "`
Enter
Type `clear`
Enter
Sleep 400ms
Show

Type "dcb up --workspace-folder . --skip-post-create"
Enter
Sleep 3.5s

Type "dcb run-user-commands --workspace-folder . --stop-for-personalization"
Enter
Sleep 3s

Type "dcb exec --workspace-folder . -- cat /tmp/dcb-ready"
Enter
Sleep 2s

Screenshot docs/user/assets/lifecycle-and-secrets.png
Sleep 1s

Type "dcb down --workspace-folder ."
Enter
Sleep 2s

Hide
Type `dcb down --workspace-folder . >/dev/null 2>&1 || true; rm -rf "$DEMO_ROOT"`
Enter
