import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { runInNewContext } from "node:vm";
import ts from "typescript";

const source = readFileSync(new URL("../src/services/session.ts", import.meta.url), "utf8");
const { outputText } = ts.transpileModule(source, {
  compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
});

function setup({ proof, encode, onError } = {}) {
  const sockets = [];
  const listeners = new Map();
  const timers = new Map();
  let timerId = 0;
  class MockWebSocket {
    static CONNECTING = 0;
    static OPEN = 1;
    static CLOSING = 2;
    static CLOSED = 3;
    readyState = MockWebSocket.CONNECTING;
    sent = [];
    send(data) {
      this.sent.push(JSON.parse(data));
    }
    constructor(url) {
      this.url = url;
      sockets.push(this);
    }
    open() {
      this.readyState = MockWebSocket.OPEN;
      this.onopen?.();
    }
    close() {
      this.readyState = MockWebSocket.CLOSED;
      this.onclose?.({ code: 1006, reason: "", wasClean: false });
    }
  }
  const exports = {};
  runInNewContext(outputText, {
    exports,
    require(name) {
      if (name === "./base") return { wsURL: () => "ws://localhost/ws" };
      if (name === "./api") return {};
      if (name === "./e2ee") return {
        e2eeService: {
          setClientId() {},
          currentClientId: () => "web-test",
          clearSession() {},
          handleServerError: onError,
          isRequired: () => !!proof,
          wsProofParams: () => proof,
          hasSecret: () => false,
          ensureSession: async () => {},
          encodeWSMessage: encode,
        },
      };
      throw new Error(`Unexpected import: ${name}`);
    },
    window: {
      addEventListener(name, fn) { listeners.set(name, fn); },
      setInterval() {},
      setTimeout(callback) {
        timers.set(++timerId, callback);
        return timerId;
      },
    },
    clearTimeout: (id) => timers.delete(id),
    WebSocket: MockWebSocket,
    URLSearchParams,
    console,
  });
  const service = exports.sessionService;
  const events = [];
  service.subscribeEvents((event) => events.push(event.type));
  return { service, sockets, timers, events, listeners };
}

test("connects and reconnects before any project has loaded, reusing the socket", async () => {
  const { service, sockets, timers, events } = setup();
  service.connect();
  assert.deepEqual(events, ["ws.connecting"]);
  await Promise.resolve();
  assert.equal(sockets.length, 1);
  sockets[0].open();
  assert.equal(events.at(-1), "ws.connected");

  service.connect();
  assert.equal(sockets.length, 1, "project selection must reuse the early socket");
  sockets[0].close();
  assert.equal(events.at(-1), "ws.closed");
  assert.equal(timers.size, 1);
  const [id, reconnect] = [...timers.entries()][0];
  timers.delete(id);
  reconnect();
  await Promise.resolve();
  assert.equal(sockets.length, 2);
  sockets[1].open();
  assert.equal(events.at(-1), "ws.reconnected");

  service.disconnect();
  assert.equal(sockets[1].readyState, 3);
  assert.equal(timers.size, 0, "disconnect must cancel reconnect and timeout timers");
});

test("disconnect while preparing encryption proof prevents opening a late socket", async () => {
  let finishProof;
  const proof = new Promise((resolve) => { finishProof = resolve; });
  const { service, sockets, timers } = setup({ proof });
  service.connect();
  service.disconnect();
  finishProof(new URLSearchParams());
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(sockets.length, 0);
  assert.equal(timers.size, 0);
});

test("reconnect leaves unacknowledged message and slash command pending without resending", async () => {
  const { service, sockets, timers, events } = setup();
  service.connect();
  await Promise.resolve();
  sockets[0].open();
  assert.equal(await service.sendMessage("root", "s", "hi", "chat", "codex"), true);
  assert.equal(await service.runSlashCommand("root", "s", "/status", "codex"), true);
  const [message, slash] = sockets[0].sent;
  assert.equal(message.type, "session.message");
  assert.equal(slash.type, "session.slash_command.run");
  sockets[0].close();
  const [id, reconnect] = [...timers.entries()][0];
  timers.delete(id);
  reconnect();
  await Promise.resolve();
  sockets[1].open();
  assert.deepEqual(sockets[1].sent, []);
  assert.equal(events.includes("session.error"), false);
  assert.equal(events.includes("session.accepted"), false);
  assert.equal(service.isRequestPending(message.id), true);
  assert.equal(service.isRequestPending(slash.id), true);
  service.handleMessage({ type: "session.done", id: message.id, payload: { session_key: "s", root_id: "root" } });
  service.handleMessage({ type: "session.error", id: slash.id });
  assert.equal(service.isRequestPending(message.id), false);
  assert.equal(service.isRequestPending(slash.id), false);
  service.disconnect();
});

test("an encrypted submission cannot migrate to a replacement socket", async () => {
  let finish;
  const encoded = new Promise((resolve) => { finish = resolve; });
  const { service, sockets, timers } = setup({
    proof: new URLSearchParams(),
    encode: () => encoded,
  });
  service.connect();
  await new Promise((resolve) => setImmediate(resolve));
  sockets[0].open();
  const sent = service.runSlashCommand("root", "s", "/status", "codex", undefined, undefined, undefined, undefined, "cmd");
  await Promise.resolve();
  sockets[0].close();
  const [id, reconnect] = [...timers.entries()][0];
  timers.delete(id);
  reconnect();
  await new Promise((resolve) => setImmediate(resolve));
  sockets[1].open();
  finish("{}");
  assert.equal(await sent, false);
  assert.equal(service.isRequestPending("cmd"), false);
  assert.deepEqual(sockets[1].sent, []);
  service.disconnect();
});

test("a historical request receipt cannot end another turn or reset its cursor", async () => {
  const { service, sockets, events } = setup();
  service.connect();
  await Promise.resolve();
  sockets[0].open();
  let done = 0;
  service.subscribe("s", { onDone: () => done++ });
  const payload = { root_id: "root", session_key: "s" };
  service.handleMessage({ type: "session.stream", payload: {
    ...payload, event: { type: "message_chunk", event_cursor: "10:3" },
  } });
  service.handleMessage({ type: "session.done", id: "A",
    payload: { ...payload, replay: true, receipt_only: true } });
  assert.equal(service.isSessionStreaming("s"), true);
  assert.equal(done, 0);
  assert.equal(events.includes("session.done"), false);
  assert.equal(events.at(-1), "session.request.done");
  await service.markSessionReady("root", "s");
  assert.equal(sockets[0].sent.at(-1).payload.event_cursor, "10:3");
  service.handleMessage({ type: "session.done", id: "B", payload: { ...payload, replay: true } });
  assert.equal(service.isSessionStreaming("s"), false);
  assert.equal(service.getEventCursor("root", "s"), "");
  assert.equal(done, 1);
  service.disconnect();
});

test("a device revocation closes the reconnect loop until an explicit connect", async () => {
  const errors = [];
  const { service, sockets, timers } = setup({ proof: new URLSearchParams(), onError: code => errors.push(code) });
  service.connect();
  await new Promise(resolve => setImmediate(resolve));
  sockets[0].open();
  sockets[0].onclose({ code: 4003, reason: "e2ee_device_revoked", wasClean: true });
  service.ensureReconnectLoop();
  assert.deepEqual(errors, ["e2ee_device_revoked"]);
  assert.equal(timers.size, 0);
  assert.equal(sockets.length, 1);
});

test("a late decrypted completion from a replaced socket cannot clear the new stream", async () => {
  const { service, sockets, timers } = setup({ proof: new URLSearchParams() });
  const flush = () => new Promise(resolve => setImmediate(resolve));
  service.connect();
  await flush();
  sockets[0].open();
  let finish;
  service.parseWSMessage = () => new Promise(resolve => { finish = resolve; });
  sockets[0].onmessage({ data: "delayed" });
  sockets[0].close();
  const [id, reconnect] = [...timers.entries()][0];
  timers.delete(id);
  reconnect();
  await flush();
  sockets[1].open();
  const payload = { root_id: "root", session_key: "s" };
  service.handleMessage({type: "session.stream", payload: {
    ...payload, event: { type: "message_chunk", event_cursor: "10:3" },
  }});
  finish({type: "session.done", id: "old", payload});
  await flush();
  assert.equal(service.getEventCursor("root", "s"), "10:3");
  assert.equal(service.isSessionStreaming("s"), true);
  service.disconnect();
});

test("Android resume and network hints coalesce, probe a live socket and recover a dead one once", async () => {
  const { service, sockets, timers, listeners } = setup();
  const recover = listeners.get("amgo:android-check-connection");
  const nextTimer = () => {
    const [id, callback] = timers.entries().next().value;
    timers.delete(id);
    callback();
  };
  service.connect();
  await Promise.resolve();
  sockets[0].open();
  await service.sendMessage("root", "s", "pending", "chat", "codex");
  recover();
  recover();
  assert.equal(timers.size, 1);
  nextTimer();
  await Promise.resolve();
  assert.deepEqual(sockets[0].sent.map(m => m.type), ["session.message", "ping"]);
  sockets[0].readyState = 3; // Android suspended the process before onclose.
  recover();
  const [id, check] = Array.from(timers).at(-1);
  timers.delete(id);
  check();
  await Promise.resolve();
  assert.equal(sockets.length, 2);
  sockets[1].open();
  assert.deepEqual(sockets[1].sent, []);
  assert.ok(service.isRequestPending(sockets[0].sent[0].id));
  service.disconnect();
  recover();
  assert.equal(timers.size, 0);
});
