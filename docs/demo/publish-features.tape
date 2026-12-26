Output docs/user/assets/publish-features.gif

Require dcb
Require docker

Set Shell "bash"
Set Framerate 15
Set FontSize 15
Set Width 1100
Set Height 560
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 30ms
Set WaitTimeout 60s

Hide
# The prompt that the first Wait needs appears only when this registry started, so
# the tape stops before it writes or publishes anything when the port is in use.
Type `DEMO_REGISTRY=$(docker run -d --rm -p 127.0.0.1:5055:5000 registry:2) && until curl -fs http://localhost:5055/v2/ >/dev/null; do sleep 0.2; done && export PS1="$ " && clear`
Enter
Wait+Line /^\$$/
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcb-pub.XXXXXX) && mkdir -p "$DEMO_ROOT/collection/src/hello"`
Enter
Type `cat <<'EOF' > "$DEMO_ROOT/collection/src/hello/devcontainer-feature.json"`
Enter
Type `{"id":"hello","version":"1.0.0","name":"Hello Feature","description":"Prints a greeting."}`
Enter
Type `EOF`
Enter
Type `printf '#!/bin/sh\necho hello\n' > "$DEMO_ROOT/collection/src/hello/install.sh" && chmod +x "$DEMO_ROOT/collection/src/hello/install.sh"`
Enter
Type `cd "$DEMO_ROOT/collection" && clear`
Enter
Wait+Line /^\$$/
Show

Type "dcb features publish ./src --registry localhost:5055 --namespace example/collection"
Enter
Wait+Screen /"publishedTags"/
Wait+Line /^\$$/

Type "dcb features info tags localhost:5055/example/collection/hello"
Enter
Wait+Screen /1\.0\.0/
Wait+Line /^\$$/

Type "dcb features publish ./src --registry localhost:5055 --namespace example/collection"
Enter
Wait+Screen /"hello":\{\}/
Wait+Line /^\$$/
Sleep 400ms

Screenshot docs/user/assets/publish-features.png
Sleep 1s

Hide
Type `docker rm -f "$DEMO_REGISTRY" >/dev/null; rm -rf "$DEMO_ROOT"`
Enter
Wait+Line /^\$$/
