# Log — dsh-auto-detect

- 2026-12-30 start: path=Feature item=
- 2026-12-30 verify: local `go test ./server/internal/agent/...`, web `npm run typecheck`, and web `npm run build` all passed on tree `cd0af679d69eb553930b4bd1238fc80147fcf936`.
- 2026-12-30 deploy: built `/tmp/amgo-dsh-auto` (sha256 `133d64e8e531695c4f5fc5fbc25f98e87ad20f9b9aee596a7ab1a2e3a06c1f84`), copied it and `agents.json` to Debian `192.168.10.102`, restarted `amgo.service`, and observed `active`.
- 2026-12-30 runtime evidence: Debian `amgo --agents` reports `dsh` installed with a concrete ACP authentication error (not `not_installed`, `dsh_profile_invalid`, or peer disconnected). `journalctl` shows `dsh-acp` 0.4.45, host `/usr/local/bin/dsh` runtime 0.4.0-rc.2, and a successful ACP `initialize` response with `agentInfo.name=dsh-acp`; the remaining error is the expected missing DeepSeek credential.
- 2026-12-30 scope note: appearance/sidebar changes already present from separate sprints are excluded through `review_ignore`; this sprint only changes `agents.json` and `server/internal/agent`.
- 2026-12-30 review a01fcc53: PASS (1 findings)
- 2026-12-30 shipped (evidence 06854a057682, review a01fcc53-2278-4822-bf81-c51962edf592)
