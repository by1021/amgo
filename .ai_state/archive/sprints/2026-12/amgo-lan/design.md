---
sprint: "amgo-lan"
path: "Quick"
created: "2026-12-30"
req: ".ai_state/.runtime/amgo-lan.md"
roadmap: ""
item: ""
base_commit: "e1ff57b"
review_ignore: []
---

# Design — amgo-lan

## 背景

用户明确要求重部署并开启局域网。192.168.10.104 为实际 LAN 接口，服务当前只绑定 127.0.0.1，Android WebView 使用 WebCrypto 要求 HTTPS 安全上下文。采用双本机与 LAN 监听 + 仅允许回环及 192.168.10.0/24 入站 + TLS + E2EE 配对，而非不加密暴露。

## 方案

重建安装同一当前提交，生成/启用 E2EE 配对配置及 TLS 证书；systemd 监听 0.0.0.0:9881；nftables 只放行回环及 192.168.10.0/24 对 9881 的入站，禁用 relay。验证本机与 Android 可达、HTTPS 健康检查和受保护 API、WebView 配对/工作台。保留用户及现有 Android 数据。

## 验收标准

- AC1: systemd 使用当前构建版本，enabled/active，同时监听 127.0.0.1:9881 与 LAN 接口 192.168.10.104:9881，TLS 和 E2EE 均启用。
- AC2: 宿主机及 Android 可经 HTTPS 获取健康页和 Web；Android 完成配对并访问受保护 workbench API。

验证: athena run --covers AC1,AC2 -- <runtime checks>

## 允许写集

Athena 记录、amgo 构建/安装产物、system amgo.service、当前用户 amgo TLS/E2EE 配置、运行日志、目标 Android 的 amgo 节点连接项。

## 不做

端口专属防火墙限制非 LAN 入站，不开放 relay/公网，不删除其他应用数据或 Android amgo 本地设置，不重新打包 APK（当前版本就是源码当前版本）。
