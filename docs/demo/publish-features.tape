Output docs/user/assets/publish-features.gif

Require dcbuild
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
# The % prompt appears only when this registry started, and the $ prompt only when
# every step of the setup worked. Otherwise the tape stops at a Wait, before it
# calls dcbuild.
Type `DEMO_REGISTRY=$(docker run -d --rm -p 127.0.0.1:5055:5000 registry:2) && until curl -fs http://localhost:5055/v2/ >/dev/null; do sleep 0.2; done && export PS1="% " && clear`
Enter
Wait+Line /^%$/
Type `DEMO_ROOT=$(mktemp -d /tmp/dcbuild-pub.XXXXXX) && mkdir -p "$DEMO_ROOT/collection/src/hello" && cd "$DEMO_ROOT/collection" && echo '{"id":"hello","version":"1.0.0","name":"Hello Feature","description":"Prints a greeting."}' > src/hello/devcontainer-feature.json && printf '#!/bin/sh\necho hello\n' > src/hello/install.sh && chmod +x src/hello/install.sh && export PS1="$ " && clear`
Enter
Wait+Line /^\$$/
Show

Type "dcbuild features publish ./src --registry localhost:5055 --namespace example/collection"
Enter
Wait+Screen /"publishedTags"/
Wait+Line /^\$$/

Type "dcbuild features info tags localhost:5055/example/collection/hello"
Enter
Wait+Screen /1\.0\.0/
Wait+Line /^\$$/

Type "dcbuild features publish ./src --registry localhost:5055 --namespace example/collection"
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
