---
sprint: "release-0-1-1"
path: "Quick"
created: "2026-12-28"
req: "/tmp/amgo-release-0.1.1.md"
roadmap: ""
item: ""
base_commit: "98b4ae3"
review_ignore: []
---

# Design — release-0-1-1

## 背景
发布用户指定的 amgo v0.1.1，并将当前工作树同步到 GitHub。工作树已有大量未提交的项目更名与功能改动，按用户“同步 GitHub”授权纳入本次源代码同步；不丢弃或重置现有改动。

## 方案
将应用内版本标记及发布说明更新到 v0.1.1，执行 Go/Web 检查，检查发布所需签名配置，再按仓库发布脚本构建、同步并发布。签名密钥缺失时不伪造签名、不绕过 manifest 验证。

## 验收标准
- AC1: 版本标记和 release notes 均指向 v0.1.1。验证: athena run --covers AC1 -- git diff --check
- AC2: Go 与 Web 检查通过。验证: athena run --covers AC2 -- go test ./...
- AC3: GitHub main 与 v0.1.1 release/tag 同步完成，或准确记录阻断发布的环境前置条件。验证: athena run --covers AC3 -- git ls-remote --tags origin refs/tags/v0.1.1
