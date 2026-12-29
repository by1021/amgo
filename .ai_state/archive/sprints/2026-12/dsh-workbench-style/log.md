# Log — dsh-workbench-style

- 2026-12-29 start: path=Feature item=
- 2026-12-29 impl: 仅调整 Web 工作台的布局和主题。保留桌面三栏、移动双抽屉与原有业务回调；无原生端、服务端、协议或供应商配置改动。
- polish: 窄侧栏项目标签分行、平板菜单限宽，恢复刷新按钮前 6px 间距，隐藏已折叠栏的边框；补了实际浏览器尺寸与交互断言。额外测试从根目录执行时有相对路径错误，切至 web 后定位并修复间距回归。
- 验证（5f33f7dfee48）：web 下非 E2E/非 smoke 测试 58/58 (24de52704c72)，工作台 Chromium 桌面和 Android Host 模拟 2/2 (a87bf6daae9a)，typecheck (2a7a4c66bcb7)、生产构建到临时目录 (824d0a5bef6c) 均通过。构建有依赖注释及大包警告。
- 目视检查：中文模拟数据，桌面及手机的看板、会话和弹窗，亮暗两色。临时截图 /tmp/amgo-style-check/{home,chat,dark,panel}{D,M}.png。未测真机，未发布或重启现有服务。
- 2026-12-29 review 36892647: PASS (1 findings)
- 2026-12-29 shipped (evidence a408e683bd97, review 36892647-6415-4b57-b4aa-681fa3b3865b)
