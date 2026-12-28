import assert from "node:assert/strict";
import fs from "node:fs";

for (const name of ["README.md", "README.zh.md"]) {
  const content = fs.readFileSync(new URL(`../../${name}`, import.meta.url), "utf8");
  assert.match(content, /^# amgo\s/m, `${name} must identify amgo`);
  assert.match(content, /快速开始|Quick start/i, `${name} must have a quick-start section`);
  assert.match(content, /构建|build/i, `${name} must document development/build steps`);
  assert.match(content, /LICENSE/i, `${name} must link license information`);
  assert.doesNotMatch(content, /mindfs|other project|other product|项目比较|与.+对比/i,
    `${name} must stand on its own`);
}

console.log("README identity and coverage checks passed");
