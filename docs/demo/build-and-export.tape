Output docs/user/assets/build-and-export.gif

Require dcb

Set Shell "bash"
Set Framerate 15
Set FontSize 15
Set Width 1100
Set Height 560
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 30ms
Set WaitTimeout 120s

Hide
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcb-build-demo.XXXXXX) && mkdir -p "$DEMO_ROOT/dcb-build/.devcontainer" && cp docs/user/examples/dockerfile-devcontainer.json "$DEMO_ROOT/dcb-build/.devcontainer/devcontainer.json" && cp docs/user/examples/Dockerfile "$DEMO_ROOT/dcb-build/.devcontainer/Dockerfile" && cd "$DEMO_ROOT/dcb-build"`
Enter
Type `export PS1="$ "`
Enter
Type `clear`
Enter
Wait+Line /^\$$/
Show

Type "dcb generate --workspace-folder . --work-dir ./generated"
Enter
Wait+Screen /"dockerfile":/
Wait+Line /^\$$/

Type "dcb build --workspace-folder . --image-name dcb-guide:dev"
Enter
Wait+Screen /"imageName":/
Wait+Line /^\$$/
Sleep 400ms

Screenshot docs/user/assets/build-and-export.png
Sleep 600ms

Hide
Type `docker image rm -f dcb-guide:dev >/dev/null 2>&1 || true; rm -rf "$DEMO_ROOT"`
Enter
Wait+Line /^\$$/
