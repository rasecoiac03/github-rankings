Output docs/assets/demo.gif

Require go

Set FontSize 14
Set Width 800
Set Height 640
Set Theme "GitHub Dark"
Set Padding 12
Set TypingSpeed 50ms

Hide
Type "go build -buildvcs=false -o bin/github-rankings . && clear"
Enter
Wait
Sleep 400ms
Show

Type "./bin/github-rankings version"
Enter
Sleep 800ms

Type "./bin/github-rankings --help"
Enter
Sleep 1.5s

Hide
Type "clear"
Enter
Sleep 300ms
Show

Type "go run ./docs/demo"
Enter
Wait
Sleep 2s
