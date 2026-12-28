---
sprint: "republish-0-1-0"
path: "Quick"
created: "2026-12-28"
req: "/tmp/amgo-republish-v0.1.0.md"
roadmap: ""
item: ""
base_commit: "6a7202d"
review_ignore: []
---

# Design — republish-0-1-0

## 背景
用户要求删除 GitHub 上旧 v0.1.0 Release，并将当前 amgo 源码重发为 v0.1.0。旧签名私钥不可用，需新建 Ed25519 签名密钥；新二进制信任新公钥。旧版 v0.1.0 客户端因版本号相同不会自动更新，需手动安装重发版。

## 方案
将所有发布版本标识回设为 0.1.0，生成密钥并将私钥仅保存在本机配置目录，公钥通过发布构建参数嵌入二进制。先构建并验证签名清单，再移除旧 GitHub Release/tag、为当前提交重建 v0.1.0 Release 与 tag。

## 验收标准
- AC1: 版本标识与 release notes 均为 0.1.0，当前代码检查通过。验证: athena run --covers AC1 -- go test ./...
- AC2: v0.1.0 产物 manifest 使用新 key 签名且校验通过。验证: athena run --covers AC2 -- make verify-release TAG=v0.1.0
- AC3: 远端 v0.1.0 Release 指向当前代码，并含已验证构建产物。验证: athena run --covers AC3 -- gh release view v0.1.0
