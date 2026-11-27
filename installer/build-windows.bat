@echo off
setlocal
cd /d "%~dp0"
if "%VATYCORD_RELEASE_URL%"=="" (
  echo Set VATYCORD_RELEASE_URL to the direct HTTPS URL of VatyCord-Windows.zip first.
  echo Example: set VATYCORD_RELEASE_URL=https://github.com/OWNER/REPO/releases/latest/download/VatyCord-Windows.zip
  exit /b 2
)
echo %VATYCORD_RELEASE_URL% | findstr /b /c:"https://" >nul || (echo VATYCORD_RELEASE_URL must start with https:// & exit /b 2)
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags="-s -w -H=windowsgui -X main.releaseURL=%VATYCORD_RELEASE_URL%" -o VATYCORDinstall.exe main.go
if errorlevel 1 exit /b 1
echo Built silent GUI VATYCORDinstall.exe
