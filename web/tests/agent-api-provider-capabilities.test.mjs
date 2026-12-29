import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import test from "node:test";

const tree = await readFile(new URL("../src/components/FileTree.tsx", import.meta.url), "utf8");
const agents = await readFile(new URL("../src/services/agents.ts", import.meta.url), "utf8");
const api = await readFile(new URL("../../server/internal/api/agent_api_provider.go", import.meta.url), "utf8");
const zh = await readFile(new URL("../src/i18n/locales/zh-CN.ts", import.meta.url), "utf8");

test("provider modes, unsupported reason, target preview and session note are explicit", () => {
  assert.match(api, /func apiProviderMode[\s\S]*?"unsupported"[\s\S]*?"coexist"[\s\S]*?"switch"/);
  assert.match(agents, /api_provider_mode\?: "switch" \| "coexist" \| "unsupported"/);
  assert.match(tree, /agentConfig\.providerUnsupported/);
  assert.match(tree, /agentConfig\.providerPreview/);
  assert.match(tree, /agentConfig\.providerSessionNote/);
  assert.match(zh, /agentConfig\.providerCurrentSelection/);
});
