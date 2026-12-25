Output docs/user/assets/package-features.gif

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
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcb-pkg.XXXXXX) && mkdir -p "$DEMO_ROOT/collection/src/hello"`
Enter
Type `cat <<'EOF' > "$DEMO_ROOT/collection/src/hello/devcontainer-feature.json"`
Enter
Type `{"id":"hello","version":"1.0.0","name":"Hello Feature","description":"Prints a greeting.","options":{"greeting":{"type":"string","default":"hello","description":"Greeting text"}}}`
Enter
Type `EOF`
Enter
Type `printf '#!/bin/sh\necho hello\n' > "$DEMO_ROOT/collection/src/hello/install.sh" && chmod +x "$DEMO_ROOT/collection/src/hello/install.sh"`
Enter
Type `cd "$DEMO_ROOT/collection" && export PS1="$ " && clear`
Enter
Sleep 400ms
Show

Type "dcb features package ./src --output-folder ./packaged"
Enter
Sleep 2s

Type "dcb features generate-docs --project-folder ./src --namespace example/collection"
Enter
Sleep 2s

Type "ls -1 ./packaged ./src/hello"
Enter
Sleep 2s

Screenshot docs/user/assets/package-features.png
Sleep 1s

Hide
Type `rm -rf "$DEMO_ROOT"`
Enter
