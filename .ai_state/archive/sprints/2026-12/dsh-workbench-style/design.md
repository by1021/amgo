---
sprint: "dsh-workbench-style"
path: "Feature"
created: "2026-12-29"
req: "docs/requirements/amgo-remote-agent-platform.md"
roadmap: ""
item: ""
base_commit: "d0cf364"
review_ignore: []
---

# Design — dsh-workbench-style

## 背景
用户要求仅调整 amgo 工作台风格布局，保留 MindFS 操作流程。参考 DSH Go 8d197d8 官方 docs/assets/f-agents-en-light.webp 的雾蓝背景、轻浮层、胶囊输入、分组和层级，不导入上游素材或逻辑。

## 方案
在现有 React 工作台视图模块中加作用域样式和语义类，保留侧栏、抽屉、任务看板及会话输入的组件顺序和交互；复用主题与字体变量，浅深色适配，保留自选主题。避免替换为新导航或新首页。

## 验收标准
- AC1: 桌面三栏、移动双抽屉布局保持，浅深色下工作台、任务分组、输入栏及面板有清晰层次，项目标签不互相覆盖，发送键在可视区。验证: athena run --covers AC1 -- node --test web/tests/workbench.e2e.test.mjs
- AC2: 保留打开工作台、设备撤销、项目切换、新会话、发送、回答、重连和取消路径；侧栏可开合，移动端仍可用。验证: athena run --covers AC2 -- node --test web/tests/workbench.e2e.test.mjs
- AC3: Web 类型检查、生产构建通过，不改服务端、通信和持久化。验证: athena run --covers AC3 -- npm --prefix web run typecheck 及 npm --prefix web run build

## 允许写集
web/src 工作台视图和样式、web/tests 对应回归测试。
## 不做
不改变操作流程、业务逻辑或发布部署，不改原生壳。
