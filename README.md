# VatyCord

VatyCord is an independent Windows desktop shell built with Electron. It is not Vencord and does not bundle or rename the official Discord client.

## Current status

This repository is an early branded desktop shell, not yet a complete Discord-compatible chat/voice client. Discord's public API does not expose every normal-user feature (including full DMs, voice and screen sharing) to third-party clients. See [Discord API limits](docs/DISCORD_API_LIMITS.md).

## Build locally on Windows

Install Node.js LTS, then run:

```powershell
cd app
npm install
npm run dist:win:dir
```

The packaged Windows executable is named `VatyCord.exe`.

## Build and publish releases

The GitHub Actions workflow at `.github/workflows/release.yml` builds the Windows app package and a small GUI bootstrapper. Push a tag such as `v0.1.0` to publish a GitHub Release containing:

- `VatyCord-Windows.zip` — the complete Electron app runtime
- `VATYCORDinstall.exe` — a small bootstrapper that downloads the ZIP over HTTPS, installs it under `%LOCALAPPDATA%\\Programs\\VatyCord`, creates a Desktop shortcut and starts `VatyCord.exe`

You can also run the workflow manually to produce downloadable workflow artifacts without publishing a release.

**Size note:** the 10 MB target applies to the bootstrapper only. The full Electron app is larger because it includes Chromium and Node.js.

## Discord integration limitations

This starter does not yet implement Discord login, chat, voice or screen sharing. A standalone third-party client cannot promise full parity with the official Discord client using only Discord's public supported APIs. Do not ask users for Discord passwords or account tokens.

## Security

- Download release assets only over HTTPS.
- Before public distribution, add SHA-256 verification and code signing.
- Never put a Discord bot token or OAuth client secret in renderer code or this public repository.
