---
sprint: "windows-install"
path: "Feature"
created: "2026-12-28"
req: "/tmp/amgo-windows-install-req.md"
roadmap: ""
item: ""
base_commit: "89de682"
review_ignore: []
---

# Design — windows-install

## 背景

Windows 目标已有跨平台 Release 构建和 PowerShell 安装器，但中文部署说明只覆盖 Linux/macOS，且 Windows 安装器要求用户额外配置仓库才可运行。依据：`scripts/build-all.sh`、`scripts/install.ps1`、`README.zh.md`。

## 方案

为 Windows Release 安装提供与 Unix 安装器一致的默认仓库、版本固定/仓库覆盖/卸载命令；在中文 README 单独说明 PowerShell 安装、PATH 生效、启动/验证和卸载。只调整安装入口，不扩展源码构建或服务功能。安装器用精确 PATH 项匹配，避免把部分路径误判为已配置。

## 验收标准

- AC1: Windows PowerShell 安装器未设置仓库环境变量时默认使用 `by1021/amgo`，支持 x64/ARM64 归档名及显式版本/仓库参数，并将安装目录精确加入当前用户 PATH。
- AC2: `README.zh.md` 提供可复制的 Windows Release 安装、启动/状态检查、固定版本/自定义仓库和卸载命令，说明新终端 PATH 行为。
- AC3: Go 全量测试、Windows amd64/arm64 CLI 交叉构建及现有 Windows Release ZIP 结构检查通过，且 Linux/macOS 安装路径未改动。

## 允许写集

- `scripts/install.ps1`
- `README.zh.md`
- `.ai_state/sprints/windows-install/design.md`

## 不做

- 不实现 Windows 源码构建安装器、代码签名或 Windows Service。
