import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import test from "node:test";
import { setTimeout as delay } from "node:timers/promises";
import { chromium } from "playwright-core";
import { fixtureURL, startFixture } from "./testdata/android-host.mjs";

const CDP = process.env.ANDROID_CDP || "http://127.0.0.1:19222";
const pairing = process.env.ANDROID_PAIRING_FIXTURE === "1";
const HOST_URL = pairing ? fixtureURL : process.env.ANDROID_HOST_URL;
const HOST_NAME = `amgo-android-smoke-${Date.now()}`;

test(pairing ? "Android WebView pairs via E2EE, opens Workbench and streams a new ACP session"
  : "Android WebView opens a configured Host and loads its live workbench", {
  skip: !HOST_URL && "Set ANDROID_HOST_URL or ANDROID_PAIRING_FIXTURE=1",
}, async t => {
  const fixture = pairing && await startFixture(t);
  const browser = await chromium.connectOverCDP(CDP, { noDefaults: true });
  t.after(() => browser.close());
  const page = browser.contexts()[0].pages()[0];
  assert.ok(page, "Start the Android app before running the smoke test");
  page.setDefaultTimeout(12_000);
  const launcherURL = "http://localhost/";
  let createdHost = false;
  try {
    await page.goto(launcherURL);
    const add = page.getByRole("button", { name: "+" });
    await add.waitFor();
    const link = page.getByRole("link").filter({ has: page.getByText(HOST_URL, { exact: true }) });
    if (!await link.count()) {
      await add.click();
      await page.getByPlaceholder("节点名称").fill(HOST_NAME);
      await page.getByPlaceholder(/节点 url/).fill(HOST_URL);
      await page.getByRole("button", { name: "保存" }).click();
      createdHost = true;
    }
    await link.click({ force: true });
    await page.waitForURL(url => url.origin === new URL(HOST_URL).origin);
    if (fixture) return await checkPairing(page, fixture);
    await page.getByText("创建新会话...", { exact: true }).waitFor();
    const snapshot = await page.evaluate(async () => {
      const response = await fetch(`/api/workbench/snapshot${window.location.search}`);
      return { status: response.status, body: await response.json() };
    });
    assert.equal(snapshot.status, 200);
    assert.ok(snapshot.body.host?.alive, "live Host snapshot should report an active Host");
  } finally {
    if (fixture && new URL(page.url()).origin === fixtureURL) {
      await page.evaluate(node => {
        localStorage.removeItem("amgo.e2ee.secret." + node);
        localStorage.removeItem("amgo.e2ee.device." + node);
      }, fixture.node);
    }
    if (new URL(page.url()).origin !== new URL(launcherURL).origin) await page.goto(launcherURL);
    if (createdHost) {
      const remove = page.getByRole("button", { name: `删除 ${HOST_NAME}`, exact: true });
      await remove.click({ force: true });
      await remove.waitFor({ state: "detached" });
    }
  }
});

async function checkPairing(page, fixture) {
  assert.match(await page.evaluate(() => navigator.userAgent), /Android.*wv\b/);
  const input = page.getByPlaceholder(/输入终端中显示的端到端配对码/);
  await input.waitFor();
  const before = await page.evaluate(async () => {
    const status = await (await fetch("/api/relay/status")).json();
    const snapshot = await fetch("/api/workbench/snapshot");
    return [status.e2ee_required, status.e2ee_node_id, snapshot.status];
  });
  assert.deepEqual(before, [true, fixture.node, 401]);
  await input.fill(fixture.code);
  const [opened] = await Promise.all([
    page.waitForResponse(fixtureURL + "/api/e2ee/open*"),
    page.getByRole("button", { name: "继续", exact: true }).click(),
  ]);
  assert.equal(opened.status(), 200);
  await input.waitFor({ state: "hidden" });
  const [snapshot] = await Promise.all([
    page.waitForResponse(fixtureURL + "/api/workbench/snapshot*"),
    page.getByRole("button", { name: "工作台", exact: true }).click(),
  ]);
  assert.equal(snapshot.status(), 200);
  assert.equal(await snapshot.headerValue("x-amgo-e2ee"), "1");
  const panel = page.getByRole("dialog", { name: "工作台" });
  await panel.getByText("Host · " + fixture.node).waitFor();
  await panel.getByText("在线", { exact: false }).waitFor();
  await panel.getByText("当前设备", { exact: true }).waitFor();
  await panel.getByText("fixture", { exact: true }).waitFor();
  console.log("Android WebView: unpaired snapshot 401 → E2EE open 200 → encrypted snapshot 200; current device online");
  const project = panel.getByRole("button", { name: "AndroidSmoke" });
  await project.locator("..").getByRole("button", { name: "新建会话" }).click();
  await panel.waitFor({ state: "hidden" });
  fixture.release("first");
  await page.locator('[data-onboarding="action-bar"] [contenteditable=true]').first().fill("Android smoke");
  await page.locator('[data-onboarding="send-action"]').click();
  await page.waitForURL(url => !!url.searchParams.get("session"));
  await page.getByText("first", { exact: true }).first().waitFor();
  const session = new URL(page.url()).searchParams.get("session");
  const adb = (...args) => execFileSync(process.env.ADB || "adb", ["shell", ...args]);
  await page.evaluate(() => {
    window.__resumeProbes = 0;
    window.addEventListener("amgo:android-check-connection", () => window.__resumeProbes++);
  });
  adb("input", "keyevent", "KEYCODE_HOME");
  try {
    await delay(500);
    fixture.release("offline");
  } finally {
    adb("am", "start", "-n", "com.amgo.app/.MainActivity");
  }
  await page.waitForFunction(() => window.__resumeProbes > 0);
  assert.equal(new URL(page.url()).searchParams.get("session"), session);
  fixture.release("live", "finish");
  await page.getByText("firstofflinelive", { exact: true }).first().waitFor();
  assert.equal(fixture.calls(), "prompt\n");
  console.log("AndroidSmoke: accepted session survived Home/resume, probe observed, first and final chunks rendered, ACP prompt count = 1");
}
