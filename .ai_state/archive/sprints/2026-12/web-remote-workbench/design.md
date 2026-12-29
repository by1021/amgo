---
sprint: "web-remote-workbench"
path: "System"
created: "2026-12-28"
req: ""
roadmap: "amgo-platform"
item: "web-remote-workbench"
base_commit: "f198c8f"
review_ignore: []
---

# Design — 浏览器/PWA 配对、项目和远程 Agent 工作台

## 背景

Host/连接器已完成，Web 已经具备 E2EE 配对、受保护 API、WS 会话恢复和项目/会话页面，但缺少一个可验证的远程工作台闭环：配对设备状态不可见/撤销，状态页不能一次列出 Host、项目和 Agent，重连后的客户端状态也没有统一可观测回归契约。

## 方案

复用现有 E2EE Manager、`protectedEndpoint`、`/api/dirs`、`/api/agents/diagnostics` 和 SessionService，不引入第二套认证或远程 IPC。新增最小设备控制面：列出当前已配对客户端的非敏感元数据并按 client ID 撤销；撤销同时关闭该客户端的 E2EE 会话，使 HTTP/WS 后续请求统一返回 `e2ee_session_missing`。Web 新增 Remote Workbench 状态面板，使用受保护 API 加载 Host diagnostics、项目和 Agent 状态，提供撤销设备操作；会话创建、流式消息、取消、权限响应继续复用现有页面和 WS 协议。客户端把配对后的 client ID 和当前 Host 状态持久化为可恢复的轻量状态，不在本地保存 pairing secret 以外的新密钥材料。

## 验收标准

- AC1: 已配对浏览器可通过受保护的 workbench snapshot API 一次获得 `host`、`projects`、`agents` 和 `connection` 字段；未配对请求返回 `401 e2ee_session_missing`，响应不含 pairing secret、传输密钥或文件内容。验证: `athena run --covers AC1 -- go test ./server/internal/api -run 'Workbench|Pairing|Diagnostics'`。
- AC2: 已配对浏览器可列出当前设备（client_id、created_at、last_seen_at、active），撤销指定设备后该设备的 HTTP 和 WebSocket 访问均立即失效；撤销其他设备不影响当前设备。验证: `athena run --covers AC2 -- go test ./server/internal/e2ee ./server/internal/api -run 'Device|Revoke|Pairing'`。
- AC3: Web Workbench 页面能展示 Host/Agent/项目状态，并从同一入口选择项目、创建会话、发送消息、取消回合和处理权限请求；现有 SessionService 的 request-ID 幂等和 `session.ready` cursor 恢复保持不变。验证: `athena run --covers AC3 -- node --test web/tests/workbench*.test.mjs && npm run typecheck --prefix web`。
- AC4: 刷新、断网重连和浏览器重启后，客户端重新执行受保护 bootstrap 与 `session.ready`，不自动重发未确认消息；已存在回合继续接收增量事件，重复完成回执不清除新回合游标。验证: `athena run --covers AC4 -- node --test web/tests/session-connection.test.mjs web/tests/workbench*.test.mjs && go test ./server/internal/api -run 'Reconnect|RequestID'`。

## 允许写集

- `server/internal/e2ee/manager.go`、对应测试
- `server/internal/api/http.go`、workbench/device handler 与测试
- `web/src/services/bootstrap.ts`、`web/src/services/session.ts`、workbench 组件与样式、对应测试
- `docs/architecture/current-amgo-baseline.md`、本 sprint 日志

## 不做

- 不实现 Android 原生客户端、Provider 档案 UI 或 Relay 服务改造。
- 不改变现有 E2EE 密钥协议、WS 消息格式和项目/会话持久化格式。
- 不把 pairing secret、transport key 或文件内容返回给前端状态接口。
