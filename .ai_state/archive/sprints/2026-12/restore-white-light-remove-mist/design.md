---
sprint: "restore-white-light-remove-mist"
path: "Bugfix"
created: "2026-12-30"
req: "docs/requirements/amgo-appearance-default-mist-blue.md"
roadmap: ""
item: ""
base_commit: "e1ff57b"
repro_test: ""
review_ignore: []
---

# Bugfix — restore-white-light-remove-mist

## 当前行为

用户报告页面仍呈雾蓝色。当前浅色模式的基础背景为灰白色，工作台还叠加蓝色渐变，且 `mist` 主题仍存在于选择器和 CSS 中；仅把旧设置迁移到 `light` 并未恢复原来的纯白主界面。复现测试：`.ai_state/.runtime/redeploy-amgo-web-default-theme.test.cjs`。

## 期望行为

默认浅色模式恢复为原始白色主界面；彻底移除雾蓝色主题及其可选入口；浏览器中历史 `mist` 偏好能兼容迁移为 `light`。构建部署后通过 HTTPS 实际服务验证。

## 不变行为

保留深色主题、主题持久化及主题切换；不更改用户数据、TLS/E2EE 配置或服务监听配置，只更新构建资源并重启现有服务。

## 验收标准

- AC1: 源码构建的浅色模式主背景为纯白且无雾蓝色 palette、菜单选项或主题循环项；旧 `mist` 存储值迁移为 `light`，深色主题仍可用；验证：`athena run --covers AC1 -- node --test .ai_state/.runtime/redeploy-amgo-web-default-theme.test.cjs`。
- AC2: 安装到 `/root/.local` 的资源来自当前构建，`amgo.service` active/enabled，HTTPS 首页及入口 CSS/JS 返回 200，浏览器实际渲染的浅色主界面背景为白色且主题选择中不含雾蓝色；验证：`athena run --covers AC2 -- node --test .ai_state/.runtime/redeploy-amgo-web-default-theme.test.cjs`。
