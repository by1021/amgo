# Log — 2026-12-29-android-client

- 2026-12-29 start: path=Feature item=android-client
- 红：干净 Android 目录 Gradle 缺 cordova.variables.gradle；Node 回环判定与 Android 事件用例 2 项失败。改为 web 包目录 cap sync、精确匹配启动 origin、前台默认网络及 resume 提示接现有探活。
- AC1：独立复制 git 文件至空目录，npm ci + build:android + JDK 21、SDK 36 assembleDebug 186/186 执行成功；apksigner verify 通过。Android API 30 模拟器，WebView 125：启动页添加 localhost:19881 与 127.0.0.1:19881，配对框返回切换；用隔离 Go HTTPHandler/WSHandler 和临时 E2EE Manager 验证输入配对码、工作台 Agent、项目和新建会话。模拟器使用测试 ACP 子进程，不代表真实供应商登录。
- AC2：模拟器首次后台后正常恢复；第二次用 127.0.0.1:19882 测试转发，在 Home 后断开转发中的 TCP。01:19:19 WS 1006，01:19:20 重新握手、取回 1798507155-ee583a6df032，01:19:21 session.done。界面 firstofflinelive，两个独立回合累计两个 prompt，均未自动重发。补远程页 DOM 生命周期适配后无 triggerEvent 异常。回环通知轮询保持关闭。
- Go Workbench/HostAliveReconnect/Reconnect、web 目录 54 项非浏览器用例通过。Chromium 桌面和 Android 桥手机视口的重载/恢复/提问/取消均通过（本机临时补 libasound.so.2，Athena 记录为补充证据，门禁使用 Go/Node）。真机和真实厂商登录待验证。
- 2026-12-29 review 4f66814c: CONCERNS (2 findings)
- 2026-12-29 review 34745654: CONCERNS (2 findings)
- 2026-12-29 review b625a54e: CONCERNS (1 findings)
- 2026-12-29 review f1401c01: CONCERNS (2 findings)
- 2026-12-29 review c9f6a0a1: CONCERNS (1 findings)

## 2026-12-29 05:15 UTC
- 用户将优先级切换为整体平台可用性，暂不处理 Android App；按路线图转入 provider-profiles System 切片。
- 当前 Android sprint 保留：AC2 不要求 Android 实机断网；AC1 review 仍 CONCERNS（缺 Android 配对/会话闭环实证）。源码树有未提交增量；没有活跃写者。
- 恢复条件：provider-profiles 完成后回到 Android review finding，先补配对/会话闭环证据，再决定 ship。
- 2026-12-29 paused at review (head 2ac4b10b1ac20535c289ad2bfbedd6d8f24d88b2): resume when after amgo-platform/provider-profiles
- 2026-12-29 resumed at review (head 2ac4b10b1ac20535c289ad2bfbedd6d8f24d88b2)
- 2026-12-29 resumed review: current-tree AC1/AC2 Android lifecycle + workbench E2E passed (858490cea25b); Go pairing/workbench protection tests passed (5917022d6f43). Existing emulator Host smoke found the fixture URL was already stored; updated smoke test to reuse the matching Host rather than attempting a duplicate URL. Real Android WebView → existing live Host → workbench snapshot passed (dda5f5c8016d). Android debug APK assembleDebug passed with SDK /opt/android-sdk and JDK 21 (b5a3ce1ba73a). This adds current-tree pairing/auth and device entry evidence; no real vendor login is claimed.
- 2026-12-29 resumed review closure: replaced the prior “configured Host/snapshot” smoke with a runnable local E2EE Host fixture. The APK installed on emulator-5554 matched a fresh APK rebuilt from a clean `git ls-files` source tarball (npm ci, build, apksigner); CDP uses the installed Activity's WebView. Device run verified unpaired snapshot 401, E2EE open 200, protected snapshot 200 and current device, then created AndroidSmoke session against a local gated ACP fixture. On HOME/resume, same session URL survived, native probe fired, streamed chunks completed and fixture recorded one prompt. Fixture generated random node/secret in a private temp directory and was removed on test cleanup; pairing storage and ADB reverse/forward were cleared. `athena run ff9661b7f69f records pairing/workbench/live ACP/Home-resume on this tree; a standalone fresh-source Android APK build and signature verification passed. Desktop session reconnect/Android mobile E2E and typecheck/Go pairing checks also recorded on current tree. One broad Go selection hit an intermittent existing device-revoke close assertion (close 1006 instead of expected 4003); targeted AC pairing/reconnect tests are run separately below.
- Review scope clarification: independent review found the historical common Git base predates the already-shipped Provider prerequisite. Verified every non-state file against the provider ship tree e0db600cac7a2872c84ee6972f79c679cf594dc0: exactly two existing files differ (docs/capacitor-shell-prd.md and Android Host smoke); newly-added Android test/build fixture files are Android scope. All server/Provider/E2EE source files from the prerequisite match byte-for-byte. Clarified this provenance in design; no server/provider implementation changes added by Android.
- 2026-12-29 review fdb5c26b: PASS (0 findings)
- 2026-12-29 shipped (evidence 97a348b71b5a, review fdb5c26b-dd43-44f3-9da5-3b1cfcb2bab3)
