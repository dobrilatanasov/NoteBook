# Builds build\NoteBook.exe (icon, manifest and fonts included). Needs only Go.
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
go run ./tools/mkres
go test ./...
go build -trimpath -ldflags "-H windowsgui -s -w" -o build/NoteBook.exe .
Get-Item build/NoteBook.exe | Select-Object FullName, Length
