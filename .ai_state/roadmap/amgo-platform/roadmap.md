---
roadmap: "amgo-platform"
created: "2026-12-28"
req: "docs/requirements/amgo-remote-agent-platform.md"
---
# Roadmap — amgo 自托管多 Agent 远程工作台

## 为什么这样切

当前 amgo checkout 尚无应用源码。先把控制面、Host、协议与数据边界定清，再逐片交付，避免直接把 MindFS、DSH-Go 和 CC Switch 整体合并。MindFS 是控制面/工作台基础；DSH-Go 的独立 Agent Host 思路解决移动端断连和服务器常驻；CC Switch 的原生配置适配器提供供应商管理思路。

推荐架构：

```text
浏览器/PWA、后续 Android
       │ HTTPS + WebSocket
amgo 服务端（Go：控制面 + Agent Host 模块）
       │ 内部接口；如需隔离再拆本机 IPC
Agent 连接器与进程管理（Go；连接具体 CLI）
       ├─ Codex 原生连接器 / Claude 原生连接器
       ├─ Pi 原生或 ACP 连接器 / DSH 自动初始化的 ACP 适配器
       └─ 后续 ACP 与专用连接器
       │
可选 Relay：配对、加密转发、设备撤销；不承载模型调用
```

### 语言比较与决定

比较对象是**服务器控制面和 Agent Host**；Web UI 继续用 MindFS 的 React + TypeScript。连接的 CLI 本身仍由各自厂商/项目提供，amgo 不试图用另一门语言重写它们。

| 方案 | 运行速度 | 打包与部署 | 后期维护 | 测试便利 | 对 amgo 的实际匹配 |
|---|---|---|---|---|---|
| **Go** | 原生编译，吞吐和并发足够；本项目主要等待 CLI/网络 I/O，语言峰值性能不是瓶颈 | 与 MindFS 同栈，可继续单一服务二进制并嵌入 Web 资源；跨平台产物和部署链简单。CGO/SQLite 等依赖需纳入目标平台构建测试 | 一套后端语言、进程生命周期和日志模型；MindFS 已有 Agent pool、ACP、Claude/Codex 协议与配置切换代码，可直接理解/扩展 | `go test`、httptest、mock process 和 race 检查适合 API/进程/状态机；端到端仍需 Agent fixture | **最高**：延续 MindFS 的主体架构，少一个常驻 runtime/版本面；自动配置 ACP 不要求 Host 本身用 Node |
| Node.js + TypeScript | I/O 密集场景足够快；Agent CLI 通信不需要追求 CPU 密集性能 | 若作为 sidecar，需管理 Node 版本、依赖和升级；SEA 可打包，但官方文档当前标为 Active Development，且主旨是嵌入单脚本，不应假定它等同 Go 单文件部署 | 优点是可复用 DSH-Go 的 Node Host 实现、连接器及其测试；缺点是 Go 控制面和 Node Host 两套运行时、类型/协议边界、部署诊断 | Node 内置测试 runner 好用；已有 DSH Host 测试可复用，但跨进程契约和两端版本兼容仍需额外测 | **仅在直接复用 DSH Host 代码成为首要目标时占优**；否则会增加交付和运维复杂度 |
| Rust | 原生性能高，可靠性和低层控制能力强；对此产品的 CLI/网络等待型工作流收益有限 | 可产出紧凑本机二进制；但需重做现有 Go 服务和 MindFS 集成，多平台构建/本机依赖仍要逐目标验证 | 类型系统强，但团队需要维护 Go 与 Rust 两套现有/新代码或承担整体迁移；Agent SDK/连接器迁移是主要成本 | 测试工具完整，但异步进程/协议逻辑迁移会增大第一阶段测试面 | 性能优势不抵消迁移成本，不建议作为 amgo 服务端主语言 |
| Python | 网络/进程协调够用；纯 Python 性能对当前工作流不是关键矛盾 | 解释器、环境/依赖和多平台分发会增加安装面；即使冻结为可执行文件也需维护各平台产物 | 快速写适配脚本，但与 Go 控制面分裂；依赖环境和类型边界容易增加维护负担 | pytest 等工具成熟；跨语言进程契约仍然需要集成测试 | 适合构建/测试辅助脚本，不建议做常驻主服务 |

**决定：amgo 后端和 Agent Host 统一使用 Go，先在同一服务进程中按模块分层；前端保持 React + TypeScript。**DSh-Go 的 Node Host 作为连接器行为和生命周期设计参考，不把 Node Host 作为默认运行依赖。只有后续验证某个 Agent 连接器只能通过其 Node SDK/实现稳定接入时，才允许该连接器作为明确隔离的可选 sidecar，而不是全局 Host 的前置条件。

理由是 amgo 的首要约束不是极限吞吐，而是可部署、可测试、可维护，并贴近 MindFS 的现有代码和 Agent 协议实现。Go 的运行性能足够，且不需要为了 ACP 配置自动化而引入 Node Host。DSH-Go Host 复用会减少连接器实现工作，但目前这项收益不足以抵消双运行时、升级和排障成本。MindFS README 记录了单二进制交付方向；Go 官方提供标准测试工具及多平台构建能力。Node 也有内置测试 runner，但其 SEA 文档将该能力标为 Active Development，部署形态需谨慎评估。依据：[MindFS README](https://github.com/a9gent/mindfs)、[Go 测试文档](https://go.dev/doc/code)、[Go 构建/平台文档](https://go.dev/doc/install/source)、[Node.js SEA 文档](https://nodejs.org/api/single-executable-applications.html)。

### 关键设计约束

- 不把所有 Agent 强制抽象成 ACP；Agent 连接器按原生 SDK/RPC、ACP 等实际能力选择协议。
- DSH 适配应由 amgo 连接器自动安装/检查/修复；不得要求用户自己创建 ACP profile。DSH 自己的 Provider/登录配置仍由 DSH 语义管理，除非适配器明确支持且用户确认写入。
- 控制面与 Host 先逻辑分层、同进程运行：服务器不依赖手机连接存活；Agent 子进程由 Host 模块托管。只有故障隔离或单独升级有证据需要时，才拆成 sidecar。
- 供应商档案与 Agent 原生配置分层；不同 Agent 独立 Provider Adapter，保留未知字段，原子应用并可回滚。
- Relay 可替换；首期保留局域网/SSH 的可用性，不让第三方 Relay 服务成为核心依赖。
- 首期从 Web/PWA 验证远程工作流；Android 原生打包按独立切片排期。

## 依赖与波次

| 波次 | 切片 | 目标 | 依赖 |
|---|---|---|---|
| 0 | 平台骨架与 Host 契约 | 建立仓库基线、Go 控制面/Host 接口、部署和安全边界 | — |
| 1 | Host 会话与首批连接器 | 可发现/连接 Codex、Claude Code、Pi、DSH，支持恢复会话 | 波次 0 |
| 2 | Web/PWA 远程工作台 | 配对服务器、会话操作与断线恢复 | 波次 1 |
| 2 | Provider 档案与配置适配 | 供应商档案、原生配置安全切换和回滚 | 波次 0、1 |
| 3 | Relay 与发布加固 | 可选远程隧道、设备撤销和部署升级 | 波次 2（工作台） |
| 4 | Android 原生客户端（可延后） | 复用远程 API 提供 Android App 体验 | 波次 2 |

## 风险

- **上游复用许可/维护风险：** MindFS 与 DSH-Go 主体为 AGPL-3.0；CC Switch 为 MIT。实现前固定上游版本、检查各子目录许可和第三方声明，不复制 CC Switch 大块实现而只采用其适配器设计。
- **Agent 协议漂移：** Agent CLI 与 SDK 更新快；每个连接器记录版本/能力探测结果并有兼容性测试，独立失败不影响其他 Agent。
- **密钥和命令安全：** Host 可执行真实工具命令、读写项目文件；默认最小权限，凭据不进日志/事件，授权与审计作为设计验收项。
- **连接器协议漂移：** 不复用 DSH-Go Node Host 会失去部分现成实现；需要用协议 fixture 和真实 CLI smoke tests 验证 Go 连接器行为，避免只凭静态配置推断兼容。
- **配置切换差异：** 原生配置既有切换式也有共存式，且不同 Agent 字段不同；Adapter 能力必须显式声明，不能伪装成通用切换。
- **Relay 运营面：** 若提供托管 Relay，将增加服务可用性、密钥生命周期及运维责任；应保持核心功能可自托管/局域网运行。
