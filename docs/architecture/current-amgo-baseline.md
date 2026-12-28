# amgo 当前架构

本文仅描述当前仓库已经存在的实现；规划能力不视为已交付。

## 组件与边界

- **Go 服务与入口**：模块 `amgo` 提供 CLI/本地服务入口；`server/cmd/amgo-server` 提供独立服务端入口。服务通过 `server/app.Start` 组装项目目录、Agent Pool、API、通知、偏好、加密配对、Relay、更新和 Web 静态资源服务。
- **HTTP 与实时会话**：`server/internal/api` 提供 HTTP API 与 `/ws` WebSocket 会话/事件通道；`server/internal/agent` 管理 Agent 配置、探测、会话池和协议 runtime。
- **Agent runtime**：当前包含 ACP、Codex SDK 和 Claude SDK runtime。ACP 通过可配置命令/参数启动外部进程。现有适配不代表全部 Agent 均已自动发现或初始化。
- **Web/PWA 与客户端壳**：`web/` 使用 React + TypeScript；构建后由 Go 服务提供静态资源。仓库也包含 Android 与 Harmony 工程。
- **Relay**：`server/internal/relay` 提供 Relay 客户端和连接代理能力。默认关闭，显式提供相关配置后才启用；该仓库不包含 Relay 云服务部署端。

## 配置、数据与部署

- Agent 定义由配置文件加载，运行时能力由对应协议适配器提供。
- 项目级状态保存在 `.amgo/`；当前版本不自动迁移、删除或覆盖既有项目数据。
- 默认监听 127.0.0.1:9881；CLI、独立服务入口、Web 开发代理与本地 CLI/Relay 连接默认值一致。直接网络访问与 TLS 需要由部署者显式配置。
- 发布仓库、下载地址和签名参数均应显式配置；源码构建不依赖固定的发布组织或账号。

## 当前未覆盖

Agent 自动发现初始化、完整供应商档案管理、Relay 云服务和完整原生移动端体验仍需单独实现与验证。
