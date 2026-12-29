# amgo 当前架构

[服务、客户端与部署边界](../../docs/architecture/current-amgo-baseline.md) · [常驻 Host 与实时会话](backend-agent-host.md)

Go 服务在同一进程装配 HTTP/WS、项目注册表、会话管理器和 Agent Pool。Web/PWA 通过受保护的 API 获取状态、通过 WebSocket 发起和订阅会话。项目历史由 session.Manager 管理；连接状态、请求回执和实时回放不写入项目数据。

Provider 档案与 Agent 原生配置适配见 [provider-profiles.md](provider-profiles.md)。
