---
sprint: "install-amgo-104-mist"
path: "Quick"
created: "2026-12-30"
req: ".ai_state/.runtime/install-amgo-104-mist.md"
roadmap: ""
item: ""
base_commit: "e1ff57b"
review_ignore: []
---

# Design — install-amgo-104-mist

## 背景

为验证本次默认浅色与雾蓝色主题改动，重新构建当前工作树的 Android debug APK，并覆盖安装到已连接的 `192.168.10.104:5555`；需求见 `.ai_state/.runtime/install-amgo-104-mist.md`。

## 方案

使用 `web` 的 `build:android` 生成同源 APK，显式提供递增版本名/版本号以支持未提交工作树的覆盖升级；仅对目标设备执行 `adb install -r`，不卸载、不清空数据，然后启动主 Activity 并核对包版本、进程和 APK 哈希。

## 验收标准

<!-- 每行一条，行首 `- ACn: <可观测结果>`；验证方式写成 `验证: athena run --covers ACn -- <命令>`。
- AC1: 当前工作树 Android APK 构建成功，`com.amgo.app` 签名有效，版本号为 10008；验证: `athena run --covers AC1 -- node --test .ai_state/.runtime/install-amgo-104-mist.test.cjs`。
- AC2: `192.168.10.104:5555` 覆盖安装成功且未卸载，设备上的 APK 哈希与本地构建一致，主 Activity 在前台运行；验证: `athena run --covers AC2 -- node --test .ai_state/.runtime/install-amgo-104-mist.test.cjs`。
-->

## 允许写集

- `.ai_state/.runtime/install-amgo-104-mist.test.cjs`
- `web/build/android/`
- `android/app/build/outputs/apk/debug/app-debug.apk`
- 目标设备 `192.168.10.104:5555` 上的 `com.amgo.app`

## 不做
