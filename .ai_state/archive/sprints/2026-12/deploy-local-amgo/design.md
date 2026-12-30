---
sprint: "deploy-local-amgo"
path: "Quick"
created: "2026-12-29"
req: ".ai_state/.runtime/deploy-local-amgo.md"
roadmap: ""
item: ""
base_commit: "e1ff57b"
review_ignore: []
---

# Design — deploy-local-amgo

## 背景

按 README.zh.md 本机部署当前源码。9881 空闲，用户级 systemd 总线不可用，系统级 systemd 运行正常，选系统服务而非临时后台进程（高置信）。

## 方案

按 Makefile 安装到 ~/.local，用 amgo.service 在本机回环地址运行，禁用中继。

## 验收标准

- AC1: 安装的 amgo 版本对应当前提交，Web 和配置资源与本次构建一致。
- AC2: amgo.service 已启用且运行，CLI 可查状态，仅监听 127.0.0.1:9881，/health 返回 ok，首页与入口资源加载成功。

验证: athena run --covers AC1,AC2 -- bash -ec 执行版本、文件、服务与 HTTP 检查。

## 允许写集

Athena 记录、忽略的构建产物、amgo 安装及运行文件、系统 amgo.service 与自启链接。

## 不做

不改源码、不清理用户数据、不发布版本、不开放公网端口。
