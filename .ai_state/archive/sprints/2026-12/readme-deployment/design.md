---
sprint: "readme-deployment"
path: "Quick"
created: "2026-12-28"
req: "docs/requirements/amgo-remote-agent-platform.md"
roadmap: ""
item: ""
base_commit: "1bb9345"
review_ignore: []
---

# Design — readme-deployment

## 背景

README 目前只有开发说明，没有面向部署者的安装、启动、远程访问和卸载操作；仓库当前已有安装脚本、CLI 后台服务、自启动和 TLS 选项，需要按现有实现写清楚，避免描述尚未交付的 Host/Relay 能力。

## 方案

在中英文 README 增加对应的部署章节：从发布安装脚本、服务启动/状态/停止/重启、自启动、TLS/绑定地址提示到卸载；以当前 CLI help 和 installer 实现为准，并区分本机默认监听与对外监听。

## 验收标准

- AC1: README.md 与 README.zh.md 均包含互相对应的部署章节，给出安装、启动、状态/停止/重启、自启动及卸载命令；命令选项与当前 CLI/安装脚本一致。验证: `athena run --covers AC1 -- bash -c 'grep -q "Deployment" README.md && grep -q "部署" README.zh.md && go run ./cli/cmd -h >/tmp/amgo-help.txt && grep -q -- "--autostart" /tmp/amgo-help.txt && grep -q -- "--tls" /tmp/amgo-help.txt'`
- AC2: 部署说明指出默认仅监听本机地址，并对远程访问给出可操作的 TLS 或 SSH 隧道建议，且不声称未交付的 Relay/Host 能力。验证: `athena run --covers AC2 -- grep -nE '127\.0\.0\.1|SSH|TLS|回环|隧道' README.md README.zh.md`

## 允许写集

- README.md
- README.zh.md

## 不做

- 不新增安装/部署脚本，不更改 CLI 行为。
- 不描述未实现的产品能力或生产级运维拓扑。
