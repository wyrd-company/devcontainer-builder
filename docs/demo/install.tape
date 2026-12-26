Require dcbuild

Set Shell "bash"
Set FontSize 13
Set Width 1180
Set Height 860
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 1ms
Set WaitTimeout 30s

Hide
Type `export PS1="$ "`
Enter
Type `clear`
Enter
Wait+Line /^\$$/
Show

Type "dcbuild version"
Enter
Wait+Screen /"version":/
Wait+Line /^\$$/

Type "dcbuild --help"
Enter
Wait+Screen /--workspace-folder/
Wait+Line /^\$$/
Sleep 300ms

Screenshot docs/user/assets/install.png
