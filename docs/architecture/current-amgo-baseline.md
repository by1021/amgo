# amgo 当前基线架构

> 状态：MindFS 派生基线，经本 sprint 改名/构建入口调整；仅描述当前源码，不等同于后续产品方案。

## 组件与边界

- **Go 进程与入口**：模块路径为 `amgo`。`cli/cmd` 提供常用 CLI/本地服务入口，`server/cmd/amgo-server` 提供仅启动服务端的入口；两者最终调用 `server/app.Start`。服务端组装项目目录注册、Agent Pool、API、通知、偏好、加密配对、Relay、更新和 Web 静态资源服务。
- **HTTP / 实时会话**：`server/internal/api` 提供 HTTP API 与 `/ws` WebSocket 会话/事件通道。`server/internal/agent` 管理 Agent 配置、探测、会话池和协议运行时；API 调用 Agent Pool，不直接耦合具体进程实现。
- **Agent runtime 边界**：当前 Pool 内置 ACP runtime、Codex SDK runtime、Claude SDK runtime，并依据配置选择协议/运行时。ACP 以可配置命令/参数启动外部进程；Codex 与 Claude 有各自的 SDK 包。此处是已存在的协议适配结构，不代表已经实现 DSH-Go 连接方式或所有计划中的 Agent。
- **Web/PWA**：`web/` 是 React + TypeScript 前端，`npm run build` 生成静态资源；Go 服务端可从本地构建布局、安装布局或显式静态目录位置提供资源。Android/Harmony 目录属于继承仓库内容，但本 sprint 未改造其原生客户端交付。
- **Relay**：`server/internal/relay` 是继承的 Relay 客户端/连接及代理实现；只有显式提供 `AMGO_RELAY_BASE_URL`、启动配置或 Agent 配置 URL 时才启用，否则保持关闭。它不是本 sprint 新建的 amgo 云端 Relay 服务，本 sprint 未定义 Relay 新协议、部署端或供应商。

## 配置与数据兼容

- Agent 定义由现有配置文件加载，可通过启动参数提供额外 Agent 配置；运行时需要遵循相应协议实现，不能据此宣称已自动发现并初始化 Codex、Claude Code、Pi、DSH 等所有 CLI。
- 现存 `.mindfs/` 项目元数据目录继续作为兼容格式使用。本 sprint 不迁移、删除或覆盖既有项目数据；安装脚本的用户级配置/程序目录变更不构成项目元数据迁移。
- 自更新及发行仓库仍依赖明确的发布身份/配置。当前未指定 amgo 发布仓库，构建可本地执行，但发行下载和发布操作不得默认指向 MindFS 上游。Web 登录页 Relay 快捷入口仅由显式 `VITE_AMGO_RELAY_BASE_URL` 构建变量生成；Android/Harmony 版本检查需要显式的版本服务 URL，缺省时不请求外部服务。Harmony 的 Relay 专项 WebView 行为基于已保存节点 URL 的 origin 判定，不固定绑定第三方 host。

## 本 sprint 边界

本 sprint 建立代码基线、Go 模块/构建身份和部署边界，不新增连接器自动发现/初始化，不实现 DSH-Go runtime，不增加各 Agent 的供应商配置档案切换 UI/写入流程，不建设 Relay 云服务，也不交付 Android 原生远程工作台。Android/Harmony 应用包的版本服务部署配置仍需在各自发布切片中验证。上述属于后续独立验收切片。
