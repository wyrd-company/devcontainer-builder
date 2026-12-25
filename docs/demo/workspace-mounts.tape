Output docs/user/assets/workspace-mounts.gif

Require dcb

Set Shell "bash"
Set Framerate 15
Set FontSize 14
Set Width 1100
Set Height 560
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 30ms
Set WaitTimeout 90s

Hide
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcb-mounts.XXXXXX) && mkdir -p "$DEMO_ROOT/dcb-mounts/.devcontainer" && cp docs/user/examples/minimal-devcontainer.json "$DEMO_ROOT/dcb-mounts/.devcontainer/devcontainer.json" && cd "$DEMO_ROOT/dcb-mounts"`
Enter
Type `export PS1="$ "`
Enter
Type `clear`
Enter
Wait+Line /^\$$/
Show

Type "dcb read-configuration --workspace-folder ."
Enter
Wait+Screen /type=bind/
Wait+Line /^\$$/

Type "dcb up --workspace-folder . --id-label demo.slot=alpha"
Enter
Wait+Screen /"containerId":/
Wait+Line /^\$$/

Type "dcb exec --id-label demo.slot=alpha -- pwd"
Enter
Wait+Screen /\/workspaces\/dcb-mounts/
Wait+Line /^\$$/

Type "dcb down --id-label demo.slot=alpha"
Enter
Wait+Line /^\$$/
Sleep 400ms

Screenshot docs/user/assets/workspace-mounts.png
Sleep 600ms

Hide
Type `dcb down --id-label demo.slot=alpha >/dev/null 2>&1 || true; rm -rf "$DEMO_ROOT"`
Enter
Wait+Line /^\$$/
