import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import test from "node:test";

const service = await readFile(new URL("../src/services/agentConfig.ts", import.meta.url), "utf8");
const tree = await readFile(new URL("../src/components/FileTree.tsx", import.meta.url), "utf8");
const zh = await readFile(new URL("../src/i18n/locales/zh-CN.ts", import.meta.url), "utf8");
const en = await readFile(new URL("../src/i18n/locales/en-US.ts", import.meta.url), "utf8");

test("provider edit uses protected PUT and permits retaining a stored key", () => {
  assert.match(service, /updateAgentAPIProvider[\s\S]*?method: "PUT"[\s\S]*?apiKey: input\.apiKey \|\| ""/);
  assert.match(tree, /if \(editingAgentAPIProviderID\)[\s\S]*?updateAgentAPIProvider\(/);
  assert.match(tree, /!agentAPIProviderAPIKey\.trim\(\) && !editingAgentAPIProviderID/);
  assert.match(tree, /onEditAPIProvider\(item, false\)/);
});

test("provider copy creates a new profile and never copies the hidden API key", () => {
  assert.match(tree, /onEditAPIProvider\(item, true\)/);
  assert.match(tree, /setAgentAPIProviderAPIKey\(""\)/);
  assert.match(tree, /duplicate \? "" : provider\.id/);
  assert.match(tree, /agentConfig\.copySuffix/);
});

test("provider edit and copy actions have localized accessible labels", () => {
  for (const source of [zh, en]) {
    assert.match(source, /agentConfig\.editAPIProvider/);
    assert.match(source, /agentConfig\.copyAPIProvider/);
    assert.match(source, /agentConfig\.apiKeyKeepHint/);
  }
});
