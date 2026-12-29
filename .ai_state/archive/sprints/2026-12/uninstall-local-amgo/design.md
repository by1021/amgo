---
sprint: "uninstall-local-amgo"
path: "Quick"
created: "2026-12-29"
req: ".ai_state/.runtime/uninstall-local-amgo.md"
roadmap: ""
item: ""
base_commit: "d0cf364"
review_ignore: []
---

# Design — uninstall-local-amgo

## 背景

卸载本机 amgo 及部署缓存。systemctl 与 scripts/install.sh 对照确认：另有 IPv6 转发和部署暂存目录，安装脚本全量清理会误删发布密钥。

## 方案

停止并禁用服务，按实际安装路径清理，仓库内仅移除与部署一致且被忽略的构建产物。

## 验收标准

- AC1: systemd 无 amgo 服务、套接字及自启项，进程和 9881 监听消失。
- AC2: 安装程序、静态资源、部署暂存及回滚副本、运行日志、临时缓存和部署生成的连接凭据已删除，发布签名文件及项目数据库保留。

## 允许写集
本机 amgo 专属服务及部署文件、忽略的 amgo 与 web/dist、Athena 记录。

## 不做
不更改源码、用户项目记录、其他应用、Android 测试环境或全局缓存。
