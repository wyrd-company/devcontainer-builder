Output docs/user/assets/lifecycle-hooks.gif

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
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcbuild-life.XXXXXX) && mkdir -p "$DEMO_ROOT/dcbuild-life/.devcontainer" && cp docs/user/examples/minimal-devcontainer.json "$DEMO_ROOT/dcbuild-life/.devcontainer/devcontainer.json" && cd "$DEMO_ROOT/dcbuild-life"`
Enter
Type `export PS1="$ "`
Enter
Type `clear`
Enter
Wait+Line /^\$$/
Show

Type "dcbuild up --workspace-folder . --skip-post-create"
Enter
Wait+Screen /"outcome":"success"/
Wait+Line /^\$$/

Type "dcbuild run-user-commands --workspace-folder . --remote-env GREETING=hello --stop-for-personalization"
Enter
Wait+Screen /stopForPersonalization/
Wait+Line /^\$$/

Type "dcbuild exec --workspace-folder . -- cat /tmp/dcbuild-ready"
Enter
Wait+Screen /(?m)^ready$/
Wait+Line /^\$$/
Sleep 400ms

Screenshot docs/user/assets/lifecycle-hooks.png
Sleep 400ms

Type "dcbuild down --workspace-folder ."
Enter
Wait+Line /^\$$/
Sleep 400ms

Hide
Type `dcbuild down --workspace-folder . >/dev/null 2>&1 || true; rm -rf "$DEMO_ROOT"`
Enter
Wait+Line /^\$$/
