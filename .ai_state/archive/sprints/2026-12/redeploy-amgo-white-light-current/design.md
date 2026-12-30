---
sprint: "redeploy-amgo-white-light-current"
path: "Quick"
created: "2026-12-30"
req: ".ai_state/.runtime/redeploy-amgo-web-default-theme.md"
roadmap: ""
item: ""
base_commit: "e1ff57b"
review_ignore: []
---

# Design — redeploy-amgo-white-light-current

## 背景

按用户要求重新部署当前工作树到现有 amgo LAN 服务，确认首页与入口资源已更新且服务恢复正常。

## 方案

构建并安装到 `/root/.local`，重启现有 `amgo.service`，用服务状态、HTTPS 首页与静态资源请求及主题初始化代码测试验证。不改用户数据与 TLS/E2EE 配置。

## 验收标准

<!-- 每行一条，行首 `- ACn: <可观测结果>`；验证方式写成 `验证: athena run --covers ACn -- <命令>`。
- AC1: 已安装资源包含白色浅色默认与旧 `mist` 值一次迁移逻辑，服务 active/enabled，HTTPS 首页及 CSS/JS 均返回 200；验证: `athena run --covers AC1 -- node --test .ai_state/.runtime/redeploy-amgo-web-default-theme.test.cjs`。
-->

## 允许写集

- `/root/.local/bin/amgo`
- `/root/.local/share/amgo/web/`
- `/etc/systemd/system/amgo.service`（仅重启）
- `.ai_state/.runtime/redeploy-amgo-web-default-theme.test.cjs`

## 不做
