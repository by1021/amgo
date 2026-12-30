---
sprint: "redeploy-amgo-web-default-theme"
path: "Quick"
created: "2026-12-30"
req: ".ai_state/.runtime/redeploy-amgo-web-default-theme.md"
roadmap: ""
item: ""
base_commit: "e1ff57b"
review_ignore: []
---

# Design — redeploy-amgo-web-default-theme

## 背景

当前 `9881` systemd 服务仍运行旧安装包，直接访问拿到旧 CSS；需求见 `.ai_state/.runtime/redeploy-amgo-web-default-theme.md`。

## 方案

按当前工作树重新构建 Web 与 Go 二进制，安装到 `/root/.local`，重启现有 `amgo.service`，再通过 HTTPS 检查首页入口资源、服务 PID 和主题资源标记。保留现有 TLS/E2EE 配置与用户数据。

## 验收标准

- AC1: `/root/.local/bin/amgo` 与安装 Web 资源来自当前工作树构建，入口 CSS 包含 `data-theme="mist"` 主题且默认回退代码为 `light`；验证: `athena run --covers AC1 -- node --test .ai_state/.runtime/redeploy-amgo-web-default-theme.test.cjs`。
- AC2: `amgo.service` 重启后 active/enabled，HTTPS `https://192.168.10.104:9881/?root=amgo` 返回 200，入口 CSS/JS 可加载；验证: `athena run --covers AC2 -- node --test .ai_state/.runtime/redeploy-amgo-web-default-theme.test.cjs`。

## 允许写集

- `/root/.local/bin/amgo`
- `/root/.local/share/amgo/web/`
- `web/index.html`（启动脚本主题白名单与主题色）
- `/etc/systemd/system/amgo.service`（仅重启，不改配置）
- `.ai_state/.runtime/redeploy-amgo-web-default-theme.test.cjs`

## 不做
