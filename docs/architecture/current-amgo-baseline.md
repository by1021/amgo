# amgo 当前架构

本文仅描述当前仓库已经存在的实现；规划能力不视为已交付。

## 组件与边界

- **Go 服务与入口**：模块 `amgo` 提供 CLI/本地服务入口；`server/cmd/amgo-server` 提供独立服务端入口。服务通过 `server/app.Start` 组装项目目录、Agent Pool、API、通知、偏好、加密配对、Relay、更新和 Web 静态资源服务。
- **HTTP 与实时会话**：`server/internal/api` 提供 HTTP API 与 `/ws` WebSocket 会话/事件通道；`server/internal/agent` 管理 Agent 配置、探测、会话池和协议 runtime。
- **Agent runtime**：当前包含 ACP、Codex SDK 和 Claude SDK runtime。ACP 通过可配置命令/参数启动外部进程。现有适配不代表全部 Agent 均已自动发现或初始化。
- **Web/PWA 与客户端壳**：`web/` 使用 React + TypeScript；构建后由 Go 服务提供静态资源。仓库也包含 Android 与 Harmony 工程。
- **Relay**：`server/internal/relay` 提供 Relay 客户端和连接代理能力。默认关闭，显式提供相关配置后才启用；该仓库不包含 Relay 云服务部署端。

## 配置、数据与部署

- Agent 定义由配置文件加载，运行时能力由对应协议适配器提供。`/api/agents/diagnostics` 提供统一 connector 状态（安装、版本、登录可用性、启动能力和能力集合）；DSH ACP 会话启动前自动原子化生成专用 profile。
- 项目级状态保存在 `.amgo/`；当前版本不自动迁移、删除或覆盖既有项目数据。
- 默认监听 127.0.0.1:9881；CLI、独立服务入口、Web 开发代理与本地 CLI/Relay 连接默认值一致。直接网络访问与 TLS 需要由部署者显式配置。
- 发布仓库、下载地址和签名参数均应显式配置；源码构建不依赖固定的发布组织或账号。

## 常驻 Host 与重连

- 受保护的 `GET /api/agents/diagnostics?agent=codex,dsh` 返回 `host` 和 `connectors`。不指定 agent 时列出全部配置。Host 统计驻留会话、使用中会话和受跟踪根进程；`login` 是缓存探测可用性，不是独立的身份验证。
- `server/internal/agent/connector.go` 的协议注册表同时驱动 Pool 启动和能力判断。三个协议都支持取消和中断；`permission` 只表示 Codex SDK、Claude SDK 的 AskUser 回答。Pi 和 DSH 默认使用 ACP，不支持经此通道回答。DSH 安装和更新命令仅安装 CLI 与插件。Host 在 DSH 启动前检查 `$DSH_HOME/profiles/amgo-acp/cordis.patch.yml`（默认根目录为 `~/.dsh`），原子安装专用配置，遇到非托管文件报错并保留。
- 回合归 Pool 而非浏览器连接所有。同一客户端换连接后不继承旧订阅。重连用 `session.ready` 携带 `event_cursor` 恢复当前回合；完成后通过会话历史获取内容。消息和斜杠命令按项目、会话、操作和请求 ID 去重；相同 ID 重试返回原接受时间及已生成的完成回执。取消、中断、立即发送和权限回答也按此范围去重，重试返回首次结果（包括错误），不再次操作当前回合。请求重试返回的 `session.done` 带 `receipt_only: true`，只确认对应请求，不结束当前流；`session.ready` 补发的完成事件仍结束当前流。异步 AskUser 回合由 Pool 管理，启动后成功或失败都会释放 pending。回执保存在进程内，完成后约 24 小时清理。Web 不自动重发结果未知的提交。服务进程重启不恢复内存回合或回执。

## 当前未覆盖

Agent 的深度自动发现、完整供应商档案管理、Relay 云服务和完整原生移动端体验仍需单独实现与验证；连接器诊断和 DSH profile 初始化已覆盖最小控制面契约。

- Remote Workbench 通过受保护的 `/api/workbench/snapshot` 聚合 Host、项目和 Agent connector 状态；`/api/devices` 仅返回配对设备的 client ID/时间戳/活跃状态，DELETE 撤销会清除 E2EE transport key 并断开该设备的 WS。不会返回 pairing secret、transport key 或文件内容。
- Web 按节点保存非密钥设备 ID，每个页面用独立的传输 ID。Manager 按设备聚合页面，撤销时清除所有页面密钥并拒绝该身份再次 open；客户端收到撤销关闭帧或 open 拒绝后清除缓存配对码，显式配对才继续。撤销记录随 Manager 进程存活，不是硬件封禁；知道共享配对码的用户仍能以新身份配对。
- 工作台在输入栏打开，项目入口复用原有会话选择、新建、流式回复、取消和多问题卡片；前台草稿收到确认后在 URL 保存真实会话键，重新打开该地址时先同步历史再发 session.ready，不持久化消息重发队列。
