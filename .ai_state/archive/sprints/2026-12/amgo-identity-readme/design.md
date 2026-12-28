---
sprint: "amgo-identity-readme"
path: "System"
created: "2026-12-28"
req: "/tmp/amgo-identity-req.md"
roadmap: ""
item: ""
base_commit: "98b4ae3"
review_ignore: []
---

# Design — amgo-identity-readme

## 背景

清理当前产品旧品牌身份，并让双语 README 成为准确、独立、可操作的项目入口。仅保留必要法律归属。

## 方案

迁移当前产品源码、资源、构建配置与活跃文档中的品牌名/内部标识；保留用户本地旧数据原样。重写英文和中文 README，以当前源码/Makefile/配置为准。第三方版权/许可证声明保持准确，不误导为自有代码。

## 验收标准

- AC1: 当前应用身份、代码/资源命名和活跃文档均使用 amgo；仅保留旧安装静态资源路径的兼容读取和必需法律归属，旧项目/用户目录数据及浏览器 localStorage 偏好均可兼容读取迁移，新键优先；不删除或覆盖用户数据。验证: athena run --covers AC1 -- bash -c 'cd server && go test ./internal/fs ./app'
- AC2: README.md 与 README.zh.md 均完整描述 amgo，安装/开发命令与仓库脚本对应，不包含其他产品/项目的介绍或对比。验证: athena run --covers AC2 -- npm run verify:readmes
- AC3: 许可证归属准确，Go 与 Web 检查通过。验证: athena run --covers AC3 -- bash -c 'cd server && go test ./... && cd ../web && npm run typecheck && npm run build && npm run test:storage-migration'

## 允许写集

当前源码、平台配置/资源、活跃文档与双语 README；不改历史 Athena 归档或本地忽略的数据。

## 不做

不删除 `.mindfs/` 等现存本地状态；不移除法定第三方许可证/版权归属。
