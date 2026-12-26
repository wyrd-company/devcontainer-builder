Output docs/user/assets/install-skill.gif

Require dcbuild

Set Shell "bash"
Set Framerate 15
Set FontSize 15
Set Width 1100
Set Height 520
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 30ms
Set WaitTimeout 30s

Hide
Type `unset DEMO_ROOT; DEMO_ROOT=$(mktemp -d /tmp/dcbuild-skill.XXXXXX) && cd "$DEMO_ROOT" && export PS1="$ " && clear`
Enter
Wait+Line /^\$$/
Show

Type "dcbuild skills --list"
Enter
Wait+Screen /"skills":/
Wait+Line /^\$$/

Type "dcbuild skills install --dir .agents/skills"
Enter
Wait+Screen /SKILL\.md/
Wait+Line /^\$$/

Type "ls -la .agents/skills/dcbuild/SKILL.md"
Enter
Wait+Line /^\$$/
Sleep 400ms

Screenshot docs/user/assets/install-skill.png
Sleep 600ms

Hide
Type `rm -rf "$DEMO_ROOT"`
Enter
Wait+Line /^\$$/
