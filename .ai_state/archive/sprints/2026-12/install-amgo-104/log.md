# Log — install-amgo-104

- 2026-12-29 start: path=Quick item=
- 2026-12-29 AC1: npm --prefix web run build:android（JDK 21），签名和版本通过，com.amgo.app v0.1.0-6-ge1ff57b / 10007。
- 2026-12-29 AC2: 192.168.10.104:5555 安装 -r 成功，10005 → 10007，首次安装时间未变；安装包与本次构建 SHA-256 一致。冷启动 1743 ms，主 Activity 在前台；复查 UI 树含 WebView。两项测试通过（709f9648c240）。
- 2026-12-29 shipped (evidence 709f9648c240)
