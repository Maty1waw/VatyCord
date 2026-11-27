@echo off
setlocal
cd /d "%~dp0"
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags="-s -w -H=windowsgui" -o VATYCORDinstall.exe main.go
if errorlevel 1 exit /b 1
echo Built unconfigured GUI bootstrapper. It will show a setup message until a release URL is configured.
