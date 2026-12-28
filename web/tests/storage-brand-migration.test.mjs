import assert from "node:assert/strict";
import fs from "node:fs";
import ts from "typescript";
import vm from "node:vm";

const source = fs.readFileSync("src/services/storage.ts", "utf8");
const compiled = ts.transpileModule(source, {
  compilerOptions: { target: ts.ScriptTarget.ES2020, module: ts.ModuleKind.CommonJS },
}).outputText;

function load(seed = {}) {
  const values = new Map(Object.entries(seed));
  const localStorage = {
    getItem: key => values.get(key) ?? null,
    setItem: (key, value) => values.set(key, String(value)),
    removeItem: key => values.delete(key),
  };
  const sandbox = { exports: {}, module: { exports: {} }, window: { localStorage } };
  vm.runInNewContext(compiled, sandbox);
  return { api: sandbox.exports, values };
}

const migrated = load({
  mindfs_token: "saved-token",
  mindfs_api_base_url: "https://agent.example",
  mindfs_ws_base_url: "wss://agent.example/ws",
  mindfs_launcher_nodes: JSON.stringify([{ id: "n1", name: "node", url: "https://node.example", createdAt: "now" }]),
});
assert.equal(migrated.api.getStoredToken(), "saved-token");
assert.equal(migrated.values.get("amgo_token"), "saved-token");
assert.equal(migrated.values.has("mindfs_token"), false);
assert.equal(migrated.api.getStoredApiBaseURL(), "https://agent.example");
assert.equal(migrated.api.getStoredWsBaseURL(), "wss://agent.example/ws");
assert.equal(migrated.api.getStoredLauncherNodes()[0].id, "n1");

const cleared = load({ mindfs_token: "old-token" });
cleared.api.clearStoredToken();
assert.equal(cleared.values.has("mindfs_token"), false);
assert.equal(cleared.values.has("amgo_token"), false);

const legacyKeyPairs = [
  ["amgo-multi-project-session-list", "mindfs-multi-project-session-list"],
  ["amgo.relay.last_node_id", "mindfs.relay.last_node_id"],
  ["amgo-tree-sort-mode", "mindfs-tree-sort-mode"],
  ["amgo-directory-sort-overrides", "mindfs-directory-sort-overrides"],
  ["amgo-file-scroll-positions", "mindfs-file-scroll-positions"],
  ["amgo-last-root-id", "mindfs-last-root-id"],
  ["amgo-git-status-expanded", "mindfs-git-status-expanded"],
  ["amgo-git-history-expanded", "mindfs-git-history-expanded"],
  ["amgo-task-template-selection", "mindfs-task-template-selection"],
  ["amgo-mobile-enter-key-sends", "mindfs-mobile-enter-key-sends"],
  ["amgo-sidebars-swapped", "mindfs-sidebars-swapped"],
  ["amgo-git-diff-side-by-side", "mindfs-git-diff-side-by-side"],
  ["amgo-task-create-worktree-pref", "mindfs-task-create-worktree-pref"],
  ["amgo-main-content-view", "mindfs-main-content-view"],
  ["amgo-default-main-content-view", "mindfs-default-main-content-view"],
];
for (const [currentKey, legacyKey] of legacyKeyPairs) {
  const state = load({ [legacyKey]: `value:${currentKey}` });
  assert.equal(state.api.getStoredString(currentKey), `value:${currentKey}`);
  assert.equal(state.values.get(currentKey), `value:${currentKey}`);
  assert.equal(state.values.has(legacyKey), false);

  const currentWins = load({ [currentKey]: "amgo-value", [legacyKey]: "legacy-value" });
  assert.equal(currentWins.api.getStoredString(currentKey), "amgo-value");
  assert.equal(currentWins.values.get(legacyKey), "legacy-value");
}

console.log("legacy localStorage migration passed");
