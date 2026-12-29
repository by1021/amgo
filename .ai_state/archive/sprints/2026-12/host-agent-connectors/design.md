---
sprint: "host-agent-connectors"
path: "System"
created: "2026-12-28"
req: ""
roadmap: "amgo-platform"
item: "host-agent-connectors"
base_commit: "f198c8f"
review_ignore: []
status: "active"
resume_when: "完成 Host supervisor、四 Agent fixture 会话、WS request-ID 幂等与 capability-aware cancel/interrupt/permission 后恢复"
paused_stage: "review"
---

# Design — 常驻 Host、远程会话生命周期与 Codex/Claude/Pi/DSH 连接器

## 背景

路线图 `amgo-platform/host-agent-connectors` 要求在现有 Go Pool/runtime 之上补齐常驻 Host、四类 Agent 连接器、断线恢复和 DSH ACP 初始化诊断。当前代码已经有 ACP、Codex SDK、Claude SDK、统一 Session 接口与 WS StreamHub replay；缺口是没有统一 connector capability/diagnostics 模型、Host 生命周期状态和 DSH 自动初始化/诊断。四个 Agent 的真实 CLI 版本与登录状态依赖本机环境，因此本 sprint 以可重复 fixture 契约为主，真实 CLI 结果标注待验证。

## 方案

采用方案 A：在现有 `agent.Pool` 与 runtime 上增加薄型 connector registry / host supervisor 层，复用现有会话、事件和 WS replay，不引入 Node sidecar 或独立 IPC。Connector 负责能力声明、探测/诊断、启动映射和取消语义；Host supervisor 负责进程/会话存活状态及关闭清理；API/WS 暴露稳定的 diagnostics/status 结果。DSH 只生成和校验专用 ACP profile，写入采用原子文件并返回可操作错误。服务重启后的跨进程会话恢复不纳入本 sprint。

## 验收标准

- AC1: 对 codex、claude、pi、dsh 逐一执行 diagnostics，返回稳定 JSON，至少包含 installed、version、login、launchable、capabilities；未安装、超时和非零退出均返回可操作的 error code/message。验证: `athena run -- go test ./server/internal/agent/... -run 'Connector|Probe|Diagnostic'`。
- AC2: 四个 Agent fixture 均可通过统一 registry 创建 Session，并产生 message、tool、permission（若能力支持）和 done 标准事件；连接器能力差异在结果中显式表达。验证: `athena run -- go test ./server/internal/agent/... -run 'Fixture|ConnectorSession'`。
- AC3: 客户端断开后 Host/session 继续运行；重连携带 cursor 只回放缺失事件并继续接收新事件，不产生重复事件。验证: `athena run -- go test ./server/internal/api/... -run 'Replay|Reconnect|HostAlive'`。
- AC4: cancel、interrupt 和权限响应按 connector capability 返回明确结果；相同 request ID 重试复用原 accepted/done，不重复调用 Agent；未知提交结果保持 pending，不自动重发。验证: `athena run -- go test ./server/internal/api/... ./server/internal/agent/... -run 'Cancel|Interrupt|RequestID|Idempot'`。
- AC5: DSH ACP profile 可由 amgo 自动生成、校验并给出路径/命令/修复建议；写入原子化，失败不留下半成品。验证: `athena run -- go test ./server/internal/agent/... -run 'DSH|ACP.*Init|Profile'`。

## 允许写集

- `server/internal/agent/connector.go`、`server/internal/agent/connectors/**`、Host supervisor 与其测试
- `server/internal/api/**` 中与 diagnostics/status、WS reconnect/host lifecycle 直接相关的代码与测试
- `agents.json` 中连接器探测/能力元数据
- `docs/architecture/current-amgo-baseline.md` 与本 sprint 测试说明
- 不改动既有项目数据格式、`.amgo` 目录结构和发布流程。

## 不做

- 不引入 Node/Rust sidecar 或新的跨进程 IPC 协议。
- 不实现 Relay 云服务、Provider 档案 UI、Android 原生闭环。
- 不承诺服务重启后恢复内存中的 Agent 会话；仅覆盖客户端断线/重连。
- 不把未安装的真实 CLI 伪装成已验证；真实 CLI/认证兼容性单独记录为待验证。

## 继续执行（用户要求修复 G-001 并按原方案继续）
- AC6: Relay 过期响应处理后清空 pending code、保留 expired 并结束轮询；可重复运行、race 通过。允许写 server/internal/relay/manager.go、service_test.go。
- AC4 同步允许写 web/src/services/session.ts、对应连接测试及必要客户端状态处理；AC2 包含现有 Pool 与协议 fixture。AC3/4 允许更新 WS、StreamHub 及 usecase 事件生命周期。
