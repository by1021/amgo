import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { randomUUID } from "node:crypto";
import { once } from "node:events";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { setTimeout as delay } from "node:timers/promises";
import { fileURLToPath } from "node:url";

export const fixtureURL = "http://127.0.0.1:19885";

export async function startFixture(t) {
  const cwd = fileURLToPath(new URL("../../../", import.meta.url));
  const dir = mkdtempSync(join(tmpdir(), "amgo-android-"));
  const node = randomUUID(), code = randomUUID();
  let host;
  t.after(async () => {
    if (host?.pid && host.exitCode === null && !host.signalCode) {
      const exit = once(host, "exit");
      host.kill("SIGINT");
      const timer = setTimeout(() => host.kill("SIGKILL"), 5000);
      try { await exit; } finally { clearTimeout(timer); }
    }
    rmSync(dir, { recursive: true, force: true });
  });

  // Reuse the Go reconnect test's gated ACP subprocess. No vendor binary or account.
  const acp = join(dir, "acp");
  execFileSync("go", ["test", "-c", "-o", acp, "./server/internal/api"], { cwd });
  execFileSync("go", ["build", "-o", join(dir, "host"), "web/tests/testdata/android-host.go"], { cwd });
  writeFileSync(join(dir, "agents.json"), JSON.stringify({ agents: [{
    name: "fixture", protocol: "acp", command: acp, args: ["-test.run=^TestReconnectACPProcess$"],
    env: { AMGO_TEST_RECONNECT_DIR: dir },
  }] }));
  const project = join(dir, "AndroidSmoke");
  mkdirSync(project);
  mkdirSync(join(dir, "amgo"));
  writeFileSync(join(dir, "amgo/registry.json"), JSON.stringify({ dirs: [{ root_path: project }] }));
  // Don't forward the server's WebSocket query strings to the evidence log.
  host = spawn(join(dir, "host"), [], { cwd: dir, stdio: "ignore", env: {
    HOME: dir, XDG_CONFIG_HOME: dir, PATH: process.env.PATH, amgo_STATIC_DIR: join(cwd, "web/build/android"),
    FIXTURE_NODE: node, FIXTURE_CODE: code,
  } });
  for (let i = 0; i < 50; i++) {
    assert.equal(host.exitCode, null, "fixture Host stopped before readiness");
    const status = await fetch(fixtureURL + "/api/relay/status", { signal: AbortSignal.timeout(1000) }).catch(() => null);
    if (status) {
      assert.equal((await status.json()).e2ee_node_id, node, "fixture port already in use");
      return {
        node, code,
        release: (...parts) => parts.forEach(part => writeFileSync(join(dir, part), "")),
        calls: () => readFileSync(join(dir, "calls"), "utf8"),
      };
    }
    await delay(100);
  }
  assert.fail("Android fixture Host did not start");
}
