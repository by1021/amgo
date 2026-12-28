# amgo

amgo is a self-hosted remote workspace for operating coding agents on your own server. This repository starts from the Go-based MindFS codebase and is being adapted for amgo.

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

## Upstream and license

The initial code baseline and external design references are recorded in [`docs/upstreams.md`](docs/upstreams.md). The MindFS-derived code is licensed under AGPL-3.0; see [`LICENSE`](LICENSE) and [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).
