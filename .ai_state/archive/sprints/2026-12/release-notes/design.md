---
sprint: "release-notes"
path: "Quick"
created: "2026-12-28"
req: "docs/requirements/amgo-remote-agent-platform.md"
roadmap: ""
item: ""
base_commit: "1bb9345"
review_ignore: []
---

# Design — release-notes

## 背景

现有 `release-notes.md` 是 MindFS 的历史版本记录，与当前 amgo 仓库身份及实现状态不符。按当前源码、README 和架构基线重建一份 amgo 开发基线说明；不把路线图中的未实现目标写成已交付功能，也不改动发布版本或执行发布。

## 方案

仅重写 `release-notes.md`，记录当前可验证的服务端/CLI、Web/PWA、现存 Agent runtime、部署入口及数据兼容边界。保留发布工具要求的 `# amgo vX.Y.Z` 首行格式，用草稿提示明确尚未正式发布；不沿用 MindFS 旧版本号。

## 验收标准

- AC1: `release-notes.md` 描述与当前 amgo 项目一致，MindFS 旧版本历史不再作为 amgo 发布记录出现；未实现路线图目标明确不冒充已交付。验证: `athena run --covers AC1 -- grep -nE 'MindFS v0\.|未发布|路线图|当前开发基线' release-notes.md`
- AC2: 首行保持 Makefile 可识别的 amgo 语义版本标题格式，并明确内容尚未正式发布。验证: `athena run --covers AC2 -- sh -c 'head -1 release-notes.md | grep -Eq "^# amgo v?[0-9]+(\.[0-9]+){1,3}" && grep -q "尚未正式发布" release-notes.md'`

## 允许写集

- `release-notes.md`
- 本 sprint design/evidence/log 状态文件

## 不做

- 不发布 GitHub Release、不创建 tag、不提交或推送。
- 不改 README、代码、项目版本或 `.ai_state` 中其他 sprint。
