---
sprint: "release-010-one-command-install"
path: "Feature"
created: "2026-12-28"
req: "docs/requirements/amgo-remote-agent-platform.md"
roadmap: ""
item: ""
base_commit: "1bb9345"
review_ignore: []
---

# Design — release-010-one-command-install

## 背景

用户要求同步 `by1021/amgo`、发布首版 `0.1.0`，并提供一条命令安装。当前安装器要求手工传 `AMGO_REPO`；Release 需签名密钥及 GitHub API 登录，本机当前 gh 未登录且未配置签名密钥。

## 方案

安装器默认仓库设为当前 Git remote `by1021/amgo`，README 中英版给出 `curl | bash` 安装命令及固定版本写法，保留 `AMGO_REPO` 覆盖。Release 沿用仓库现有签名 manifest 流程；不跳过签名校验，不把私钥写入仓库。只在构建/发布前检查所需凭据；缺少 GitHub API 凭据或签名密钥时报告具体阻塞。

## 验收标准

- AC1: 安装脚本默认使用 `by1021/amgo`，并允许 `AMGO_REPO` 或 `--repo` 覆盖；参数帮助可用。验证: `athena run --covers AC1 -- grep -F -q 'REPO="${AMGO_REPO:-by1021/amgo}"' scripts/install.sh`
- AC2: README 中英文均提供免克隆的一行安装命令与 v0.1.0 固定版本命令。验证: `athena run --covers AC2 -- grep -F -q 'raw.githubusercontent.com/by1021/amgo/main/scripts/install.sh' README.md`
- AC3: `v0.1.0` Release 在 GitHub 公开发布并包含通过签名校验的各平台包及说明。验证: `athena run --covers AC3 -- gh release view v0.1.0 --repo by1021/amgo`

## 允许写集

- `scripts/install.sh`
- `README.md`, `README.zh.md`, `release-notes.md`
- 本 sprint design/evidence/log 状态文件

## 不做

- 不覆盖已有 GitHub 远端提交；先同步并确认分支无分歧。
- 不绕过发布签名，不把私钥或 token 提交进仓库。
- 不修改用户数据或当前运行中的服务配置。
