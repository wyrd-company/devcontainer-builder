Output docs/user/assets/create-before-start.gif

Require dcbuild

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
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcbuild-nostart.XXXXXX) && mkdir -p "$DEMO_ROOT/dcbuild-nostart/.devcontainer" && cp docs/user/examples/minimal-devcontainer.json "$DEMO_ROOT/dcbuild-nostart/.devcontainer/devcontainer.json" && cd "$DEMO_ROOT/dcbuild-nostart"`
Enter
Type `export PS1="$ "`
Enter
Type `clear`
Enter
Wait+Line /^\$$/
Show

Type "dcbuild up --no-start --workspace-folder ."
Enter
Wait+Screen /"started":false/
Wait+Line /^\$$/

Type "dcbuild up --workspace-folder ."
Enter
Wait+Line /^\$$/

Type "dcbuild down --workspace-folder ."
Enter
Wait+Line /^\$$/
Sleep 400ms

Screenshot docs/user/assets/create-before-start.png
Sleep 600ms

Hide
Type `dcbuild down --workspace-folder . >/dev/null 2>&1 || true; rm -rf "$DEMO_ROOT"`
Enter
Wait+Line /^\$$/
