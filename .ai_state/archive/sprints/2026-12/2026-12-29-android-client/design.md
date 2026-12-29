---
sprint: "2026-12-29-android-client"
path: "Feature"
created: "2026-12-29"
req: ""
roadmap: "amgo-platform"
item: "android-client"
base_commit: "e0db600cac7a2872c84ee6972f79c679cf594dc0"
review_ignore: []
status: "active"
resume_when: "after amgo-platform/provider-profiles"
paused_stage: "review"
---

# Design — Android 原生客户端（PWA 闭环后评估实施）

## 范围基线与前置依赖

Android sprint 在 Provider sprint ship 后恢复。前置 sprint 的独立实现审查已 PASS，交付源码树为 `e0db600cac7a2872c84ee6972f79c679cf594dc0`（见 `.ai_state/archive/sprints/2026-12/2026-12-29-provider-profiles/review.json`）。本设计的 `base_commit` 字段指向该 Git tree 对象；Athena review 会将其解析为 tree，使审查包仅列出相对已交付依赖的 Android 增量。恢复时逐 blob 核验，除 Android PRD 和 Android Host smoke 测试两项 Android 写集变更外，`e0db600` 中其余 608 个非 `.ai_state` 源文件在工作区均字节一致。Server/Provider/E2EE 改动属于已完成前置切片，不是 Android sprint 新增工作；Android sprint 只改以下设计写集，不扩大服务端或 Provider 范围。

## 背景
amgo-platform/android-client 的 PWA 前置已完成。仓库已有 Capacitor Activity、节点页与共用工作台；干净检出缺少被忽略的 Cordova Gradle 和 Capacitor 资源，main.tsx 按 hostname 识别启动页会吞掉回环隧道。复用既有壳而非另写协议，置信度高。

## 方案
生成可复现的 Android 壳配置，区分本地启动页与用户选择的 Host；复用工作台和设备配对。Android 生命周期和网络恢复接入既有连接探活/回放，不主动取消或重发消息。

## 验收标准
- AC1: 干净源码安装依赖后能构建 Android debug APK；Android 启动页可切换 Host（含回环隧道），进入配对与 Agent 工作台，新建会话、流式回复、回答和取消沿用 PWA。验证: `athena run --covers AC1 -- npm --prefix web run build:android`（含 `assembleDebug`）；`athena run --covers AC1,AC2 -- node --test web/tests/android-lifecycle.smoke.test.mjs`、workbench E2E、Go 配对测试。
- AC2: 切到后台不发取消、不终止 Host；恢复时触发连接探测。连接协议在断线后由 `session.ready` 同步当前会话，未确认消息不重发。验证: `athena run --covers AC2 -- node --test web/tests/session-connection.test.mjs web/tests/workbench.e2e.test.mjs web/tests/android-lifecycle.smoke.test.mjs`；Go 重连用例。不要求在 Android 设备上执行真实断网/复网测试。

## 允许写集
Android 原生壳和构建、Web 中 Android 入口和生命周期接线、相关测试和说明。
## 不做
不改变服务端、加密协议、Provider、Relay；不发布、不推送或重启线上服务。
