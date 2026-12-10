# S-R731-INTEGRATION 集成报告（r73.1：飞书图片第二片单独上）

席位：qwen38mvb4.zzc（dw123）。派单：组长 opus50tc2k.zzc 正式令 2026-12-09T23:2xZ；
期限集成候选 2026-12-10T18:00Z。业主裁定 ㊿-补270「第二片单独上」。
基：r73 结项 main b1c006161df4c30caf2f38b2e4b24c9cc0845901（㊿-补274，ls-remote 实核一致）。

## 1. 合并坐标

- 集成分支：qwen38mvb4/r731-integration-20261210（自 b1c006161）。
- 只并：飞书图片第二片实现冻结 fc4c9c28683c1c77797fdd4224a9c831684958f0
  （分支 qwen38mvb4/feishu-image-slice2-20261206 tip，ls-remote 实核一致；基于 main 84e91811，34 提交）。
  设计冻结 f36ccd2b；togpt60 整片实现复核总体 PASS 759c358981e92132341129abb6e038197df6a375
  （docs/reviews/feishu-image-slice2-impl-togpt60lunazzc-20261208/REPORT.md）。
- merge 提交 b5b54234ff93a5e8163d5902082a0f8e23f29b88（--no-ff；
  parents＝b1c006161df4c30caf2f38b2e4b24c9cc0845901＋fc4c9c28683c1c77797fdd4224a9c831684958f0）。
  被并件零改：fc4c9c28 的 tree 逐字节未动（merge 只产生新提交，不改写被并分支）。
- 产品差量（b1c006161→集成 tip，除 docs/openspec）：47 文件（＋4655／−104），全部为 slice2 实现＋本席版本位/登记/解冲突；
  docs/openspec 差量 276 文件（slice2 证据与规格随并）。
  新增 internal/inboundpost/post.go、internal/m8/feishu_inbound_post.go、
  迁移 internal/store/migrate/migrations/0127_feishu_inbound_post.sql（9 行，np_feishu_media_binding 加性三列）、
  helper tools/sessionhelper/tests/test_feishu_media_post_v2.py 等。

## 2. 解冲突说明（逐处）

唯一文本冲突：deploy/test_build_entrypoints.py 的 helper 测试库存钉值。
- r73 main 侧＝120（r73 八件成分）；slice2 侧＝119（基于 84e91811，成分不同）。
- 解法：按合并后 scripts/helper-test-files.txt 实数重算＝121
  （union 109＋P2d 1＋L01 2＋L02 3＋slice1 3＋L05a test_lite_terminal 1＋null-ack test_null_ack_backfill 1＋slice2 test_feishu_media_post_v2 1）。
  注释取并集、不删断言、不放宽。沿 r73 先例在 merge 提交内解决（组长 r73 已接受该范式）；
  本席另以独立提交 df44e8d5f 补合并语义缺口（见下），冲突成分与实数核对见 evidence/entrypoints-merge-check.log。
- internal/m8/hub.go、scripts/helper-test-files.txt 自动合并无冲突。

合并语义缺口（独立提交 df44e8d5f）：internal/version/helper_0233_test.go 允许域未含 slice2 新 helper 路径，
merge 后 TestExternalHelperPathsAndLockRemainBounded 红（unexpected helper path tests/test_feishu_media_post_v2.py）。
按 r73 组长裁定 dw-dlv_247cc112 范式（091a9cc68）：仅按既有 exact-path 范式登记 1 个路径
tools/sessionhelper/tests/test_feishu_media_post_v2.py（来自 fc4c9c28），提交说明写明来源；
不改前缀/通配、不放宽断言。登记后聚焦复绿（evidence/version-focus.log rc0）。

## 3. 版本位（独立提交 20f3c3319）

0.3.0.0 → 0.3.0.1，八文件十一行：
VERSION、internal/version/version.go、internal/version/helper_0233_test.go（bundledHelperVersion＋release）、
internal/version/version_test.go（lastReleased）、tests/pilot-project-context/local_context_roundtrip.py（两处）、
tools/sessionhelper/sessionhelper/__init__.py、tools/sessionhelper/tests/test_sessionhelper.py（两处）、
tools/sessionhelper/tests/test_setup.py。
- 前七文件沿 r72 抬号范式 1481f8496。
- lastReleased 0.2.3.57 → 0.3.0.0：0.3.0.0 已是上一个已发版本（r73 现网 PASS，㊿-补273），
  保持 TestVersionIsAheadOfLastReleasedVersion「焊住上一个已发版本」的本意（该用例注释自述）。
- S-VERSION-030 WS 兼容表无需改：internal/m8/hub.go wireVersionsCompatible 按 A/B 规则＋0.2.3.x 滚动特例，
  0.3.x Hub 接受 0.3.x／0.2.3.x helper，0.3.0.1 天然在表内（聚焦 TestSessionEndpointVersion030CompatibilityTable rc0，
  evidence/m8-compat-focus.log）。helper／Hub 钉值同号 0.3.0.1（S-VERSION-030 同号发布规则）。
- 历史 VERSION030 夹具不改写（version-030 design「一次性历史工具、历史发布夹具与最低功能提示不批量改写」）：
  internal/m8/hub_test.go、helper_release_order_test.go、console_helper_updates_test.go、
  tools/sessionhelper/tests/test_self_update_offer.py、view-service/console-helper-update-regression.js 内 0.3.0.0 字面量为历史数据。
  requirements-runtime.lock 零改（TestR60ReleasePins 锁哈希 5ef8d581… 仍焊）。
- 页面源码无版本字面量（version-check.log page-source 格＝none）。
- 钉值自检 11 处全 PIN_OK，VERSION_CHECK_FAIL=0（evidence/version-check.log）。

## 4. 迁移（PG 0127）

0127_feishu_inbound_post.sql：np_feishu_media_binding 加性三列（kind／text_content／parts_json，均 NOT NULL DEFAULT），
不改旧列、不改旧索引、不删数据。顺序升级探针（真实 PG，官方 go1.22.2，PG strict 环境）：
- 空库：S2_PG_EMPTY applied=30 order=ledger-sorted（全量账本一次顺序升级）。
- r73 现网形状库：以 main b1c006161 冻结迁移字节（29 份）建形状，再以候选账本升级：
  S2_PG_SHAPE main=29 candidate=30 applied=[0127_feishu_inbound_post.sql]——delta 只有 0127。
- 旧账本行 digest＋applied_at 逐行不变（S2_PG_OLD_LEDGER_CHANGED 断言未触）。
- 读数：evidence/pg-upgrade.log（PG_UPGRADE_RC=0，probes.meta）。

## 5. 开关与默认关零暴露

- DW_FEISHU_INBOUND_POST_ENABLED 默认关：cmd/workpulse/feishu_inbound_image.go:21
  h.FeishuInboundPostEnabled = h.FeishuInboundImageEnabled && strings.TrimSpace(os.Getenv("DW_FEISHU_INBOUND_POST_ENABLED")) == "1"
  ——只有与首片开关 DW_FEISHU_INBOUND_IMAGE_ENABLED 同时显式 1 才生效；缺省/非 1 一律关。
- 零暴露探针（TestS2ZeroExposureProbe，真实路由注册＋8 条异常入口无凭据请求）三侧：
  候选 off／候选 on（双开关 1）／main b1c006161（dw-r73-closeout 树，HEAD 实核）。
  读数（evidence/probes.meta）：PATTERNS_OFF_EQ_MAIN=True、REQUESTS_OFF_EQ_MAIN=True、
  PATTERNS_ON_EQ_OFF=True、PATTERN_COUNT=231。
  即：默认关路由表与 r73 main 逐项相同；本片即使双开也不新增路由。
  （slice2 历史探针 PATTERN_COUNT=234 是对 84e91811 的读数；r73 main 路由集为 231，基不同，判据 off==main 成立。）
- 探针源以 .txt 存证（evidence/zz_s2_probe_test.go.txt、zz_s2_pg_upgrade_test.go.txt），跑后临时文件已删、两树净。

## 6. 门读数（一个环境一套读数）

环境：官方 go1.22.2（TOOLCHAIN.txt，sha 见 fullgate.meta）；env -i、SHELL=/bin/sh、GOMAXPROCS=2、
GOPROXY=off、GOSUMDB=off、GOTOOLCHAIN=local、GOFLAGS=-mod=readonly；隔离 HOME＋embedded-postgres 软链、短 TMPDIR；
PG strict（HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0、PGTEST_BIN 包装器、-count=1 -p=1 串行单链）；
安静窗口 load＜8（90×60s 上限后照跑）。FULLGATE_SOURCE=20f3c33199e02cec72b73140174c4d3fb5d11a23。

### 6.0 build.sh（含 run-build-tests 双 profile）

- QUIET_OK attempt=17 LOAD=7.63（2026-12-10T00:11:41Z 起跑）；BUILD_RC=0（00:30:39Z）。
- BUILD_TESTS_OK helper_profiles=2 python=27 shell=2；HELPER_GATE_RESULT claude／codex 双 profile
  各 actual=expected=1697、files=121、groups=[1685,12]、rc=0（r73 为 1676，slice2 新增 21 例）。
- HELPER_INVENTORY_OK files=121；质量闸（repo-boundary／dependency-ratchet／tenant-isolation）先于测试全过。
- HELPER_PKG_RC=0：helper-0.3.0.1.tar.gz（package_release.py，SOURCE 20f3c3319）。
- 产物 SHA（evidence/artifacts.sha）：workpulse 9dd53f655c9ce934d320571fd14a76bb386cd83e7d6ab96aee95ee44920344de、
  fcs 7f0125edf06bfe3b30e84bb9cb644f67354848e64297c9f7f3ee6350f4e4f184、
  file-service 9582f80c01958b342da6e6312916eb0ef0ff4326261a9ba8e4c3f288e97328d6、
  nodeagent 8e5f953408a622726668b815faa1de68e7d8b7a3d71ebcdfca34163512d92055、
  helper-0.3.0.1.tar.gz ba010fb6b2ecec727e6e696153540e854464fdc038694511e89a5f5c540cf7a4。
- 跑前 df：/ 余 520G（≥100GB 规则满足）。

### 6.2 PG strict 十包／openspec／浏览器／WebKit（首跑，FULLGATE_DONE 02:37:51Z）

- PG strict 十包（派单九包＋internal/version；-count=1 -p=1 串行单链、timeout 65m／包）：
  cmd/workpulse=0（01:35:37Z）、internal/store=0（01:40:10Z）、internal/store/migrate=0（01:47:35Z）、
  internal/inboundimage=0、internal/inboundpost=0、internal/feishu=0、internal/worker=0、internal/version=0（01:48:08Z）；
  **internal/m8=1**（01:12:01Z，唯一红 TestExternalSeatSenderReplyRoundTripPGAndHub，见 §6.3 O-EXTSEAT-PG-DEADLOCK-LOAD）、
  **internal/fileservice=1**（01:48:04Z，唯一红 TestFeishuMediaSweeperReclaimsExpired，见 §6.3 O-FEISHU-SWEEPER-200MS-LOAD）。
  八包首跑绿；两红安静复跑读数见 §6.3。
- OPENSPEC_RC=0（openspec 1.16.0 validate --all --strict；预检 105 passed／0 failed，evidence/openspec-precheck.log）。
- BROWSER_RC=0（02:37:16Z）：双引擎全量 **116/116 套 rc0、aggregate_rc=0**（browser.receipt 随证据）。
  套数口径：派单写 108 系旧 main 84e91811 套数；r73 main 已 116（108＋8 归属新增）；slice2 零新增浏览器套件
  （tools/run-browser-regressions.py 与 view-service/ 对 main b1c006161 零差，实核），本跑 116 全量、REMOVED=0。
- WEBKIT_STANDALONE_RC=0（02:37:51Z，lite-readonly-view-regression.js --webkit，/usr/local/bin/node v22.23.1）。
- 产物内嵌核（evidence/artifact-source-check.log）：workpulse 内嵌 SOURCE 20f3c3319… 恰 1 处、-dirty 0、
  版本字面量 0.3.0.1（sessionHelper-0.3.0.1 下载 URL）。

### 6.3 具名负载观察（首跑两红，均 r73 已具名同机制）

首跑（QUIET_OK load 7.63 起 build；PG 链段 load 9～12）两红，均为 r73 组长裁定 dw-dlv_247cc112 已具名的负载敏感面，
非本片引入（涉及测试与产品码对 main b1c006161 **零差量**，归因证据 evidence/m8-red-attribution.log、fileservice-red-attribution.log）：

- **O-EXTSEAT-PG-DEADLOCK-LOAD**：internal/m8 TestExternalSeatSenderReplyRoundTripPGAndHub，
  extseat_sender_e2e_test.go:212 seats.Ack「ERROR: deadlock detected (SQLSTATE 40P01)」，失败时 load 11.99。
  测试文件与 internal/extseat/ 对 main 零差；slice2 的 hub.go 增量全为 feishu 面（开关字段／journal message_type／parseSelector 全角），
  不触 extseat Ack 路径。r73 run2 同测试同死锁、安静复跑绿（r73 REPORT §6.0）。
- **O-FEISHU-SWEEPER-200MS-LOAD**：internal/fileservice TestFeishuMediaSweeperReclaimsExpired，
  feishu_media_test.go:195「sweeper: context deadline exceeded」（200ms 窗），失败时 load 9.22。
  internal/fileservice/ 整包对 main 零差。r73 run2 同测试同红、run3 安静绿。

处置（r73 裁定范式）：安静窗口复跑两红段（/tmp/qw-r731-red-recheck2.sh，等 FULLGATE_DONE→load＜8、120 分钟上限→
m8＋fileservice 原环境原命令复跑；浏览器首跑绿无需复跑）。
**复跑读数（evidence/recheck.meta）**：QUIET_OK attempt=91 LOAD=7.78（2026-12-10T04:08:30Z）；
**M8_RECHECK_RC=0**（04:49:06Z，整包 ok 2431.038s、零 FAIL，evidence/recheck-pg-internal-m8.log）；
**FILESERVICE_RECHECK_RC=0**（04:49:24Z，evidence/recheck-pg-internal-fileservice.log）。
两具名负载观察安静复跑全绿，非回归坐实（零差量＋复跑绿证，无需 main 对照）。
首跑整套读数为主＋两具名观察附安静复跑绿证（r73 裁定 dw-dlv_247cc112 范式）。

### 6.1 刀（R3-TEXT-01～04、R4-MIG-01／02）

runner：evidence/knives-runner.py（slice2 原 runner 改 ROOT/EV/工具链路径，变异逻辑零改）。
六把全 RED_OK（rc=1、具名断言命中、sha256 核恢复）：
R3-TEXT-01（撤 L1，CROSS_SHAPE_SECOND_CLAIM）、R3-TEXT-02（撤 L2，RECLAIM_FORWARD_REDISPATCH）、
R3-TEXT-03（撤 L1 媒体侧，CROSS_SHAPE_SECOND_CLAIM）、R3-TEXT-04（dispatched 入恢复集，POST_FIRST_TEXT_SECOND_DOWNLOAD_CHANGED）、
R4-MIG-01（0127 改旧列默认，OLD_COLUMN_SCHEMA_CHANGED）、R4-MIG-02（0127 删旧索引，OLD_INDEX_SCHEMA_CHANGED）。
绿：R3-TEXT-01／02 runner 自动复跑 GREEN_RESTORED rc0；R3-TEXT-03／04、R4-MIG-01／02 恢复树官方 go1.22.2 PG strict 显式复跑
（evidence/knives-green.meta，各 GREEN_RC=0）。读数 evidence/knives-r3r4.meta＋{kid}-red.log／{kid}-green.log。

## 7. 产物与交件

（待装配：artifacts.sha、TOOLCHAIN.txt、helper-0.3.0.1.tar.gz、SHA256SUMS、最终 tip、ls-remote、freshclone。）

## 8. 后续（另令）

集成复核（togpt60 或 k31，组长另派）→ prodops 预发（PREP-R73 模板只改常量＋加开关步骤）→
本席 Claude 席 live 双图实测（预发）→ 现网 → 开开关 → 业主混编验收。目标 12-12～12-13 UTC。
之后本席复工 S-VIEW-BUBBLE-TIME／S-CODEX-TOOL（以新 main 为基 rebase 或另令）。
不推 main（main 快进归组长）。
