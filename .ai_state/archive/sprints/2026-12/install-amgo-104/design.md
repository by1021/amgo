---
sprint: "install-amgo-104"
path: "Quick"
created: "2026-12-29"
req: ".ai_state/.runtime/install-amgo-104.md"
roadmap: ""
item: ""
base_commit: "e1ff57b"
review_ignore: []
---

# Design — install-amgo-104

## 背景

ADB 目标 192.168.10.104:5555 现有版本 10005，本地 APK 10006，当前源码 e1ff57b 含工作台变更，选同源重建后覆盖升级（高置信）。

## 方案

用 web/package.json 的 build:android 及 android/app/build.gradle 生成当前提交的 debug APK，验证签名后定向安装并启动。

## 验收标准

- AC1: com.amgo.app 新 APK 签名有效，版本与 e1ff57b 一致。
- AC2: 指定设备覆盖安装成功，APK 哈希匹配，首次安装时间不变，主界面可启动。

验证: athena run --covers AC1,AC2 -- node --test .ai_state/.runtime/install-amgo-104.test.cjs

## 允许写集

Athena 记录、Android 和 Web 构建产物、目标设备的 amgo 应用更新。

## 不做

不卸载、不清空应用数据、不改服务网络配置、不发布。
