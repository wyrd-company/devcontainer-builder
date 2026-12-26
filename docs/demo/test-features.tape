Output docs/user/assets/test-features.gif

Require dcbuild

Set Shell "bash"
Set Framerate 15
Set FontSize 15
Set Width 1100
Set Height 700
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 30ms
Set WaitTimeout 120s

Hide
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcbuild-test.XXXXXX) && mkdir -p "$DEMO_ROOT/collection/src/hello" "$DEMO_ROOT/collection/test/hello"`
Enter
Type `cat <<'EOF' > "$DEMO_ROOT/collection/src/hello/devcontainer-feature.json"`
Enter
Type `{"id":"hello","version":"1.0.0","name":"Hello Feature","description":"Prints a greeting."}`
Enter
Type `EOF`
Enter
Type `printf '#!/bin/sh\nprintf "#!/bin/sh\\necho hello\\n" > /usr/local/bin/hello\nchmod +x /usr/local/bin/hello\n' > "$DEMO_ROOT/collection/src/hello/install.sh" && chmod +x "$DEMO_ROOT/collection/src/hello/install.sh"`
Enter
Type `cat <<'EOF' > "$DEMO_ROOT/collection/test/hello/test.sh"`
Enter
Type `#!/bin/bash`
Enter
Type `set -e`
Enter
Type `source dev-container-features-test-lib`
Enter
Type `check "hello prints its greeting" bash -c "hello | grep hello"`
Enter
Type `reportResults`
Enter
Type `EOF`
Enter
Type `cd "$DEMO_ROOT/collection" && export PS1="$ " && clear`
Enter
Wait+Line /^\$$/
Show

Type "dcbuild features test --base-image debian:12 --quiet --preserve-other-test-containers"
Enter
Wait+Screen /Passed: +'hello'/
Wait+Line /^\$$/
Sleep 400ms

Screenshot docs/user/assets/test-features.png
Sleep 2s

Hide
Type `rm -rf "$DEMO_ROOT"`
Enter
Wait+Line /^\$$/
