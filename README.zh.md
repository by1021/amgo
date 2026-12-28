# amgo

**自托管的编程 Agent 工作台。** 在本机或服务器运行 amgo，通过浏览器或已安装的 PWA 管理项目、Agent 会话、文件和任务。

> 项目仍在积极开发中。将服务部署到本机以外前，请先了解下方功能与网络安全说明。

## 功能

- Go 服务端和命令行程序，内置 Web 界面。
- 项目与会话视图、Agent 流式交互、文件浏览/编辑和任务管理。
- 默认本机运行；可按需启用网络访问与 TLS。
- 提供 Windows、Linux、macOS 安装/服务流程；源码中包含 Android 与 Harmony 客户端壳。

Agent 是否可用取决于本机安装的 Agent 工具及其配置。amgo 不捆绑第三方 Agent 可执行文件或凭据。

## 快速开始

### Windows

为当前用户安装最新已发布版本（支持 Windows x64 与 ARM64）：

```powershell
irm https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.ps1 | iex
```

然后启动或查看服务：

```powershell
amgo
amgo --status
```

如需固定版本、自定义安装目录或卸载，请先下载脚本，再按需执行：

```powershell
$installer = Join-Path $env:TEMP 'amgo-install.ps1'
irm https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.ps1 -OutFile $installer
& $installer -Version 'vX.Y.Z'
# 或：& $installer -Prefix 'D:\Tools\amgo'
# 卸载：& $installer -Uninstall
# 同时删除用户级配置/日志：& $installer -Uninstall -Purge
```

`-Purge` 会删除用户级配置和日志，项目 `.amgo` 数据会保留。

### Linux 和 macOS

安装最新已发布版本：

```sh
curl -fsSL https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.sh | bash
```

可通过 `--version VERSION` 固定版本，并用 `--prefix DIR` 指定安装目录：

```sh
curl -fsSL https://raw.githubusercontent.com/by1021/amgo/main/scripts/install.sh | bash -s -- --version vX.Y.Z --prefix "$HOME/.local"
```

运行 `amgo` 启动服务，运行 `amgo --status` 查看状态。安装器支持的系统和架构以 Release 实际提供的构建产物为准。

### 从源码构建运行

依赖：Go 1.25+、Node.js 和 npm。

```sh
make build
./amgo --foreground
```

默认仅监听 `127.0.0.1:7331`。后台服务可用 `./amgo --status`、`./amgo --restart` 和 `./amgo --stop` 管理；运行 `./amgo --autostart` 可为当前用户注册开机/登录启动。

## 网络与安全

本机使用时建议保留默认回环监听。要从其他设备访问，可通过 SSH 本地转发：

```sh
ssh -L 7331:127.0.0.1:7331 USER@SERVER
```

然后在客户端打开 `http://127.0.0.1:7331`。若要直接开放网络访问，请谨慎配置监听地址和防火墙。`./amgo --addr 0.0.0.0:7331 --tls` 可启用 TLS；未提供证书时 amgo 会生成自签名证书，客户端默认不会信任该证书。不要把未加密的监听端口暴露给不可信网络。

## 构建、测试与开发

```sh
npm --prefix web ci
npm --prefix web run typecheck
npm --prefix web run build
go test ./...
go build -o amgo ./cli/cmd
```

`make build` 会构建 Web 静态资源和 Go 可执行文件；`make dev` 启动本地开发应用。将当前源码安装到 `~/.local`：

```sh
make install PREFIX="$HOME/.local"
export PATH="$HOME/.local/bin:$PATH"
amgo --foreground
```

Android 发布签名信息不会写入仓库。构建签名 APK 前设置 `AMGO_RELEASE_STORE_FILE`、`AMGO_RELEASE_STORE_PASSWORD`、`AMGO_RELEASE_KEY_ALIAS`、`AMGO_RELEASE_KEY_PASSWORD`，也可使用对应 Gradle 属性；未配置时 release 变体为未签名 APK。

## 数据与配置

应用设置和运行状态保存在当前用户的应用数据目录，项目级状态位于 `.amgo`。默认卸载会保留用户数据；使用安装脚本的清理选项前，请先确认其删除范围。

## 许可

amgo 使用 GNU Affero 通用公共许可证第 3 版（AGPL-3.0）发布。许可证及归属信息见 [`LICENSE`](LICENSE) 和 [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md)。
