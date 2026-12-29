# Issues

| id | 类型 | 级别 | 一句话 | 发现于 | 去向 | 状态 |
|---|---|---|---|---|---|---|
| G-001 | gate | — | 全量 Go 测试被既有 relay 用例 TestManagerPollTerminalBindStatusStopsPolling 拦截：连续 3 次均在 5s 超时，pending code 未清理；失败发生于 server/internal/relay/service_test.go:407，本 sprint 未 | host-agent-connectors | 2026-12-28 测试改为等待 finishPolling，再校验 expired、pending 为空且只请求一次；race -count=50 通过，证据 14be93a9c | closed |
| B-001 | bug | P2 | TestRelayConnectionPreferenceResponseSurvivesReconnect 曾出现 session shutdown（34886fd801d3）；单测 20 次及全量复跑通过，区别于 AC6 绑定过期轮询。 | server/internal/api/http_relay_connection_test.go:132 | Relay 连接偏好：检查换连接与旧流关闭时序 | open |
| G-002 | gate | — | runtime-run snapshot excludes tracked server/internal/api/http_config_transfer_test.go as secret_pattern, so the provider API fixture suite cannot compile in th | 2026-12-29-provider-profiles | 2026-12-29 Moved non-secret test helpers into config_transfer_test_helper_test.go; runtime  | closed |
