# 常驻 Host 与实时会话

- agent.Pool 管理 ACP、Claude SDK、Codex SDK 进程与会话。协议注册表关联启动器和能力；配置的协议优先于名称默认值。HostStatus 区分存活状态、驻留会话、使用中会话和受跟踪根进程。
- WSHandler 从 Pool 派生回合上下文；客户端断开或同 ID 换连接时撤销旧订阅；实时投递绑定快照中的连接。StreamHub 在同一锁内决定回放起点、事件序号与直播接收者，锁外发送。session.ready 的 event_cursor 是基础交换序号和事件序号的组合。异步 AskUser 回复使用 Pool 生命周期，成功和失败都释放已启动的回合。已结束回合从持久历史恢复内容，实时通道补发完成通知。
- StreamHub 的请求表在同一进程内跨连接共享。消息和斜杠命令按项目、会话、操作、请求 ID 去重；创建阶段的并发调用等待真实结果。取消、中断、立即发送、权限回答复用同一请求表，保留首次成功或失败的响应。完成记录保留约 24 小时，按后续请求惰性清理。Web 对未确认请求不自动重发，receipt_only 回执只更新对应请求，不重置活跃流。
- 运维接口、权限响应范围和 DSH profile 见[基线](../../docs/architecture/current-amgo-baseline.md)。源码入口：server/internal/agent/{pool,connector,host}.go、server/internal/api/{ws,ws_requests,stream_hub}.go、web/src/services/session.ts。
- Remote Workbench：ActionBar → WorkbenchPanel → 受保护 snapshot 和 devices；新建复用 App 原生输入/回复链路。会话恢复使用服务端确认的 URL 和内存 cursor。设备 ID 按节点保存，页面分别握手；Manager 在锁内撤销全设备绑定，StreamHub 锁外关闭连接。共享配对码和设备撤销的边界见基线。
