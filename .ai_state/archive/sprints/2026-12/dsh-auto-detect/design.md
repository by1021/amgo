---
sprint: "dsh-auto-detect"
path: "Feature"
created: "2026-12-30"
req: ".ai_state/.runtime/dsh-auto-detect.md"
roadmap: ""
item: ""
base_commit: "e1ff57b"
review_ignore:
  - web/index.html
  - web/src/App.tsx
  - web/src/index.css
  - web/src/layout/workbench.css
  - web/src/services/appearance.ts
  - docs/requirements/amgo-appearance-default-mist-blue.md
---

# Design — dsh-auto-detect

## 背景

Debian 已安装 dsh，但旧的 amgo 配置强制走 dsh --profile amgo-acp；该 profile 插件安装因 dsh 版本依赖不兼容而失败，导致 ACP peer disconnected。@openma/deepseek-harness-acp 提供独立 dsh-acp 入口并自带 runtime 获取/缓存逻辑。

## 方案

配置加载时自动优先解析 dsh-acp；存在时清除旧 profile 参数，使用独立 ACP 入口，Pool 不再为该入口写 dsh profile。无 dsh-acp 时保留旧 dsh --profile amgo-acp 兼容路径。更新默认安装/更新命令和诊断信息，增加单测覆盖自动选择与 profile 分支。

## 验收标准

- AC1: 存在 dsh-acp 时，dsh 定义自动使用 dsh-acp 且不携带旧 profile 参数；不存在时保留 legacy dsh profile 行为。
- AC2: 自动选择的 dsh-acp 可通过 amgo ACP 探测并返回 available 或明确的运行时错误，不再出现 profile 不存在导致的 peer disconnected。
- AC3: Web/Go 相关测试通过，Debian 部署后 amgo --agents 显示 dsh 已安装并可探测。

## 允许写集

agents.json
server/internal/agent/config.go
server/internal/agent/pool.go
server/internal/agent/connector.go
server/internal/agent/*_test.go
.ai_state

## 不做

不修改 dsh 本体、不绕过 dsh 版本安全检查、不伪造 API 登录状态。
