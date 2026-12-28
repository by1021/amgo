---
sprint: "2026-12-28-platform-host-contract"
path: "System"
created: "2026-12-28"
req: "docs/requirements/amgo-remote-agent-platform.md"
roadmap: "amgo-platform"
item: "platform-host-contract"
base_commit: ""
review_ignore: []
---

# Design — 仓库基线、控制面/Agent Host 架构契约与最小部署骨架

## 背景

amgo checkout 当前只有 Athena 状态与本地 MindFS 会话元数据，没有应用源码。用户已确认以 MindFS 为基础、Go 为主语言并开始开发。MindFS 已有 Go 控制面、Web/PWA 和 Agent 协议实现，应作为真实代码基线；DSH-Go 与 CC Switch 保持外部只读参考，不复制进 amgo 仓库。上游参考快照：MindFS `ed91490`、DSH-Go `8d197d8`、CC Switch `4a826e1`。

## 方案

1. 从 MindFS 上游代码快照建立 amgo 基线，保留完整许可证、第三方声明、必要的上游来源说明；不导入上游 `.git/`、不覆盖当前 `.ai_state/` 与 `.mindfs/`。
2. 后端保持 Go，前端保持现有 React + TypeScript。第一阶段将模块/构建入口改为 amgo；尚未决定的发布组织名不虚构。现有 MindFS 数据目录名暂时保留，后续做明确的兼容/迁移设计，不移动或删除用户数据。
3. 保持 MindFS 现有 Host/Agent Pool 结构作为起点；首阶段不引入 Node Host sidecar。DSH-Go 连接方式作为外部参考，下一切片通过 Go 连接器自动发现/初始化，不要求手写 ACP 参数。
4. 不立即做完整品牌/应用 ID/自更新服务迁移，不配置 GitHub remote、不创建提交、不推送；这些需要真实发布身份或单独验收。
5. 参考源码 checkout 放在项目之外，避免把 DSH-Go（约 933 MB）等大仓库作为子模块/源码副本加入产品仓库。

## 验收标准

- AC1: amgo 工作树包含 MindFS 上游代码基线、适用许可证和来源记录；上游 `.git` 不被导入，当前 `.ai_state/` 与 `.mindfs/` 内容未被覆盖或删除。验证: `athena run --covers AC1 -- go test ./...`（`server/app/base_import_contract_test.go` 调用 `scripts/verify-base-import.sh snapshot/verify` 并检查验证期间数据清单不变。）
- AC2: Go 模块和主要构建/开发命令以 amgo 为项目身份；项目本地构建可生成 amgo 可执行文件，启动后健康检查成功。验证: `athena run --covers AC2 -- go test ./...`（测试内执行 `go build`、`amgo --version` 和临时目录 `/health` smoke test。）
- AC3: Web 资源可类型检查、构建并由 amgo 开发/生产服务提供。验证: `athena run --covers AC3 -- npm run typecheck`、`athena run --covers AC3 -- npm run build`（在 `web/`），以及 `athena run --covers AC3 -- go test ./...` 中的 `TestAmgoServesWebShell`。
- AC4: MindFS 原有项目数据目录兼容策略在本切片中保持非破坏性：不迁移、不删除、不覆盖现存 `.mindfs/`；新建配置/路径不会硬编码新的发布仓库地址。验证: `athena run --covers AC4 -- go test ./...`（同一基线契约测试运行 `verify-base-import.sh`，并对 `.mindfs/` 快照前后做等值比较。）

## 允许写集

`go.mod`、MindFS 基础源码及资源、构建/开发入口、来源/许可证说明、导入验证脚本；不改 `.ai_state/` 以外的项目原始会话数据，不新增 Relay 云端服务，不合并 DSH-Go/CC Switch 源码。

## 不做

首切片不做 Agent Host 重构、首批连接器新增、供应商 UI、Relay、Android 原生客户端、完整商标/图标/发布账号迁移；这些在后续 roadmap item 单独验收。
