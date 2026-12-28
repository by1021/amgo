# amgo

**A self-hosted workspace for coding agents.** Run amgo on your machine or server, then use its web interface to manage projects, agent sessions, files, and tasks from a browser or installed PWA.

> The project is under active development. Check the capabilities and limitations below before deploying it beyond localhost.

## What amgo provides

- A Go service and command-line application with an embedded web interface.
- Project and session views, streaming agent interaction, file browsing/editing, and task organization.
- Local-first operation with optional network access and TLS.
- Windows, Linux, and macOS service/install workflows; Android and Harmony client shells are included in the source tree.

Agent availability depends on the installed agent tools and their local configuration. amgo does not bundle third-party agent executables or credentials.

## Quick start

### Windows

Install the latest published release for the current user's account (Windows x64 and ARM64):

```powershell
irm https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.ps1 | iex
```

Then start or inspect the service:

```powershell
amgo
amgo --status
```

For a pinned version, custom install directory, or uninstall, download the script first:

```powershell
$installer = Join-Path $env:TEMP 'amgo-install.ps1'
irm https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.ps1 -OutFile $installer
& $installer -Version 'vX.Y.Z'
# Or: & $installer -Prefix 'D:\Tools\amgo'
# Uninstall: & $installer -Uninstall
# Also remove user-level settings/logs: & $installer -Uninstall -Purge
```

`-Purge` removes user-level configuration and logs. Project `.amgo` data is retained.

### Linux and macOS

Install the latest published release:

```sh
curl -fsSL https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.sh | bash
```

Choose a version or installation prefix with `--version VERSION` and `--prefix DIR`:

```sh
curl -fsSL https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.sh | bash -s -- --version vX.Y.Z --prefix "$HOME/.local"
```

Start and inspect the service with `amgo` and `amgo --status`. The installer supports Linux and macOS on supported architectures; see the release assets for the exact platform matrix.

### Build and run from source

Requirements: Go 1.25+, Node.js, and npm.

```sh
make build
./amgo --foreground
```

The default listener is `127.0.0.1:9881`. Use `./amgo --status`, `./amgo --restart`, and `./amgo --stop` to manage a background service. `./amgo --autostart` registers startup for the current user.

## Network and security

Keep the default loopback listener when using amgo locally. To access it from another device, an SSH local forward is a straightforward option:

```sh
ssh -L 9881:127.0.0.1:9881 USER@SERVER
```

Then open `http://127.0.0.1:9881` on the client. For direct network access, configure the listener and firewall deliberately. `./amgo --addr 0.0.0.0:9881 --tls` enables TLS; when no certificate is supplied, amgo creates a self-signed certificate that clients will not trust automatically. Do not expose an unencrypted listener to an untrusted network.

## Build, test, and develop

```sh
npm --prefix web ci
npm --prefix web run typecheck
npm --prefix web run build
go test ./...
go build -o amgo ./cli/cmd
```

`make build` builds the web assets and Go executable together. `make dev` starts the local development app. To install the current checkout under `~/.local`:

```sh
make install PREFIX="$HOME/.local"
export PATH="$HOME/.local/bin:$PATH"
amgo --foreground
```

Android release signing is not stored in the repository. Set `AMGO_RELEASE_STORE_FILE`, `AMGO_RELEASE_STORE_PASSWORD`, `AMGO_RELEASE_KEY_ALIAS`, and `AMGO_RELEASE_KEY_PASSWORD` (or the matching Gradle properties) before building a signed APK; without them, the release variant is unsigned.

## Data and configuration

The application stores user-level settings and runtime state in the current user's application-data locations and keeps project-specific state in `.amgo`. Uninstalling the application preserves user data by default. Review the relevant install script before using its purge option.

## License

amgo is distributed under the GNU Affero General Public License, version 3.0. See [`LICENSE`](LICENSE) and [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) for license and attribution details.
