import assert from "node:assert/strict";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { setTimeout as delay } from "node:timers/promises";
import { chromium } from "playwright-core";
import { createServer } from "vite";

for (const android of [false, true]) {
  test(`${android ? "Android Host" : "Web"}: stream, answer, recover and cancel an accepted session`,
    t => checkWorkbench(t, android));
}

async function checkWorkbench(t, android) {
  const server = await createServer({ root: fileURLToPath(new URL("../", import.meta.url)), server: { host: "127.0.0.1", port: 0 } });
  await server.listen();
  const launch = () => chromium.launch({ executablePath: process.env.CHROMIUM_PATH });
  let browser;
  t.after(async () => { await browser?.close(); await server.close(); });
  browser = await launch();
  let page;
  const projects = [{ id: "alpha", display_name: "Alpha" }, { id: "beta", display_name: "Beta" }];
  const agents = [{ name: "codex", available: true, launchable: true, version: "fixture-1" }];
  const now = new Date().toISOString();
  let devices = ["mine", "other"].map(client_id => ({client_id, last_seen_at: now, created_at: now, active: true}));
  const sent = [];
  let socket;
  async function waitForMessage(type, offset = 0) {
    for (let i = 0; i < 200; i++) {
      const message = sent.slice(offset).find(m => m.type === type);
      if (message) return message;
      await delay(25);
    }
    assert.fail("No " + type);
  }
  async function openPage(storageState) {
    page = await browser.newPage({ locale: "en-US", storageState });
    page.setDefaultTimeout(30000);
    if (android) {
      await page.setViewportSize({ width: 390, height: 820 });
      await page.addInitScript(() => { window.amgoAppInfo = { getInfo: () => "{}" }; });
    }
    await page.addInitScript(() => localStorage.setItem("amgo-onboarding-state", JSON.stringify({version: 2, completedAt: "done"})));
    await page.route("**/api/**", route => {
      const path = new URL(route.request().url()).pathname;
      if (path === "/api/devices/other" && route.request().method() === "DELETE") devices = devices.slice(0, 1);
      const fixtures = {
        "/api/relay/status": { e2ee_required: false },
        "/api/dirs": projects,
        "/api/workbench/snapshot": { host: { alive: true }, projects, agents, connection: { client_id: "mine", node_id: "node" } },
        "/api/devices": devices,
        "/api/devices/other": { revoked: true },
        "/api/agents": agents,
        "/api/sessions": { items: [], total_count: 0 },
        "/api/sessions/accepted-key": {
          key: "accepted-key", root_id: "beta", type: "chat", agent: "codex", pending: true,
          exchanges: [{role: "user", content: "Please reply", timestamp: now, seq: 0}],
        },
        "/api/tree": { entries: [] },
      };
      return route.fulfill({json: fixtures[path] || []});
    });
    await page.routeWebSocket(/\/ws\?/, ws => {
      socket = ws;
      ws.onMessage(raw => sent.push(JSON.parse(raw)));
    });
    page.on("pageerror", err => console.error(err.message));
    page.on("console", msg => { if (msg.type() === "error") console.error(msg.text().slice(0,200)); });
    page.on("response", res => { if (res.status() >= 400) console.error(res.url(), res.status()); });
  }
  await openPage();
  const panel = page.getByRole("dialog", {name: "Workbench"});
  try {
    await page.goto(server.resolvedUrls.local[0]);
    const shell = page.locator('[data-onboarding="shell"]');
    const tabs = shell.locator('[data-onboarding="project-tabs"] [role=tab]');
    await shell.locator('[data-onboarding="message-input"]').waitFor();
    if (android) {
      await page.getByRole("button", {name: "Open file sidebar"}).click();
    }
    await tabs.first().waitFor();
    assert.equal(await tabs.count(), 4);
    assert.ok(await shell.locator('[data-onboarding="project-tabs"]').evaluate(el => {
      const refresh = el.closest("aside").querySelector('[data-onboarding="sidebar-refresh"]');
      return refresh.getBoundingClientRect().left - el.getBoundingClientRect().right >= 6;
    }), "leave space between project tabs and refresh");
    assert.ok(await tabs.evaluateAll(items => items.every(tab =>
      tab.scrollWidth <= tab.clientWidth + 1 || getComputedStyle(tab).textOverflow === "ellipsis"
    )), "file tabs must not paint over adjacent labels");
    if (android) {
      await shell.locator('aside[data-drawer-touch=left]').evaluate(el => Promise.all(el.getAnimations().map(a => a.finished)));
      await page.mouse.click(380, 240);
      await tabs.first().waitFor({state: "hidden"});
      await page.getByRole("button", {name: "Open session sidebar"}).click();
      const sessionDrawer = shell.locator('aside[data-drawer-touch=right]');
      await sessionDrawer.getByText("Sessions", {exact: true}).waitFor();
      await page.mouse.click(10, 240);
      await sessionDrawer.waitFor({state: "hidden"});
    } else {
      await page.getByRole("button", {name: "Collapse File sidebar"}).click();
      await tabs.first().waitFor({state: "hidden"});
      await page.getByRole("button", {name: "Expand File sidebar"}).click();
      await tabs.first().waitFor();
      const desktop = page.viewportSize();
      await page.setViewportSize({width: 800, height: 680});
      const menuButton = shell.locator('[data-onboarding="sidebar-menu"]');
      await menuButton.click();
      const menu = shell.locator('[role="group"]:has([data-menu-action="add-project"])').first();
      await menu.waitFor();
      assert.ok(await menu.evaluate(el => {
        const panel = el.getBoundingClientRect();
        const rail = el.closest("aside").getBoundingClientRect();
        return panel.left >= rail.left && panel.right <= rail.right;
      }), "tablet settings panel must fit its sidebar");
      await menuButton.click();
      await page.setViewportSize(desktop);
    }
    const canvas = () => shell.evaluate(el => getComputedStyle(el).background);
    await page.emulateMedia({colorScheme: "light"});
    const light = await canvas();
    assert.match(light, /gradient/);
    await page.emulateMedia({colorScheme: "dark"});
    assert.notEqual(await canvas(), light);
    assert.ok(await shell.locator('[data-onboarding="send-action"]').evaluate(el => {
      const r = el.getBoundingClientRect();
      return r.width > 0 && r.right <= innerWidth && r.bottom <= innerHeight;
    }));
    await page.emulateMedia({colorScheme: "light"});
    await page.getByRole("button", {name: "Workbench", exact: true}).click();
    await panel.getByText("This device").waitFor();
    assert.equal(await panel.getByText("Revoke").count(), 1);
    page.once("dialog", prompt => prompt.accept());
    await panel.getByText("Revoke").click();
    await panel.getByText("other", {exact: false}).waitFor({ state: "hidden" });
    assert.equal(devices.length, 1);
    await panel.getByText("Beta").locator("..").getByText("New session").click();
    const input = page.locator('[data-onboarding="action-bar"] [contenteditable=true]').first();
    await input.fill("Please reply");
    const send = page.locator('[data-onboarding="send-action"]');
    await send.click();
    const message = await waitForMessage("session.message");
    assert.equal(message.payload.root_id, "beta");
    assert.equal(message.payload.session_key, undefined);
    const key = { session_key: "accepted-key", root_id: "beta" };
    socket.send(JSON.stringify({type: "session.accepted", id: message.id, payload: {...key, request_id: message.id, timestamp: now}}));
    socket.send(JSON.stringify({type: "session.stream", payload: {...key, event: {type: "message_chunk", data: {content: "Streamed reply"}, event_cursor: "1:1"}}}));
    await page.getByText("Streamed reply", {exact: false}).first().waitFor();
    socket.send(JSON.stringify({type: "session.stream", payload: {...key, event: {
      type: "tool_call", data: {kind: "ask_user", status: "running", callId: "request-1",
        meta: {questions: [{question: "First question?"}, {question: "Second question?"}]}},
    }}}));
    const answers = page.getByPlaceholder("Enter an answer...");
    await answers.nth(0).fill("Allow");
    await answers.nth(1).fill("Once");
    await page.getByRole("button", {name: "Submit answer"}).click();
    const answer = await waitForMessage("session.answer_question");
    assert.equal(answer.payload.tool_use_id, "request-1");
    assert.deepEqual(answer.payload.answers, {q_0: "Allow", q_1: "Once"});

    const offset = sent.length;
    assert.equal(new URL(page.url()).searchParams.get("session"), key.session_key);
    await page.reload();
    assert.equal((await waitForMessage("session.ready", offset)).payload.session_key, key.session_key);
    socket.send(JSON.stringify({type: "session.stream", payload: {...key, event: {type: "message_chunk", data: {content: "After reload"}}}}));
    await page.getByText("After reload", {exact: false}).first().waitFor();
    if (android) {
      const beforeResume = sent.length;
      await page.evaluate(() => {
        let resumed = false;
        document.addEventListener("resume", () => { resumed = true; }, { once: true });
        window.Capacitor.triggerEvent("resume", "document");
        if (!resumed) throw new Error("missing native resume");
        window.dispatchEvent(new Event("amgo:android-check-connection"));
      });
      const ping = await waitForMessage("ping", beforeResume);
      socket.send(JSON.stringify({ type: "pong", id: ping.id }));
      assert.equal(sent.slice(beforeResume).some(m => m.type === "session.cancel"), false);
    }
    const reconnectOffset = sent.length;
    await socket.close({code: 1001, reason: "network interrupted"});
    assert.equal((await waitForMessage("session.ready", reconnectOffset)).payload.session_key, key.session_key);
    socket.send(JSON.stringify({type: "session.stream", payload: {...key, event: {type: "message_chunk", data: {content: "After reconnect"}}}}));
    await page.getByText("After reconnect", {exact: false}).first().waitFor();
    const restartOffset = sent.length;
    const resumeURL = page.url();
    const storage = await page.context().storageState();
    await browser.close();
    browser = await launch();
    await openPage(storage);
    await page.goto(resumeURL);
    assert.equal((await waitForMessage("session.ready", restartOffset)).payload.session_key, key.session_key);
    socket.send(JSON.stringify({type: "session.stream", payload: {...key, event: {type: "message_chunk", data: {content: "After restart"}}}}));
    await page.getByText("After restart", {exact: false}).first().waitFor();
    await page.locator('[data-onboarding="send-action"]').click();
    assert.equal((await waitForMessage("session.cancel")).payload.session_key, key.session_key);
    assert.equal(sent.filter(m => m.type === "session.message").length, 1);
  } catch (err) {
    console.error(page.url(), "UI:", (await page.locator("body").innerText()).slice(-900), sent.map(m => m.type));
    throw err;
  }
}
