# amgo

amgo 是自托管的远程 Agent 工作台：在服务器上运行 Agent，从浏览器/PWA 等设备连接并管理会话。本仓库以 Go 版 MindFS 为代码基础，正在逐步改造为 amgo。

## 当前开发基线

- Go 后端与 CLI；Web/PWA 使用现有 React + TypeScript。
- 复用 MindFS 的 Agent 会话与协议基础。
- amgo 专属的远程 Host、供应商适配器和部署流程按路线图逐步交付。
- 现有 MindFS 项目元数据暂时兼容；开发阶段不自动迁移或删除用户数据。

## 开发

依赖：Go 1.25 或更新版本、Node.js 和 npm。

```sh
npm --prefix web ci
npm --prefix web run typecheck
npm --prefix web run build
go test ./...
go build -o amgo ./cli/cmd
```

本地可用 `go run ./cli/cmd -foreground` 或 `make dev` 启动。

## 部署

### Windows Release 安装（PowerShell）

PowerShell 一行安装（默认安装到 `%LOCALAPPDATA%\Programs\amgo`，并加入当前用户 PATH；不需要 Go、Node.js 或管理员权限）：

```powershell
irm https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.ps1 | iex
```

固定版本、安装其他 fork 或卸载时，先下载脚本；下面的操作按需**单独执行**：

```powershell
$installer = Join-Path $env:TEMP 'amgo-install.ps1'
irm https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.ps1 -OutFile $installer
```

```powershell
# 固定安装版本
& $installer -Version '0.1.0'
```

```powershell
# 安装其他 fork 的指定版本
& $installer -Repo 'OWNER/REPO' -Version 'vX.Y.Z'
```

```powershell
# 普通卸载（保留用户级配置/日志）
& $installer -Uninstall
```

```powershell
# 完全卸载（也删除用户级配置/日志）
& $installer -Uninstall -Purge
```

卸载后可清理下载的脚本：`Remove-Item $installer -ErrorAction SilentlyContinue`。

安装器支持 Windows x64 与 ARM64。安装完成后**新开的** PowerShell/终端会自动读取 PATH；当前终端也会更新。启动并查看服务状态：

```powershell
amgo
amgo --status
```

卸载默认保留用户配置和项目数据；`-Purge` 只删除用户级配置/日志，不删除项目中的 `.amgo` 目录。自定义安装目录可用 `-Prefix 'D:\Tools\amgo'`；卸载时传入相同 `-Prefix`。

### Linux/macOS

### 从源码构建并运行

需要 Go 1.25+、Node.js 和 npm。构建 Web 静态资源与 CLI：

```sh
make build
./amgo --foreground
```

默认监听 `127.0.0.1:7331`，适合本机访问。也可省略 `--foreground` 以后台服务方式启动；首次启动后用以下命令查看或管理服务：

```sh
./amgo --status
./amgo --restart
./amgo --stop
```

若希望当前用户登录时自动启动，可运行 `./amgo --autostart`。要通过其他设备访问，优先使用 SSH 本地转发（在客户端执行 `ssh -L 7331:127.0.0.1:7331 USER@SERVER`，然后打开 `http://127.0.0.1:7331`）。直接监听网卡时需自行配置防火墙；可用 `./amgo --addr 0.0.0.0:7331 --tls` 启用 HTTPS（未提供证书时使用自动生成的自签名证书，浏览器会提示证书不受信任）。不要将未加 TLS 的端口暴露到不可信网络。

### 安装当前源码

在当前源码目录下执行以下命令，将 CLI 和 Web 静态资源安装到 `~/.local`：

```sh
make install PREFIX="$HOME/.local"
export PATH="$HOME/.local/bin:$PATH"
amgo --foreground
```

可用 `amgo --status` 查看后台服务状态。安装目标需要 Go 1.25+、Node.js 和 npm，并会先构建 Web 静态资源。

### 从已有 GitHub Release 安装

安装最新已发布版本只需一条命令：

```sh
curl -fsSL https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.sh | bash
# 固定安装 0.1.0，或自定义安装目录
curl -fsSL https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.sh | bash -s -- --version 0.1.0 --prefix "$HOME/.local"
```

若安装其他 fork，可将 `AMGO_REPO` 设置为 `OWNER/REPO` 覆盖默认仓库 `by1021/amgo`：

```sh
AMGO_REPO=OWNER/REPO bash scripts/install.sh
AMGO_REPO=OWNER/REPO bash scripts/install.sh --version vX.Y.Z --prefix "$HOME/.local"
```

安装后运行 `amgo` 启动，或运行 `amgo --status` 检查状态。卸载二进制与程序文件可执行 `bash scripts/install.sh --prefix "$HOME/.local" --uninstall`；默认保留用户配置和状态。确认要一并删除用户级配置/日志时再追加 `--purge`。项目目录中的 `.amgo` 数据不会被该选项删除。

英文说明见 [`README.md`](README.md)；本文件是安装步骤的完整主说明。

## 上游与许可

初始代码基线及外部设计参考见 [`docs/upstreams.md`](docs/upstreams.md)。源自 MindFS 的代码遵循 AGPL-3.0；详见 [`LICENSE`](LICENSE) 与 [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md)。
