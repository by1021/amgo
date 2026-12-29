# Provider 档案与 Agent 配置适配

- Provider 档案由 `server/internal/api/agent_api_provider.go` 提供 CRUD、模型探测与 Agent 原生配置适配。API 的公共响应不回显密钥；密钥在本机 `api-providers.json` 中以 AES-GCM envelope 保存，独立 `api-providers.key` 具有受限文件权限。此机制用于保护备份和意外文件读取，不隔离同一 OS 账号下的进程。
- 旧明文档案读取时迁移为加密格式；无法解密的 envelope 会报错而不会静默生成新密钥。Provider ID 作为 AEAD 附加数据，避免档案交换后误解密。
- Agent Adapter 只修改声明拥有的字段；JSON/YAML/文本配置通过同目录临时文件、sync 与 rename 原子替换。切换前捕获涉及的原配置快照，适配或偏好保存失败时恢复配置；Pi/Codex 保留同一 Provider 中未知字段，避免破坏手工扩展。
- endpoint 变化要求重新提供 API Key，避免把旧凭据自动发送到新地址。模型探测使用本地 HTTP fixture 覆盖，不依赖真实供应商调用。
- 相关源码与测试：`server/internal/api/agent_api_provider.go`、`provider_secret.go`、`agent_api_provider_test.go`、`agent_api_provider_sync_test.go`。
