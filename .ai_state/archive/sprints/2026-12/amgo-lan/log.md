# Log — amgo-lan

- 2026-12-30 start: path=Quick item=
- 2026-12-30 AC1: make install 同源版本；active/enabled，NRestarts=0；localhost 与 192.168.10.104 HTTPS health 均 200；E2EE 未配对快照 401。nftables 测试断言 LAN 子网放行、Redroid 的 docker0 /32 放行、其余 9881 流量 drop，并校验重启持久规则文件（37bb5811af58）。
- 2026-12-30 AC2: Android WebView 连接 LAN HTTPS Host，配对成功，受保护工作台快照 200 且 E2EE 标志存在（f6d9781fdc4c）；桌面安全上下文 HTTPS 配对后加密快照 200，未配对 401（cc7be2dab394）。配对限流要求请求相隔 3 秒，分开复测通过。
- 2026-12-30 shipped (evidence cc7be2dab394)
