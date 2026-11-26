# S-R66-INTEGRATION 集成交件

2026-11-26，执行席 coder56solzzc.zzc。自测门通过，提交独立复核；不作现网 GO。

## 坐标与范围

- 工蜂 `wego-ai/dingwei`，分支 `coder56solzzc/r66-integration-20261126`。
- 基 `4eda905871962a5fc0c8de277d08dbfe884ab9b8`，冻结 Safari 件 `ce614f66a4ac70d865e9063da8ab919b41553134`；独立复核 `7f6d554512938ed5949bf0dfc41a154866a349d2`。
- 实际合入为 `git merge --ff-only` 快进，无冲突，无 merge／冲突处理提交。
- 独立版本提交暨 **SOURCE_COMMIT `22887ead7f0a0ebe3721e6e5204291bb8bf94a6e`**，tree `c503a24b4fb9cbd49cb61dd91d7685c3d019031d`，父即冻结 Safari tip。root／Go／helper 均为 **0.2.3.48**。最终交件在该源提交之后只追加 docs／OpenSpec 交接，不改变构建源。
- 不并其它候选，不做观察 O-1／O-3。版本提交仅 8 件：VERSION、version.go、两个 Go 版本测试、helper __init__、两个 helper 版本测试、local_context_roundtrip.py。保留不可变历史锚审计、lock 哈希、逐文件负测与三者同号保护；页面未增加版本串。
- 占号核查：2061 个远端 ref 名称，870 个可取 head tree；20261123 起／发布相关 99 refs（98 unique）完整覆盖，未发现 .48。1160 个历史 head 未抓取，不声称穷尽历史树。见 VERSION-OCCUPANCY.json 与原始 remote-heads-before.txt。

## 门读数

全部以 UID1001、剥继承 env、隔离 HOME、lock venv、短 TMPDIR=/tmp、TZ=UTC、PG strict=1／skip_ok=0 执行，逐命令白名单环境、UTC、rc 见 evidence/*.json。干净 detached SOURCE 工作树运行门与构建，报告写入另一个工作树。

|门|结果|原文|
|---|---|---|
|官方 `SOURCE_COMMIT=… bash build.sh /tmp/r66-local-artifacts-20261126/bin`|rc0|build-official.log.gz／json|
|其内真实调用完整 `scripts/run-build-tests.sh`|rc0；helper claude/codex 各 1368 例，inventory 100；另 Python 27 组、shell 2 组|同上；不是另外虚记一次完整门|
|`go test -p 1 -count=1 -json ./internal/m8 ./cmd/workpulse ./internal/version`|rc0；m8 PASS1849／SKIP29；cmd PASS326／SKIP8；version PASS7|go-full.log.gz、GO-COUNTS.json、SKIPS.json|
|`python3 tools/run-browser-regressions.py --receipt …`，不选格|rc0；**70 套全部 rc0**；含新 Safari UX Chromium／WebKit、PWA 四腿等正式注册套件|browser-all.log.gz、browser-full.receipt.txt|
|OpenSpec 1.16.0 `validate --all --strict`|69／0，rc0|openspec-strict.log.gz|
|check_coords.py|377 checked／0 missing，rc0|check-coords.log.gz|
|115 个迁移 SQL blob 与基线逐个比较|零差异、0 新增；全局 SQL diff 空|MIGRATIONS.json|

浏览器实测 Chromium 141.0.7390.37／WebKit 26.6；flood 推入 100000 条、5391/s，正式断言通过。另保留观测读数：agents 最大轮询间隔 5898ms，高于读取参考线 2000ms，runner 未将该观测量设为业务失败，未改阈值。

runner 内置 KNOWN-DEFECT（含 T-166 legacy interrupt 语义）原文单列 BROWSER-KNOWN-NOTES.json，按既有 runner 口径不阻断套件；不把这些已知缺陷写成新增断言通过，也不在本单顺手修。

Go 计数包含子用例；37 个 SKIP 全部逐名与原句列在 **evidence/SKIPS.json**：包括需专用真实 CLI／旧版二进制／故障矩阵／性能环境的用例，以及独立子进程 helper 分支与已登记 K13。未把它们写成 PASS；PG strict 未降级为无 PG。浏览器门独立运行，没有用 Go 中选装浏览器 SKIP 代替正式 runner。

迁移结论为源码账本/文件无变化；本单未触现网数据库，未将静态比较冒充现网迁移演练。

## 版本撤修

独立 SOURCE 工作树执行 6 把：root-lag、go-lag、helper-lag、bundled-lag、coherent-all-lag、lock-drift，均 rc1 且红在版本／lock 业务断言，恢复 rc0。每刀命中测试名见 VERSION-KNIVES.json，非编译／环境错误。未改已冻结 Safari 保护字节；其 22 把双引擎原撤修证据保留在 ce614f66 的原报告，本轮对正式注册正向全跑，未虚称重跑原22刀。

## 官方工具链与制品

先写 TOOLCHAIN.txt，再启动 build.sh。`readlink` 结果：
`/tmp/coder-r63-official-toolchain-cache/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin/go`。
`go version go1.22.2 linux/amd64`；Go 二进制 SHA256 `0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4`，与已收 r65 官方工具链相同；compile/link/asm 哈希与实际起止时间在 TOOLCHAIN。没有使用 Ubuntu／Debian 补丁 Go。

服务用户 UID1001 实际 `workpulse version` 输出：
```text
0.2.3.48 22887ead7f0a0ebe3721e6e5204291bb8bf94a6e
```

|本地件|字节|SHA256|
|---|---:|---|
|workpulse|44265624|`88fb4da9ee3c7dd8e96bd13429108edf7163c0739bfc1ba2dcdd923db8d765f4`|
|fcs|15614104|`5992d58d56116f6f9902fcfa5d91250f1e49db68769ff38bc0cca905d533163f`|
|file-service|9420952|`cc2888c867b87465292423314d0750c0d94837f3e1faa4b630a13f3c57c5ebd1`|
|nodeagent|6099096|`6a5c317a30f37eb3d73a80f75f5fd849074900d4af1a185966f15d451bb0da0b`|
|helper-source|312466|`58b9c77b511a9534404568a19432e97549912094e3a2e2f121b5e82e1955ec8e`|

helper 包真实调用 package_release.py，校验 manifest、72 members、版本/commit/tree/lock。lock SHA256 `5ef8d5815239c3e165ae6ede14559fb545cce4f59cc144f49e20d8162453d2a0`。所有二进制／包仅存本地 `/tmp/r66-local-artifacts-20261126`，未上传、未装到任何席位，不在 Git 内。

## View 单件与 Hub 文件边界

View 运行时改动仅 `view-service/renderer-canary-sse.html`：450970 B，SHA256 `02ae8a59f99df1733772d6784c640a62f4ccd962582f18306bb31a52eefe2e79`。View 下另外四件均测试 fixture／回归脚本，不需部署；完整清单 VIEW-CHANGES.json。

安装提示与更新按钮 JS、Console 外壳样式、两种登录页指引编入 Hub（internal/m8 的三个 Go 页面／handler 文件及 pwa-assets/client.js），不能只替 renderer 就宣称四项全部上线。各件 SHA 与部署归属见 RUNTIME-FILES.json；VERSION 元数据仍按既有 View 下发机制提供，不在页面源码硬写。

备回退件：本地已核 r65 源 `48a4affa929038f4b71fc5c1cc36b9227af84340` 官方旧四件 SHA；旧 renderer `21233dc04fed819f0abbdb6a21e86188291704591e1ed98275501829f3fdb6de` 已保留。详 ROLLBACK-REFERENCE.json。这是本地已核旧件参考，不是现网切前备份；生产切换、备份及回退由另行授权流程负责。

## 未闭合现场项

第3项原 macOS Safari 约14px白条未在 Linux WebKit 26.6 按像素复现，仍待龙光星原平台实测，**不判该现场项 PASS**；Chromium/WebKit 的输入尺寸、输入/发送命中与显式样式保护只证明所跑环境。本轮不扩展 O-1/O-3。T-04 保持未勾、不归档。

未部署、未推 main、未升级任何席位。后续由独立复核与组长安排预发、现场复测及上线窗口。
