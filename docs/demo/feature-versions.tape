Output docs/user/assets/feature-versions.gif

Require dcbuild

Set Shell "bash"
Set Framerate 15
Set FontSize 14
Set Width 1100
Set Height 560
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 30ms
Set WaitTimeout 60s

Hide
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcbuild-lock.XXXXXX) && mkdir -p "$DEMO_ROOT/ws/.devcontainer"`
Enter
Type `cat <<'EOF' > "$DEMO_ROOT/ws/.devcontainer/devcontainer.json"`
Enter
Type `{"image":"mcr.microsoft.com/devcontainers/base:alpine","features":{"ghcr.io/devcontainers/features/git-lfs:1":{}}}`
Enter
Type `EOF`
Enter
Type `cd "$DEMO_ROOT/ws" && export PS1="$ " && clear`
Enter
Wait+Line /^\$$/
Show

Type "dcbuild outdated --workspace-folder ."
Enter
Wait+Screen /git-lfs/
Wait+Line /^\$$/

Type "dcbuild upgrade --workspace-folder . --dry-run"
Enter
Wait+Screen /integrity/
Wait+Line /^\$$/

Type "dcbuild upgrade --workspace-folder ."
Enter
Wait+Line /^\$$/

Type "ls -1 .devcontainer/devcontainer-lock.json && cat .devcontainer/devcontainer-lock.json"
Enter
Wait+Screen /(?m)^\.devcontainer\/devcontainer-lock\.json$/
Wait+Line /^\$$/
Sleep 400ms

Screenshot docs/user/assets/feature-versions.png
Sleep 600ms

Hide
Type `rm -rf "$DEMO_ROOT"`
Enter
Wait+Line /^\$$/
