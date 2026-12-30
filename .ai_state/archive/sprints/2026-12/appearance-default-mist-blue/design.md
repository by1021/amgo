---
sprint: "appearance-default-mist-blue"
path: "Quick"
created: "2026-12-30"
req: "docs/requirements/amgo-appearance-default-mist-blue.md"
roadmap: ""
item: ""
base_commit: "e1ff57b"
review_ignore: []
---

# Design — appearance-default-mist-blue

## 背景

用户希望首次打开仍是原来的白色浅色背景，仅把雾蓝色作为外观菜单中的可选主题；需求见 `docs/requirements/amgo-appearance-default-mist-blue.md`。

## 方案

在现有 appearance service 中新增 `mist` 模式，将无存储值的回退从 `system` 改为 `light`；在 FileTree 外观选项中加入雾蓝色；在全局 CSS 增加 `data-theme="mist"` 变量覆盖。保留“跟随系统”作为显式选项，避免改变已有用户的选择语义。

## 验收标准

- AC1: 未设置 `amgo-appearance-mode` 时，`getAppearanceMode()` 返回 `light`，且不因系统深色偏好切换；验证: `athena run --covers AC1 -- sh -c 'cd web && npm run typecheck'`。
- AC2: 外观菜单提供“雾蓝色”选项，选择后写入 `mist` 并应用 `data-theme="mist"`；验证: `athena run --covers AC2 -- sh -c 'cd web && npm run typecheck'`。
- AC3: `data-theme="mist"` 定义工作台、顶栏、面板、内容区、菜单和代码区的雾蓝色变量，既有主题变量保持不变；验证: `athena run --covers AC3 -- sh -c 'cd web && npm run build'`。
- AC4: Web 类型检查与生产构建通过；验证: `athena run --covers AC4 -- sh -c 'cd web && npm run typecheck && npm run build'`。

## 允许写集

- `web/src/services/appearance.ts`
- `web/src/services/quickSwitch.ts`
- `web/src/services/configTransferData.ts`
- `web/src/components/FileTree.tsx`
- `web/src/i18n/locales/zh-CN.ts`
- `web/src/i18n/locales/en-US.ts`
- `web/src/index.css`
- `web/src/layout/workbench.css`
- `docs/requirements/amgo-appearance-default-mist-blue.md`

## 不做
