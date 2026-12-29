# 二进制入口：报告

**怎么读这份报告**：没有标记的句子，数与名单由日志、源码或原稿清单算出。句尾标「（自述）」的是作者写的，不是读数。表里的说明一列也是作者写的。

原稿留在私有侧，不迁。（自述）
原稿编号 R05-0001，sha256 `43f3fd907490ca8de5fd5cd2f0b22396dc24962e4297e4692db8bdde9d4b559a`，入库 2026-12-26T03:12:24Z。编号与 sha256 取自原稿清单，入库时刻取自 `docs/readings/INDEX.md`。
原稿没有写明取数日。（自述）

## 结论

- 7 把刀，对着 7 条接口要求。变异器只跑 `internal/dw05hub` 与 `cmd/dw05hub` 两个包，在这两个包的用例里，每把只红它自己那一条。
- 首次建库的权限由入口自己收紧，不依赖外部 umask。（自述）
- 登录与设备两条路径只挂了入口，业务实现不在这一批。（自述）

## 判据的形状

下表取自日志，取数时刻 2026-12-29T04:50:05Z 至 2026-12-29T04:50:13Z，日志 sha256 `c5f526cd49c20523e6a4f0d659d77b006a5e0ee377ffafed30fa524632af2ec0`。
日志是真跑出来的，这一点机器核不了。（自述）
那一跑的源码摘要是 `6cc1dc4e6b84faf63fccf3d167eed6ff8d6058f421f5c6a340a33ca3cd66e4f8`，与本仓当前的 `internal`、`cmd` 与入口变异工具一致。
要求的原文在 `cmd/dw05hub/README.md`，用例在 `internal/dw05hub/entry_test.go`，变异表在 `tools/dw05-entry/mutations.py`。日志留在私有侧。（自述）

| 改坏什么 | 哪条要求 | 红在哪一条 |
|---|---|---|
| 把入口包改成不是可执行的包 | R1 | `TestR1_EntryPackageIsExecutableMain` |
| 让 `-version` 先去碰外部依赖 | R2 | `TestR2_VersionFlagPrintsCommitAndTouchesNoDependency` |
| 自报版本时不取统一的提交号 | R3 | `TestR3_VersionStringTracksInternalVersionCommit` |
| 容器内只监听回环，端口转发就连不上 | R4 | `TestR4_ConfigReadsThreeEnvNamesWithImageDefaults` |
| 加一个读证书文件的函数 | R5 | `TestR5_EntryReadsNoTLSCertificate` |
| 注册路由时剥掉 `/dw05/` 前缀 | R6 | `TestR6_RoutesAreRegisteredUnderFullDW05Prefix` |
| 建库前把 umask 放回常见的 0022 | R7 | `TestR7_FirstRunCreatesDatabaseFilesAt0600` |

## 没有证明什么

读证书那一条是源码扫描。把名字在运行期拼出来，或经中间包间接读，它拦不住。（自述）
