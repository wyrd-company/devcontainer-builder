Require dcb

Set Shell "bash"
Set FontSize 14
Set Width 1100
Set Height 460
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 1ms

Hide
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcb-mounts.XXXXXX) && mkdir -p "$DEMO_ROOT/dcb-mounts/.devcontainer" && cp docs/user/examples/minimal-devcontainer.json "$DEMO_ROOT/dcb-mounts/.devcontainer/devcontainer.json" && cd "$DEMO_ROOT/dcb-mounts"`
Enter
Type `export PS1="$ "`
Enter
Type `clear`
Enter
Sleep 300ms
Show

Type "dcb read-configuration --workspace-folder ."
Enter
Sleep 1.5s
Screenshot docs/user/assets/workspace-mounts.png

Hide
Type `rm -rf "$DEMO_ROOT"`
Enter
