Output docs/user/assets/create-before-start.gif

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
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcb-nostart.XXXXXX) && mkdir -p "$DEMO_ROOT/dcb-nostart/.devcontainer" && cp docs/user/examples/minimal-devcontainer.json "$DEMO_ROOT/dcb-nostart/.devcontainer/devcontainer.json" && cd "$DEMO_ROOT/dcb-nostart"`
Enter
Type `export PS1="$ "`
Enter
Type `clear`
Enter
Sleep 400ms
Show

Type "dcb up --no-start --workspace-folder ."
Enter
Sleep 3.5s

Type "dcb up --workspace-folder ."
Enter
Sleep 4s

Type "dcb down --workspace-folder ."
Enter
Sleep 2.5s

Screenshot docs/user/assets/create-before-start.png
Sleep 1s

Hide
Type `dcb down --workspace-folder . >/dev/null 2>&1 || true; rm -rf "$DEMO_ROOT"`
Enter
