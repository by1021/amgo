---
sprint: "2026-12-29-provider-profiles"
path: "System"
created: "2026-12-29"
req: ""
roadmap: "amgo-platform"
item: "provider-profiles"
base_commit: "2ac4b10"
review_ignore: []
---

# Design — Provider 档案、Agent 原生配置适配与安全回滚

## 背景

路线图将 Provider 档案列为 Android 之外的下一项平台可用性工作；仓库已有 `/api/agent-api-providers`、配置切换弹窗和多种 Agent Adapter，但 `api-providers.json` 目前直接持久化 API Key，且面向用户的差异预览、回滚和各 Agent 真实配置语义需要以可复现测试锁定。目标是在不改 Android 客户端的前提下，让供应商档案安全可管理，并可明确、可回滚地应用到兼容 Agent。

## 方案

复用现有 Provider CRUD/API、前端管理流程和 Agent Adapter，不另起第二套 provider 模型。先以当前实现和测试为基线，补齐 at-rest Secret envelope（每安装独立密钥、AEAD、文件权限；明示同一 OS 账号/已攻陷 Host 不在防护边界）、脱敏与兼容迁移；再审查配置预览/备份/回滚是否覆盖 Codex、Claude Code、Pi 及 DSH 适配支持范围。配置应用只能改 Adapter 声明拥有的字段，不能静默改动未知字段；不支持的语义必须在 UI/API 返回可操作原因。保留已有配置副本用于失败回滚。

取舍：不引入外部密钥服务或新 Agent 运行时；本地独立密钥文件只针对配置备份/误读风险，不宣称抵御同账号本地攻击者。先做可观察的 fixture/API/UI 验收，不以真实供应商付费调用作为门槛。

## 验收标准

- AC1: 用户能创建、查看、编辑、复制、删除多个 Provider 档案；API 列表/错误/日志不泄露 Key，磁盘档案不含明文 Key，旧明文档案可安全迁移且迁移后功能不丢失。验证: `athena run --covers AC1 -- go test ./server/internal/api -run 'Test(AgentAPIProvider|Provider.*Redact|ConfigImportProviderKeys)'`；相关 Web UI 测试。
- AC2: 对支持的 Codex、Claude Code、Pi 适配器，切换 Provider 只更改 Adapter 拥有字段、保留未知字段；应用失败时原配置可恢复，备份/原子写入可由测试观察。验证: `athena run --covers AC2 -- go test ./server/internal/api -run 'Test(Apply.*APIProvider|Merge.*APIProvider|Switch.*Provider|.*Rollback.*Provider)'`。
- AC3: UI/API 按 Agent 能力明确呈现切换式、共存式和不支持协议；DSH 适配只写入其原生配置明确支持的字段，冲突/不支持操作返回可操作错误且不修改配置。验证: `athena run --covers AC3 -- go test ./server/internal/api -run 'Test.*(Provider.*Capability|Provider.*Protocol|DSH.*Provider)'`；前端相关用例。
- AC4: Provider 新建/切换/回滚与模型探测可由本地 fixture 完成端到端验证；失败的模型同步保留旧模型列表，错误展示不包含密钥。验证: `athena run --covers AC4 -- go test ./server/internal/api -run 'Test.*(Provider|APIProvider)'`；`athena run --covers AC4 -- npm --prefix web run typecheck`。

## 允许写集

Provider 存储/加密、API handlers 和 adapters、Agent 配置原子应用/备份恢复、对应 Web 管理 UI/i18n、测试及必要文档；不触碰 Android 客户端和 Relay 服务。

## 不做

不做真实供应商付费调用或云端密钥托管；不重写所有 Agent 配置；不扩展 Android App；不实现 Relay/部署升级。
