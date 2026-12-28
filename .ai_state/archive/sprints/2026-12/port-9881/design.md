---
sprint: "port-9881"
path: "Refactor"
created: "2026-12-28"
req: ".ai_state/.runtime/port-9881.md"
roadmap: ""
item: ""
base_commit: "fc7e62a"
review_ignore: []
---

# amgo 默认端口迁移与本机部署

背景：默认端口散落在 CLI、服务端、relay、Web 代理、配置及文档中；只改配置会遗漏调用。跨模块 Refactor，旧端口由 MindFS 使用，必须保持现状。

- AC1: CLI、独立服务及缺省端口回退使用 9881，显式地址覆盖行为不变，Go 测试通过。
- AC2: Makefile、配置、Web HTTP/WS 代理、验证脚本、相关测试及中英文文档统一为 9881；受管源码和文档不再含旧端口，前端构建成功。
- AC3: 本机源码构建安装并启动服务；status 正常，HTTP 首页与 /health 在 127.0.0.1:9881 可用，MindFS 仍占用原端口。
