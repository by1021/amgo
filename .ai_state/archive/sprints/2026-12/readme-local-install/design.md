---
sprint: "readme-local-install"
path: "Quick"
created: "2026-12-28"
req: "docs/requirements/amgo-remote-agent-platform.md"
roadmap: ""
item: ""
base_commit: "1bb9345"
review_ignore: []
---

# Design — readme-local-install

## 背景

README 中的发布安装示例要求手动提供 `AMGO_REPO`，而当前仓库没有可用的 latest release；仓库已有 `make install PREFIX=...` 源码安装目标，但文档没有给出可直接在当前 checkout 使用的安装流程。

## 方案

在中英文 README 的部署章节增加当前 checkout 的本地安装步骤，使用 Makefile 已存在的 `make install PREFIX="$HOME/.local"`，说明 PATH、启动与验证；将 GitHub Release 安装明确标注为仅在有发布包时使用。

## 验收标准

- AC1: README.md 与 README.zh.md 均给出可直接用于源码 checkout 的本地安装命令、安装前缀/PATH 和启动/状态验证，且与 Makefile 当前 install 目标一致。验证：`athena run --covers AC1 -- bash -c 'grep -Fq "make install PREFIX=\"$HOME/.local\"" README.md && grep -Fq "make install PREFIX=\"$HOME/.local\"" README.zh.md && grep -Fq "PREFIX" Makefile'`
- AC2: 发布安装示例明确依赖已发布的 GitHub Release，避免让使用者误认为当前仓库已有可安装 release。验证：`athena run --covers AC2 -- grep -nE 'Release|发布|AMGO_REPO' README.md README.zh.md`

## 允许写集

- README.md
- README.zh.md

## 不做

- 不改安装脚本、Makefile、CLI 或发布流程。
- 不创建 GitHub Release。
