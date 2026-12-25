Output docs/user/assets/dotfiles.gif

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
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcb-dotfiles.XXXXXX) && mkdir -p "$DEMO_ROOT/dcb-dotfiles/.devcontainer" "$DEMO_ROOT/dcb-dotfiles/demo-dotfiles"`
Enter
Type `cp docs/user/examples/minimal-devcontainer.json "$DEMO_ROOT/dcb-dotfiles/.devcontainer/devcontainer.json"`
Enter
Type `printf '#!/bin/sh\necho "dotfiles installed" > ~/.dotfiles-installed\n' > "$DEMO_ROOT/dcb-dotfiles/demo-dotfiles/install.sh" && chmod +x "$DEMO_ROOT/dcb-dotfiles/demo-dotfiles/install.sh"`
Enter
Type `(cd "$DEMO_ROOT/dcb-dotfiles/demo-dotfiles" && git init -q && git config user.name demo && git config user.email demo@example.com && git add install.sh && git commit -q -m "add install.sh")`
Enter
Type `cd "$DEMO_ROOT/dcb-dotfiles" && export PS1="$ " && clear`
Enter
Wait+Line /^\$$/
Show

Type "dcb up --workspace-folder . --dotfiles-repository /workspaces/dcb-dotfiles/demo-dotfiles --dotfiles-install-command install.sh"
Enter
Wait+Screen /"outcome":"success"/
Wait+Line /^\$$/

Type "dcb exec --workspace-folder . -- sh -c 'cat ~/.dotfiles-installed'"
Enter
Wait+Screen /(?m)^dotfiles installed$/
Wait+Line /^\$$/

Type "dcb down --workspace-folder ."
Enter
Wait+Line /^\$$/
Sleep 400ms

Screenshot docs/user/assets/dotfiles.png
Sleep 600ms

Hide
Type `dcb down --workspace-folder . >/dev/null 2>&1 || true; rm -rf "$DEMO_ROOT"`
Enter
Wait+Line /^\$$/
