---
sprint: "redeploy-amgo-web-default-theme-light-preload"
path: "Quick"
created: "2026-12-30"
req: ".ai_state/.runtime/redeploy-amgo-web-default-theme.md"
roadmap: ""
item: ""
base_commit: "e1ff57b"
review_ignore: []
---

# Design — redeploy-amgo-web-default-theme-light-preload

## 背景

直接访问尚受系统启动脚本影响：初始值仍是 `system`，设备偏好深色时会先挂暗色主题再由 React 回退为浅色；这里把无偏好启动路径也改为明确浅色。

## 方案

将 `web/index.html` 的同步主题启动脚本默认值设为 `light`，保留显式保存的其他主题（含 `mist`）。构建、安装并重启服务后跑入口资源探测。

## 验收标准

<!-- 每行一条，行首 `- ACn: <可观测结果>`；验证方式写成 `验证: athena run --covers ACn -- <命令>`。
- AC1: 安装 HTML 无保存偏好时同步初始化为 `light`；旧版遗留的 `mist` 默认值仅迁移一次为 `light`，迁移后用户仍可再次显式选择 `mist`；服务重启后首页与 CSS/JS 资源均为 200；验证: `athena run --covers AC1 -- node --test .ai_state/.runtime/redeploy-amgo-web-default-theme.test.cjs`。
-->

## 允许写集

- `web/index.html`
- `.ai_state/.runtime/redeploy-amgo-web-default-theme.test.cjs`
- `/root/.local/bin/amgo`
- `/root/.local/share/amgo/web/`
- `/etc/systemd/system/amgo.service`（仅重启）

## 不做
