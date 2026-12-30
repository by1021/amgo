---
sprint: "remove-sidebar-topup"
path: "Quick"
created: "2026-12-30"
req: "移除左侧项目栏下方的去加油横幅"
roadmap: ""
item: ""
base_commit: "e1ff57b"
review_ignore: []
---

# Design — remove-sidebar-topup

## 背景

用户要求删除项目栏下方的“去加油”横幅。App.tsx 唯一挂载点是 FileTree 的可选 footerTopContent，未传时不渲染容器，定位明确。

## 方案

移除卡片及其专用状态、事件和余额刷新，避免仅隐藏后仍有请求。保留 FileTree 通用插槽。

## 验收标准

- AC1: App 不再渲染去加油横幅、传入底部占位或触发横幅余额请求，原有更新和配置切换回调保留。
- AC2: Web TypeScript 类型检查通过。

## 允许写集

web/src/App.tsx

## 不做

不改后端、配置数据或其他侧栏操作，不部署。
