# Windows builds and updates

Rune Toolbox targets Windows x64. Install the latest `RuneToolbox-<version>-windows-amd64-installer.exe` from [Releases](https://github.com/orriginalo/rune-toolbox/releases). The per-user installer installs WebView2 if missing, adds Rune Toolbox to Start and registers an uninstaller. Executables live in `%LOCALAPPDATA%\runedeluxe\programs\rune-toolbox`; modules and user data remain in their existing shared directories. Uninstalling the host retains those directories and backup archives.

## Publishing

1. Implement the change, run `node scripts/version.mjs patch|minor|major`, commit and push to `main`.
2. The Windows workflow checks metadata, builds the frontend, runs Go and frontend tests, builds the production EXE and NSIS installer, signs the updater artifact and uploads an Actions artifact.
3. After the build passes, create and push a matching tag, for example `git tag v0.21.0` and `git push origin v0.21.0`. Tag builds publish a stable GitHub Release. Alternatively run the workflow manually with `publish=true` for a version without an existing release.

Each release contains the installer, `rune-toolbox-windows-amd64.exe`, its `.sig` and `SHA256SUMS`. The bare EXE is the update payload; the installer is for installation and repair. Tag and embedded application versions must match. PRs build unsigned preview artifacts and cannot publish releases or read the signing secret.

The production updater checks the public repository 25 seconds after startup and every six hours, and can download automatically. Hub Settings → Обновления Toolbox controls both options and offers manual checking. Installation requires the explicit **Перезапустить и обновить** button. It first refuses active module actions, waits for widget save hooks, and then shuts down child processes through the normal application lifecycle. Running services are requested again through `RUNE_RESUME_MODULES` on restart. Wails stages and swaps the executable with a helper and supports rollback on replacement failure. Module packages and shared user data are not replaced by a host update.

`wails3 dev` permits manual checking but disables automatic checks, downloads and replacement of the development executable.

## Release signing

`assets/update-public.pem` is the embedded Ed25519 trust root. GitHub Actions secret `RUNE_UPDATE_PRIVATE_KEY` contains its matching PKCS8 PEM private key. `cmd/release` signs the SHA256 digest of the production EXE. The updater requires both a matching checksum and a valid signature before staging; missing or changed sidecars fail closed.

Never commit a private key or generate a new key for every release. Replacing the public key breaks updates for already installed versions. A DPAPI-encrypted local backup is stored outside the repository at `%LOCALAPPDATA%\runedeluxe\data\rune-toolbox\update-signing-key.dpapi`. It depends on the original Windows account and is not a portable disaster recovery backup. Keep the private key separately in a secure portable backup if rebuilding that Windows installation. The existing GitHub Actions secret continues to sign releases independently of the local copy.

Updater Ed25519 signatures are separate from Windows Authenticode. No Authenticode certificate is configured; Windows may show an unknown publisher when running the installer.

## Local packaging

Install Go matching `go.mod`, Node.js, Wails v3.0.0 and NSIS 3, then:

```powershell
npm ci --prefix frontend
wails3 build BIN_DIR=bin/release
./scripts/package-windows.ps1
```

If NSIS is portable or outside PATH, pass `-NsisPath C:\path\to\makensis.exe`. `bin/release` is ignored by Git. The `--version` executable argument prints the embedded version without starting the GUI or modules.
