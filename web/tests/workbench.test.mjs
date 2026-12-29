import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { webcrypto } from "node:crypto";
import test from "node:test";
import { runInNewContext } from "node:vm";
import ts from "typescript";

function load(name, dependencies, globals = {}) {
  const source = readFileSync(new URL(`../src/services/${name}.ts`, import.meta.url), "utf8");
  const { outputText } = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
  });
  const exports = {};
  runInNewContext(outputText, { exports, require: key => dependencies[key], ...globals });
  return exports;
}

test("workbench uses the protected API and relay prefix, including encoded revoke IDs", async () => {
  const calls = [];
  const api = load("workbench", {
    "./base": { appPath: path => "/n/test" + path },
    "./api": { protectedJSON: (path, init) => calls.push([path, init?.method || "GET"]) },
  });
  await api.loadWorkbenchSnapshot();
  await api.loadWorkbenchDevices();
  await api.revokeWorkbenchDevice("a/b");
  assert.deepEqual(calls, [
    ["/n/test/api/workbench/snapshot", "GET"],
    ["/n/test/api/devices", "GET"],
    ["/n/test/api/devices/a%2Fb", "DELETE"],
  ]);
});

test("browser tabs share device identity but not transport IDs; revoked bootstrap requires explicit pairing", async () => {
  const values = new Map();
  const localStorage = {
    getItem: k => values.get(k) || null,
    setItem: (k, v) => values.set(k, v),
    removeItem: k => values.delete(k),
  };
  const attempts = [];
  const fetch = async (url, init) => {
    if (url === "/api/relay/status") return Response.json({ e2ee_required: true, e2ee_node_id: "host" });
    assert.equal(url, "/api/e2ee/open");
    attempts.push(JSON.parse(init.body).client_id);
    return Response.json({error: "e2ee_device_revoked"}, {status: 403});
  };
  function page(id) {
    const base = { appURL: path => path, appPath: path => path };
    const globals = { window: {localStorage}, fetch, crypto: webcrypto, isSecureContext: true, TextEncoder, btoa, atob, Uint8Array, ArrayBuffer };
    const e2ee = load("e2ee", {"./base": base}, globals);
    e2ee.e2eeService.setClientId(id);
    const { bootstrapService } = load("bootstrap", {"./base": base, "./e2ee": e2ee}, globals);
    return { service: e2ee.e2eeService, bootstrapService };
  }
  const first = page("web-tab1");
  first.service.configure(true, "host");
  first.service.setSecret("test");
  const second = page("web-tab2");
  const state = await second.bootstrapService.start();
  const device = first.service.currentClientId().split(".")[0];
  assert.match(device, /^web-device-/);
  assert.equal(attempts[0], device + ".web-tab2");
  assert.equal(state.phase, "needs_pairing");
  assert.equal(first.service.hasSecret(), false);
  const refreshed = page("web-refresh");
  assert.equal((await refreshed.bootstrapService.start()).phase, "needs_pairing");
  assert.equal(attempts.length, 1);
  refreshed.service.setSecret("test");
  assert.notEqual(refreshed.service.currentClientId().split(".")[0], device);
  first.service.handleServerError("e2ee_device_revoked");
  assert.equal(refreshed.service.hasSecret(), true, "late close must not clear a newer pairing");
});
