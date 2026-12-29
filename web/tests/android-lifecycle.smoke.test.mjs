import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import test from "node:test";
import { setTimeout as delay } from "node:timers/promises";
import { chromium } from "playwright-core";
const ADB = process.env.ADB || "adb";
const CDP = process.env.ANDROID_CDP || "http://127.0.0.1:19222";
const adb = (...args) => execFileSync(ADB, ["shell", ...args], { encoding: "utf8" }).trim();
test("Android Activity resume keeps the WebView alive and emits a connection probe", async () => {
  const browser = await chromium.connectOverCDP(CDP, { noDefaults: true });
  const context = browser.contexts()[0]; const page = context.pages()[0] ?? await context.newPage(); page.setDefaultTimeout(12_000);
  try {
    await page.goto("http://localhost/", { waitUntil: "domcontentloaded" });
    const launcherURL = page.url();
    await page.evaluate(() => { window.__androidLifecycleChecks = 0; window.addEventListener("amgo:android-check-connection", () => window.__androidLifecycleChecks++); });
    adb("input", "keyevent", "KEYCODE_HOME"); await delay(500); adb("am", "start", "-n", "com.amgo.app/.MainActivity"); await delay(900);
    assert.notEqual(adb("pidof", "com.amgo.app"), ""); assert.equal(page.url(), launcherURL);
    assert.ok(await page.evaluate(() => window.__androidLifecycleChecks >= 1));
  } finally { await browser.close(); }
});
