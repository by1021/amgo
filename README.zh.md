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

## 上游与许可

初始代码基线及外部设计参考见 [`docs/upstreams.md`](docs/upstreams.md)。源自 MindFS 的代码遵循 AGPL-3.0；详见 [`LICENSE`](LICENSE) 与 [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md)。
