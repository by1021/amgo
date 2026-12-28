# amgo v0.1.0

## 当前开发基线

amgo 是基于现有 Go 版 MindFS 代码逐步适配的自托管 Agent 工作台。本说明记录当前仓库中已有的能力，不代表路线图中的后续目标已经完成。

### 服务端与命令行

- 提供 Go 服务端与 CLI 入口，可运行 Web 服务并提供 HTTP API、WebSocket 会话事件通道和 Web 静态资源。
- 支持前台运行、服务状态查询、停止/重启及当前用户开机自启管理。
- 可配置监听地址、启动配置、额外 Agent 配置、通知脚本和 HTTPS；默认监听回环地址。
- 提供任务与任务组的 CLI 操作入口，以及 Agent、任务模板查询等命令。

### Web 与 Agent runtime

- 保留 React + TypeScript Web/PWA 工作台，并由 Go 服务提供构建后的静态资源。
- 延续已有 Agent 会话、配置和协议适配基础；当前代码包含 ACP、Codex SDK 与 Claude SDK runtime。
- Relay 客户端集成默认关闭；只有显式配置相关地址或启动选项时才启用。

### 构建与部署

- 支持从源码构建和安装 CLI/Web 资源到用户指定前缀。
- 提供 Linux/macOS Release 安装脚本入口；下载依赖显式指定的 amgo 仓库和已发布的安装包。
- 可通过局域网或 SSH 转发访问；TLS 可选启用。

### 兼容性与当前边界

- 继续兼容现存 `.mindfs/` 项目元数据；当前开发构建不自动迁移、删除或覆盖既有项目数据。
- Android/Harmony 目录仍包含继承内容；本开发基线不宣称已交付 amgo 原生客户端。
- 自动发现并初始化全部 Agent、DSH 专用 runtime、Provider 档案管理、amgo Relay 服务及完整远程会话闭环仍属于后续开发范围。
- Release 安装与发布使用显式仓库 `by1021/amgo`；不会默认指向 MindFS 上游。
