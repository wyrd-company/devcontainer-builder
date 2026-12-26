Output docs/user/assets/workspace-mounts.gif

Require dcbuild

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
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcbuild-mounts.XXXXXX) && mkdir -p "$DEMO_ROOT/dcbuild-mounts/.devcontainer" && cp docs/user/examples/minimal-devcontainer.json "$DEMO_ROOT/dcbuild-mounts/.devcontainer/devcontainer.json" && cd "$DEMO_ROOT/dcbuild-mounts"`
Enter
Type `export PS1="$ "`
Enter
Type `clear`
Enter
Wait+Line /^\$$/
Show

Type "dcbuild read-configuration --workspace-folder ."
Enter
Wait+Screen /type=bind/
Wait+Line /^\$$/

Type "dcbuild up --workspace-folder . --id-label demo.slot=alpha"
Enter
Wait+Screen /"containerId":/
Wait+Line /^\$$/

Type "dcbuild exec --id-label demo.slot=alpha -- pwd"
Enter
Wait+Screen /(?m)^\/home\/vscode$/
Wait+Line /^\$$/

Type "dcbuild down --id-label demo.slot=alpha"
Enter
Wait+Line /^\$$/
Sleep 400ms

Screenshot docs/user/assets/workspace-mounts.png
Sleep 600ms

Hide
Type `dcbuild down --id-label demo.slot=alpha >/dev/null 2>&1 || true; rm -rf "$DEMO_ROOT"`
Enter
Wait+Line /^\$$/
