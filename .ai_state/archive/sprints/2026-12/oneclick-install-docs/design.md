---
sprint: "oneclick-install-docs"
path: "Feature"
created: "2026-12-28"
req: "/tmp/amgo-oneclick-install-req.md"
roadmap: ""
item: ""
base_commit: "42bf03a"
review_ignore: []
---

# Design — oneclick-install-docs

## 背景

现有 README 的 Release 一键安装只列 Linux/macOS，Windows 虽有 PowerShell 安装器但命令需要先下载保存。此次按请求补齐 Windows 单行命令，并使中文主文档与英文文档的平台、参数和提示一致。

## 方案

保留现有平台安装脚本和发行流程：Unix 使用 `curl | bash`，Windows 使用 PowerShell `irm | iex`；需要参数时提供保存脚本后传参的命令。中文文档写完整步骤，英文文档同步精简等价内容，并在英文 README 指向中文主文档。

## 验收标准

- AC1: README.zh.md 和 README.md 均提供 Windows、Linux/macOS 的单行 Release 安装命令，且附可用的固定版本/自定义仓库方式。
- AC2: 两份 README 的平台支持、默认安装路径、启动/检查和卸载语义一致；中文说明完整且明确为主文档。
- AC3: 文档命令/脚本引用与现有 `scripts/install.ps1`、`scripts/install.sh` 一致，静态文档检查、Go 测试和 diff whitespace 检查通过。

## 允许写集

- `README.md`
- `README.zh.md`
- `scripts/install.ps1`
- `.ai_state/sprints/oneclick-install-docs/design.md`

## 不做

- 不改 Release 工作流、版本发布或安装脚本的运行逻辑。
