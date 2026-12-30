---
sprint: "remove-local-deploy-install-debian"
path: "System"
created: "2026-12-30"
req: ".ai_state/.runtime/remove-local-deploy-install-debian.md"
roadmap: ""
item: ""
base_commit: "e1ff57b"
review_ignore: []
status: "paused"
resume_when: "after dsh-auto-detect"
paused_stage: "runtime-verify"
---

# Design — remove-local-deploy-install-debian

## 背景

用户要求清除当前服务器 amgo 部署及相关配置/缓存，再在 Debian 192.168.10.102 安装当前项目。

## 方案

先保存当前源码树状态，不改源码。移除本机 systemd 部署、服务专属文件及状态（保留源码）；远程确认 Debian 范围无现存 amgo，再构建当前工作树，传递仅构建产物并安装服务。TLS/E2EE 启用，监听 LAN，防火墙限制 192.168.10.0/24 与回环。运行检查两端均无残留、Debian 服务和 HTTPS 健康检查通过。

## 验收标准

- AC1: 本机 amgo 服务已停止禁用，二进制、静态部署、服务专属配置及缓存/状态均清除，源码目录保留。
- AC2: Debian 192.168.10.102 安装当前源码构建；amgo systemd enabled/active，TLS/E2EE 开启，9881 服务仅允许 LAN/回环，HTTPS 健康检查成功。
- AC3: Debian 本机/远程部署的残留清理已验证完成。

## 允许写集

本机 amgo 安装/配置/状态/专属防火墙规则，Debian amgo 安装/配置/状态/专属防火墙规则，本地临时传输包。

## 不做

不改源码、项目仓库历史、其他服务或 Debian 的既有配置/防火墙规则。
