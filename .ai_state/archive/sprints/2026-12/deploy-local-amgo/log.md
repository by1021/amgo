# Log — deploy-local-amgo

- 2026-12-29 start: path=Quick item=
- 2026-12-29 AC1: make install PREFIX=/root/.local VERSION=v0.1.0-6-ge1ff57b；二进制、配置资源和 Web 目录与构建一致。安装布局、版本及健康检查等 Go 测试通过（ed69cc7e7cf0）。
- 2026-12-29 AC2: amgo.service enabled、active，CLI 与 systemd PID 一致，监听仅 127.0.0.1:9881，/health 为 ok（44e4f70d75fc）。Playwright 加载首页、入口 JS 与工作台控件，无页面异常及本地 HTTP 错误（d96c3100fad2）。
- 2026-12-29 shipped (evidence d96c3100fad2)
