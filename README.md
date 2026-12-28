# amgo

amgo is a self-hosted remote workspace for operating coding agents on your own server. This repository starts from the Go-based MindFS codebase and is being adapted for amgo.

For the complete installation guide, see [`README.zh.md`](README.zh.md) (primary documentation; Chinese).

## Current development baseline

- Go backend and CLI, with the existing React + TypeScript web/PWA.
- Agent session and protocol foundations inherited from MindFS.
- Initial implementation is in progress; amgo-specific remote Host, provider adapters, and deployment flow are tracked in the roadmap.
- Existing MindFS project metadata remains compatible for now. No data migration is performed by this development build.

## Development

Requirements: Go 1.25 or newer, Node.js and npm.

```sh
npm --prefix web ci
npm --prefix web run typecheck
npm --prefix web run build
go test ./...
go build -o amgo ./cli/cmd
```

Run the local app with `go run ./cli/cmd -foreground` or `make dev`.

## Deployment

### Install a Windows release (PowerShell)

One-line install (defaults to `%LOCALAPPDATA%\Programs\amgo`, adds the current user's PATH, and requires no Go, Node.js, or administrator rights):

```powershell
irm https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.ps1 | iex
```

To pin a version, use another fork, or uninstall, download the script first; run only the operation you need:

```powershell
$installer = Join-Path $env:TEMP 'amgo-install.ps1'
irm https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.ps1 -OutFile $installer
```

```powershell
# Pin a release version
& $installer -Version '0.1.0'
```

```powershell
# Install a pinned release from another fork
& $installer -Repo 'OWNER/REPO' -Version 'vX.Y.Z'
```

```powershell
# Uninstall and keep user-level config/logs
& $installer -Uninstall
```

```powershell
# Also remove user-level config/logs; project .amgo data is kept.
& $installer -Uninstall -Purge
```

After uninstalling, remove the downloaded script with `Remove-Item $installer -ErrorAction SilentlyContinue`.

The installer supports Windows x64 and ARM64. It updates PATH in the current PowerShell session; new terminals inherit the user PATH. Start and check the service with `amgo` and `amgo --status`. For a custom installation directory, pass `-Prefix 'D:\Tools\amgo'` and use the same prefix when uninstalling.

### Install a Linux/macOS release

### Build from source and run

Requirements: Go 1.25+, Node.js, and npm. Build the web assets and CLI:

```sh
make build
./amgo --foreground
```

The default listener is `127.0.0.1:7331`, suitable for local access. Omit `--foreground` to run as a background service. Manage it with:

```sh
./amgo --status
./amgo --restart
./amgo --stop
```

Run `./amgo --autostart` to register startup for the current user. For access from another device, prefer an SSH local forward (run `ssh -L 7331:127.0.0.1:7331 USER@SERVER` on the client, then open `http://127.0.0.1:7331`). If binding directly to a network interface, configure the firewall yourself. HTTPS can be enabled with `./amgo --addr 0.0.0.0:7331 --tls`; without supplied certificate files, amgo generates a self-signed certificate that browsers will not trust by default. Do not expose an unencrypted port to an untrusted network.

### Install this checkout

To install the current source checkout under `~/.local` (including the CLI and web assets):

```sh
make install PREFIX="$HOME/.local"
export PATH="$HOME/.local/bin:$PATH"
amgo --foreground
```

Check the background service with `amgo --status`. The install target requires Go 1.25+, Node.js, and npm, and builds the web assets before installing.

### Install from an existing GitHub Release

Install the latest published release with one command:

```sh
curl -fsSL https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.sh | bash
# Pin the first release, or change the installation prefix
curl -fsSL https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.sh | bash -s -- --version 0.1.0 --prefix "$HOME/.local"
```

For a different fork, set `AMGO_REPO=OWNER/REPO`; this overrides the default `by1021/amgo` repository:

```sh
AMGO_REPO=OWNER/REPO bash scripts/install.sh
AMGO_REPO=OWNER/REPO bash scripts/install.sh --version vX.Y.Z --prefix "$HOME/.local"
```

After installation, run `amgo` to start or `amgo --status` to check the service. Remove the binary and application files with `bash scripts/install.sh --prefix "$HOME/.local" --uninstall`; user configuration and state are kept by default. Add `--purge` only if you also want to remove user-level configuration and logs. Project `.amgo` data is not removed by this option.

## Upstream and license

The initial code baseline and external design references are recorded in [`docs/upstreams.md`](docs/upstreams.md). The MindFS-derived code is licensed under AGPL-3.0; see [`LICENSE`](LICENSE) and [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).
