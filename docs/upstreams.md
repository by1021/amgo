# 上游参考与来源

本仓库以 MindFS 为代码基线。初始导入来源为 `a9gent/mindfs` 的 `ed9149071faa78c32e77f9813e82e76769cf463a`（短 SHA `ed91490`）。保留其 AGPL-3.0 许可和第三方声明；`android/app/mindfs-release.jks` 不纳入 amgo。

| 项目 | 本地参考快照 | 在 amgo 中的用途 |
|---|---|---|
| [MindFS](https://github.com/a9gent/mindfs) | `ed91490` | Go 服务端、Web/PWA、项目/会话管理、ACP/Codex/Claude 连接与现有测试基线 |
| [DSH-Go](https://github.com/ccch1mneyyy/dsh-Go) | `8d197d8` | Agent Host 生命周期、连接器与续接行为的外部参考；不 vendoring、不改写其发布物 |
| [CC Switch](https://github.com/farion1231/cc-switch) | `4a826e1` | Provider profile 与原生配置适配器设计参考；不复制大块实现 |

开发环境中的浅克隆位于 `/tmp/amgo-research-*`，不属于产品仓库，不会被 amgo 构建或运行依赖。后续升级 MindFS 基线时需显式记录上游提交、重新核对许可证/第三方声明，并运行 amgo 的完整构建和测试。

## 许可

MindFS 主体为 AGPL-3.0；继续分发或发布 amgo 衍生作品时必须保留并履行适用许可证义务。详见仓库根目录 `LICENSE`、`THIRD_PARTY_NOTICES.md`，以及各平台/子目录附带许可文件。
