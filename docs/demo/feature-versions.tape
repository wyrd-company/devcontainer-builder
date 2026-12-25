Require dcb

Set Shell "bash"
Set FontSize 14
Set Width 1100
Set Height 520
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 1ms

Hide
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcb-fdeps.XXXXXX) && mkdir -p "$DEMO_ROOT/ws/.devcontainer/hello"`
Enter
Type `cat <<'EOF' > "$DEMO_ROOT/ws/.devcontainer/hello/devcontainer-feature.json"`
Enter
Type `{"id":"hello","version":"1.0.0","name":"Hello Feature","options":{"greeting":{"type":"string","default":"hi"}}}`
Enter
Type `EOF`
Enter
Type `printf '#!/bin/sh\necho hello\n' > "$DEMO_ROOT/ws/.devcontainer/hello/install.sh" && chmod +x "$DEMO_ROOT/ws/.devcontainer/hello/install.sh"`
Enter
Type `cat <<'EOF' > "$DEMO_ROOT/ws/.devcontainer/devcontainer.json"`
Enter
Type `{"image":"mcr.microsoft.com/devcontainers/base:alpine","features":{"./hello":{"greeting":"welcome"}}}`
Enter
Type `EOF`
Enter
Type `cd "$DEMO_ROOT/ws" && export PS1="$ " && clear`
Enter
Sleep 300ms
Show

Type "dcb features resolve-dependencies --workspace-folder ."
Enter
Sleep 1.5s
Screenshot docs/user/assets/feature-versions.png

Hide
Type `rm -rf "$DEMO_ROOT"`
Enter
