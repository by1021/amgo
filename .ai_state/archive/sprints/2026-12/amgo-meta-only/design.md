---
sprint: "amgo-meta-only"
path: "Bugfix"
created: "2026-12-28"
req: ".ai_state/.runtime/amgo-meta-only.md"
roadmap: ""
item: ""
base_commit: "03312e2"
repro_test: "server/internal/fs/fs_test.go"
review_ignore: []
---

# Bugfix — amgo 独立项目数据

## 当前行为
现有 .mindfs 会覆盖用户的存储偏好并让 amgo 复用其他程序的数据；启动发现也会误跳过该项目。依据 fs.MetaDir、MetaLocationForNewRoot 和 app.hasProjectMetadataDir，属于局部存储路径错误，高置信；不做迁移或目录结构重构。默认端口迁移属于已独立审查通过的 port-9881 sprint，现已单独提交为 03312e2，不属于本 sprint 差异。

## 期望行为
仅识别 .amgo 和 .amgo-project.json；不再探测旧目录或身份文件，不触碰旧数据。

## 不变行为
保留 project 默认值和 home 偏好、项目内 .amgo 优先级、同路径复用、异路径冲突保护和重命名。

## 验收标准
- AC1: 旧目录不影响位置选择及自动发现；两种模式分别读写项目内 .amgo 与 ~/.amgo/<rootID>，旧数据原样保留。对应回归测试先红后绿。
- AC2: home 仅认可 .amgo-project.json，拒绝只有旧身份文件的非空目录；现有优先级、冲突保护和改名用例通过。
