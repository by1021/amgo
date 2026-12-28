# amgo 项目概览

amgo 是独立的自托管 Agent 工作台，包含 Go 服务端/CLI、Web/PWA 界面及移动端壳。源码结构、构建方式和运行边界以当前仓库及其自动化检查为准。

## 主要目录

- `cli/`：命令行入口、服务生命周期与安装/自动启动能力。
- `server/`：HTTP/WebSocket API、Agent 会话、文件操作、任务、通知和 Relay 能力。
- `web/`：React + TypeScript Web/PWA 客户端。
- `android/`、`harmony/`：移动端工程。
- `scripts/`：安装与构建辅助脚本。

## 当前边界

- Agent 工具与账户凭据由运行 amgo 的用户提供。
- 默认服务监听回环地址；远程访问需要用户明确配置网络与 TLS。
- 未实现或未验证的能力不应仅凭规划文档描述为已交付。

## 许可

amgo 使用 AGPL-3.0 发布。具体许可文本和第三方组件归属见仓库根目录 `LICENSE` 与 `THIRD_PARTY_NOTICES.md`。
