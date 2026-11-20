# S-C5-ARCHIVE 实现交件报告（qwen38mvb4.zzc）

分支 qwen38mvb4/c5-archive；基线 5248e813（r62 集成第一段）；设计冻结 0f7bea51（PM01～PM05 全部已裁）。
迁移号按组长 45873c54 令占**应用库 0082**（0078～0081 归 r63 N-6 等片；设计稿原 0078 已同步改写）。

## 〇 范围与载体

- 载体＝既有终态 dead＋last_error='archived_pre_upgrade'＋五标记列（archived_at／archived_from／archive_cutoff／archive_batch／archive_operator），不新增 state 值（PM01 甲）。旧二进制全部负向终态排除表天然排除归档行：零覆盖／零通知／零重投／零崩溃（C5A-006）。
- 范围谓词：created_at 严格早于按席 cutoff ∧ state∈{admission_unknown,injected,delivered} ∧ archived_at IS NULL；边界（created_at＝cutoff）不归档；行永不删，archived_from 保原态（C5A-001）。
- 运维面＝workpulse delivery-archive CLI（PM04）：--operator 必填、按席 --seat、--cutoff RFC3339、--source helper_update_audit|ops_host_record、源一 --job-id 必填＋服务端复核（confirmed 审计 ts 逐字相等＋app_config job 版本＝0.2.3.41＋席位名匹配）、缺省 dry-run、--apply 带 --expected-total 护栏、≤500 行分批短事务、幂等、审计 action=delivery_archive_applied（C5A-002）。
- 升级资格门：session_endpoint.version 逐字＝0.2.3.41，未升级席 fail-closed 拒绝（C5A-S011）。cutoff 读法 PM05 甲：源一 helper_update_confirmed 审计 ts（本轮 Hub 驱动升级主轨）；源二少数手工席宿主 launcher 日志，运维背书＋审计留痕。
- 投影面：inbox_lag 转发扣减「归档∩上报 unknown」＋逐件状态 archived 阶段（C5A-003）；两个回放出口（内网 SSE HandleInternalViewEvents＋console mux serveMuxSources）把归档件旧 delivery_update 改写为终态 archived（C5A-005）；渲染器终态标签「历史·未送达（已归档）」、移出 unknown 跟踪与待提交区、无重发（C5A-004/005）。
- N1 不通知类：archived_pre_upgrade 不在 model.DeliveryFailureReasonAllowed allowlist；归档 UPDATE 故意不经 markDead／enqueueDeliveryFailureNoticeTx；N-6 终态分类表对接说明见 design §2（组长转 togpt60）；G15／K10 钉值（C5A-S017）。

## 一 改动清单（产品）

| 件 | 改动 |
| --- | --- |
| internal/store/migrations/0082_c5_delivery_archive.sql | 新增：五可空列＋部分索引，无回填 |
| internal/store/session_delivery_archive.go | 新增：候选清单／分批归档／归档集查询／逐件标记／endpoint 版本／审计读 |
| internal/store/sqlite.go | 🔴 根因修复（超原设计文件清单，提请复核注意）：runMigrations 的 0066／0068／0069～0077 分支原无条件清 legacy 标志，致丢账旧库在补账后重放后续迁移；0082 是 0066 之后首个非幂等迁移，首次暴露（详见披露） |
| internal/store/openspec_confirmation_migration.go | migrateOpenSpecConfirmation 返回 applied：仅真执行（对象全缺）为 true，核验补账为 false |
| internal/m8/delivery_archive.go | 新增：可选存储能力断言＋回放改写（终态 archived 投影） |
| internal/m8/inbox_lag.go | 扣减重构（DB 查询出 h.mu）＋逐件 archived 阶段 |
| internal/m8/terminal.go | 内网 SSE 回放出口接改写（1 处） |
| internal/m8/console_mux_transport.go | console mux 回放出口接改写（1 处） |
| cmd/workpulse/delivery_archive_cli.go | 新增：CLI 全链（校验／资格门／来源复核／dry-run／apply／审计） |
| cmd/workpulse/main.go | 分发 case＋usage 串 |
| view-service/renderer-canary-sse.html | 9 处加性：stage order／两表文案／reason 表／stageFooterText／status 归一／待提交区移出列表／status allowlist／eventStatusLabel 🗄 |

实时 claim／send 热路径零改动；helper 不改；Hub 迁移外无 DDL；history 库不动。

## 二 测试与刀

- Go 格：internal/store/session_delivery_archive_test.go（G1～G6／G11／G12／G15 存储面）、internal/store/migration_ledger_test.go（新增两格：LegacyBackfillNoReplayPost0066 丢账补账不重放〔0082 digest 入账＋0066 表 rootpage 不变＋数据行零变化〕、LegacyPartial0082Refuses 五列缺一拒启动）、internal/m8/delivery_archive_test.go（G7／G8 Hub 面＋接线钉值）、cmd/workpulse/delivery_archive_cli_test.go（G1／G3／G9／G10／G13 CLI 面）。
- 浏览器格：view-service/renderer-delivery-archive-regression.js（G1 unknown 基线／G2 重连回放／G3 刷新稳定不重复／G4 无归档 untrack；M1 反向期望刀 drop-archived-stage）＋fixture；runner 已登记（SUITES＋MUTATE_DELIVERY_ARCHIVE）。
- 刀 K1～K8／K10／K11／K12（K9 按 PM05 裁甲不执行；K11／K12 为迁移器根因修复刀）：/tmp/c5-staging/c5-knives.py，逐把编译 0／业务红／原 SHA 还原／还原绿。

### 读数（attempt2，2026-11-20T06:20:52Z 启动；env -i 串行，原日志在 evidence/）

- C1 store 聚焦 TestDeliveryArchive count3：rc0，12 PASS（4 格×3）／0 FAIL（store-archive-count3.log）。
- C2 m8 聚焦 count3：rc0，9 PASS（3 格×3）／0 FAIL（m8-archive-count3.log）。
- C3 cmd 聚焦 TestDeliveryArchive count3：rc0，12 PASS（4 格×3）／0 FAIL（cmd-archive-count3.log）。
- C4 store 全包 count1（含迁移账本全族与新增两格）：rc0，ok 189.452s，0 FAIL（store-full-count1.log）。
- C5 focused race（store＋m8 归档相关格）：rc0，0 DATA RACE（focused-race.log）。
- C6 刀 K1～K8／K10／K11／K12 共 11 把：全部编译 0／业务红／原 SHA 还原／还原绿，0 异常（c5-knives-summary.json、knife-K*.log）。K9 按 PM05 裁甲不执行。
- C7 m8 全包 count1（Z-3）：rc0，ok 491.733s，整包全绿（0 FAIL／0 interrupted；非 verbose 落文件，m8-full-count1.log）。本切片 T-09 门为 count1；首轮即全绿，无白名单格触发。
- C8 浏览器全量 runner：round1 rc2，唯一红＝新套件 G2（夹具缺陷：archived-replay 首连发整环 seq1-4，重连 after=4 越过同 seq2 归档改写；真实 Hub from-seq 回放窗只含 seq>after，改写只作用于窗内事件。G3 整份回放绿证渲染器投影正确）。修夹具（首连只发 seq1 即断）后新套件单跑三遍绿＋M1 反向刀达标；round1 原日志归档 browser-round1-g2-fixture-bug/（其余套件全绿）。round2（修后全量、canonical env）：aggregate_rc=0，57 套全绿／0 FAIL（browser-full.log／browser.receipt，generated_at_utc=2026-11-20T07:20:00Z）；新套件 G1～G4 全绿。round2 为权威读数
- C9 run-build-tests：round1 rc1＝环境误选（系统 python3 缺 websockets/pexpect，helper 四件导入失败致发现拒；本切片未触 helper，非产品回归）。按 DEDUP／r62m 先例以 /opt/dingwei/sessionhelper-venv/bin 前置 PATH 重跑 round2：inventory97、双 profile 各 1299 例发现数达标，但各红 1 例既有抖格——claude profile test_admission_committed_before_deadline_wins（AdmissionDeadline 族，组长 2026-11-17T22:31:52Z 已转 helper 侧另查）、codex profile test_claude_stream_json_user_frame_boundary_counts_zero_one_two（组长 2026-11-18T09:17:14Z 已归 S-HELPER-FLAKE-2、基锚同红）。本切片 helper 零改动（git diff 5248e813 -- tools/sessionhelper 空），两格×20 对照（helper 字节与基线逐字同，两锚同码；机负载 loadavg≈6.4）：AdmissionDeadline 格 2/20 红（间歇）、guide_staging 边界格 20/20 红（wait_for 默认 2.0s 窗在负载下确定性超时；f7b32525 已在基线、残余窗未覆盖该处；DEDUP 同基线同 env 全门曾绿，证负载敏感）。三分表判：两锚都红⇒继承抖动，列红率；归 S-HELPER-FLAKE-2／AdmissionDeadline 族（组长已转 helper 侧），记名继承、不修、不抹原日志，r62 集成门统一核（helper-flake-compare.json／helper-flake-*-x20.log）
- C10 openspec strict：all 51 passed／0 failed；change c5-delivery-archive valid（openspec-strict-all-final.log／openspec-strict-change-final.log）。
- 补充：新浏览器套件单跑三遍 rc0（archive-suite-single-1/2/3.log）＋M1 drop-archived-stage 反向期望达标（archive-suite-mutate-M1.log）；迁移账本全族（10 格含新增两格）count3 rc0，30 PASS／0 FAIL（ledger-family-count3.log）。
- attempt1 失败原日志与定因见 evidence/attempt1-fixture-bugs/（NOTE.md）；渲染器一处注释复位（无行为变化）在 C8 之前落盘，C8 测改后件。

## 三 披露

- 🔴 迁移器根因修复（超原设计「迁移只 0082」文件清单，提请组长／复核注意）：首轮门 TestMigrationLedger_LegacyAckBackfillsWithoutReplay 红于「migrate 0082: duplicate column name: archived_at」。定因：runMigrations 中 0066 分支无条件重放＋清 legacy、0068／0069～0077 分支在 migrateOpenSpecConfirmation 仅补账（未执行）时也清 legacy；legacy 标志一旦误清，其后迁移绕过对象核验直接重放。0066 之后既有迁移皆幂等或名守卫，潜伏缺陷从未暴露；0082 是首个非幂等 ALTER 迁移，丢账旧库升级即拒启动（部署阻断级）。修法：migrateOpenSpecConfirmation 返回 applied，0068／0069～0077 仅真执行时清 legacy；0066 在 legacy 库上按稳定签名（spec_clarification_post 表 DDL 含 'supplement'，0061 旧形不含、0066 之后无迁移再触该表）核验补账，未含才重放。SA-13 反测（DuplicateColumnFails）与 R14 半迁移拒启动原样绿；新增两格＋K11／K12 钉住。此修复同时惠及后续 0078～0081（r63 N-6 等片）。
- 首轮门（attempt1）三处新测试夹具确定性缺陷，已修并归档原日志：① store legacy 行误插 ack_protocol=0／ack_generation=0 违反 0065 CHECK（历史行应三列 NULL，0065 注释明示）；② m8 G7 把 liveID 也建于 cutoff 之前致双归档（应建于 now）；③ cmd 边界行建于 fixture.cutoff 而有效 cutoff 是审计 ts（RFC3339 秒精度），边界行应恰等于审计 ts。另 CreateGroup 已含组长、夹具重复 JoinGroup 一处。断言本身未放宽。
- attempt2 浏览器新套件 G2 夹具缺陷（首连回放窗越过改写 seq）与 C9 环境误选（系统 python 缺 helper 依赖）均已定因修复／按先例重跑，原日志归档不抹；渲染器一处注释复位（dev56 注释归位，无行为变化）。
- map 256 截断时扣减为下界（PM02 组长接受）。
- 回退显示降级：旧 Hub 无扣减／改写⇒状态栏可能再现 unknown 显示（不重投／不通知／不崩），见回退手册（PM02 接受）。
- 源一复核依赖 app_config job 仍在：若该席后续又有新升级 job 覆盖，旧 job 不可复核⇒fail-closed 拒绝（本轮各席仅一次 .41 升级，不受影响；后续轮次须按新 job 重新取 cutoff）。
- 归档查询失败时投影保持 helper 自报现状（仅显示面，无授权语义）。
- 备份恢复会抹去归档标记与 dead 终态⇒恢复旧停滞态，属备份恢复语义（design §7）。
- 本片不动现网数据：归档执行须运维在实现冻结、部署后按席 cutoff 操作，不在本单执行。
- 🗄 图标在无 emoji 字体的 headless 截图可能呈方框，DOM 文本正确（沿用 📎 先例口径）。

## 四 回退手册

见 ROLLBACK.md（同目录）。

## 五 结论

门读数汇总（attempt2＋重跑，原日志均在 evidence/）：
- 聚焦 count3：store 12 PASS／m8 9 PASS／cmd 12 PASS，0 FAIL；迁移账本全族 count3 30 PASS／0 FAIL。
- store 全包 count1 rc0（含账本全族）；focused race rc0、0 DATA RACE；m8 全包 count1 首轮整包全绿（ok 491.733s，0 interrupted）。
- 刀 11 把（K1～K8／K10／K11／K12；K9 按 PM05 不执行）全 OK：编译 0／业务红／原 SHA 还原／还原绿。
- 浏览器全量 runner round2 aggregate_rc=0，57 套全绿（新套件 G1～G4＋M1 反向刀另验达标）；round1 唯一红 G2 为夹具缺陷，已修并归档。
- run-build-tests round2：inventory97、双 profile 发现数各 1299 达标；各红 1 例既有负载敏感抖格（AdmissionDeadline 2/20、guide_staging 边界 20/20，两锚同码、helper 零改动），归 S-HELPER-FLAKE-2／AdmissionDeadline 族，记名继承不修，r62 集成门统一核；round1 环境误选已按先例纠正并归档。
- openspec strict：all 51／0，change valid。
- 迁移器根因修复（超原清单三件）已先报组长（request_id 37e527e32a03），提请 coder56 重点复核。
交件锚：产品／测试提交 SHA 见 product-manifest.json；交件 tip 见交件信。分支 qwen38mvb4/c5-archive，基线 5248e813，设计冻结 0f7bea51。未推 main、未部署、未动现网数据；归档执行须运维在部署后按席 cutoff 操作。

## 🔴 C5-C1 阻断修订追记（2026-11-20T13:2xZ，组长 ee61e75b 令解冻返工）

触发：coder56 检查点 259907cb（review/coder56solzzc/c5-archive-review-20261120，入口 docs/reviews/c5-9816-review-20261120/CHECKPOINT-C1.md）判 C5-C1 阻断：共享谓词 created_at<? 按 TEXT 字典序比较，RFC3339Nano 省尾零⇒字典序≠时间序；真实 EnqueueSessionDelivery 入库探针三种时间关系候选/apply 各 count3 共 24 FAIL（C5_CUTOFF_LEXICAL）。迁移器指定判据另列通过、helper x20 对照不沿用作者归因——均照录，不在本次修订范围。

### 修法与为什么这样精确（要求 1＋组长 13:0xZ 补两点，dw-dlv_58b5046b）

- 根因：RFC3339Nano 省略小数尾零（整秒省整个小数部分），ASCII '.'(0x2E) 排在 'Z'(0x5A) 前，故「…00.5Z」字典序小于「…00Z」而时间上晚 500ms；任何直接 TEXT `<`/`<=` 比较都可能误归档晚行、漏归档早行。
- 组长补点 1 只读核（UTC/格式不变量）：写入路径代码核——session_delivery.created_at 全部三处写入（EnqueueSessionDelivery sqlite.go:2158、outbound_intent.go:136、failure_notice.go:121）均 `.UTC().Format(time.RFC3339Nano)`；全仓无 UPDATE 改写 created_at（grep 零命中）。但现网应用库（WP_DB_PATH 缺省 /data/workpulse.db）不在作者席可触达范围（本机 /data 无该库），存量行是否含 +hh:mm 偏移或它格式无法逐行实证⇒按组长备选取最保守者：**整表取候选**（SQL 只按 key_id/session_name/三态/archived_at IS NULL 取行，不做任何 TEXT 时间比较、不依赖任何文本格式不变量），精确判一律在 Go。
- 修法（产品 internal/store/session_delivery_archive.go＋cmd/workpulse/delivery_archive_cli.go 两件）：
  1. 候选与 apply 的 SQL 均只按席位范围取行（整表取候选）；先后由共享判定函数 sessionDeliveryArchiveCreatedBeforeCutoff 决定：time.Parse(RFC3339Nano) 后 `created.Before(cutoff)`——纳秒级、无舍入、严格早于（等于⇒false）。解析失败⇒一律不归档（fail-closed）。
  2. 候选清单与 apply 共用该函数；apply 在事务内 SELECT 范围行→同函数复判→按真实 (created_at,id) 时间序排序→取前 limit 个 id→UPDATE（WHERE 仍带 state 三态∧archived_at IS NULL 幂等守卫，SET 子句逐字不变）。dry-run 清单与 apply 从此同源同序，--expected-total 护栏建立在正确清单上。
  3. 组长补点 2：新增 CountSessionDeliveryArchiveUnparseable（该席三态∧未归档范围内 created_at 不可解析行数）；CLI dry-run 输出单列 `unparseable=N`，apply 审计 detail 增 unparseable 字段；不可解析行永不归档。
  4. 不改写任何历史 created_at；不用毫秒、julianday 浮点或任何舍入；不新增迁移、不动 0082。
- 代价披露：候选取数为按席范围内扫描（三态∧未归档行集），离线运维 CLI 可接受；实时 claim/send 热路径零改动。
- 排序语义变化披露：原 ORDER BY created_at,id 是 TEXT 序；现候选与分批均按真实时间序（同刻按 id 升序）。批次令牌哈希（CLI sha256(ids)）随之反映真实时间序——这是修复的一部分，dry-run 与 apply 一致。

### 永久格与必红刀（要求 2）

- TestDeliveryArchiveCutoffNanosecondPrecision：8 子格＝整秒 cutoff 对晚 500ms 小数行（不归档）／小数 cutoff 对早 500ms 整秒行（归档）／省尾零晚 1ns（不归档）／省尾零早 1ns（归档）／严格相等整秒（不归档）／严格相等小数（不归档）／早 1ns（归档）／晚 1ns（不归档，cutoff 尾零省略形）。每格候选与 apply 各测，不归档行与范围外守卫行整行（11 列）不变断言；断言签名 C5_CUTOFF_LEXICAL_CANDIDATE／C5_CUTOFF_LEXICAL_APPLY。
- TestDeliveryArchiveCutoffTimeOrderingAndBatchLimit：跨秒小数混合 6 行，断言真实时间序（含同刻 id 平局 a<b）＋limit=2 分批按时间序取首（4 批 2/2/1/0）＋晚行整行不变。
- TestDeliveryArchiveCutoffMalformedTimestampFailClosed：不可解析 created_at（定宽前缀合法、整体非法）候选与 apply 均排除、整行不变。
- TestDeliveryArchiveDryRunReportsUnparseable（CLI，组长补点 2）：真实夹具＋raw 插入不可解析行⇒dry-run 输出 total=3 且 unparseable=1；apply（expected-total=3）归档 3、审计 detail unparseable=1、不可解析行 GetSessionDeliveryArchive 返回 nil（未归档）。store 面 MalformedTimestampFailClosed 格同步断言计数（空席 0／插入后 1／加合法行仍 1）。
- K13 刀（终版重跑）：共享判定函数改回 TEXT 字符串比较⇒编译 0；store 边界格业务红（3 顶层 FAIL／6 处 C5_CUTOFF 断言命中）＋CLI unparseable 格红（不可解析行被误归档，1 顶层／1 断言）；原 SHA 精确还原（store c3d13940b95287c1290dd36c94ad1c703e52c0663ed680b005f2b1c0d1691742／CLI 5419ad3fb5223bbc9a7daad1c8309d909a560ba8fd6dca45a2b5f9572f2adfc4）、还原双面绿。日志 c5c1-knife-K13-v2-*.log；v1 秒前缀方案时的旧刀日志 c5c1-knife-K13-*.log 保留为历史。
- 修前红因果对照：还原冻结源 9816df8e4 产品件⇒新格红（含 malformed 格——旧码对非法文本忽略解析错误仍归档）；还原修后件 SHA 逐字同⇒绿（终版重跑另档）。

### 本片其余时间比较自查与全仓候选（要求 3）

逐处结论见 evidence/c5c1-selfcheck-timing-comparisons.txt：本片唯一 SQL TEXT 时间比较＝原 :18 谓词（已修）；ListAuditByActorAction 的 ORDER BY ts 为 RFC3339 秒级定宽（WriteAudit sqlite.go:3669），字典序＝时间序、仅排序无范围谓词，CLI 来源复核用解析后 Go time；m8 四件与 CLI 无 SQL 时间比较；sqlite.go C5 增量无新增比较；迁移器件无时间比较。全仓同类候选（不在本片修，登记候组长另派）：sqlite.go:2229/2289/2326（created_at<=）、2366/2367（next_attempt_at<=/>）、failure_notice.go:210/220（updated_at 窗）、outbound_intent.go:110/113（created_at>= 配额窗）、console_auth.go:59/82/129（expires_at）、console_spec_presplit.go:120、spec_clarification_login.go:24/49（expires_at<=）。PG 侧（extseat/hosted）timestamptz/now() 类型化比较非同类（g4_backup.created_at timestamptz，hosted/schema.go:159）。

### 门读数（要求 4；聚焦门，最终长门留复核方新锚一次跑）

- 聚焦 count3（终版）：store -run TestDeliveryArchive rc0；cmd/workpulse -run DeliveryArchive rc0；m8 -run Archive rc0（evidence/c5c1-final-*-focus-count3.log；v1 轮 c5c1-*-focus-count3.log 保留历史）。
- store 整包 -count=1（终版）：rc0（213.9s，c5c1-final-store-full.log）。
- cmd/workpulse 整包首轮：rc1＝包级 10 分钟默认超时 panic（running tests: TestHostedLifecycleNodeDown (1s)，该格自带 2s 死线、非归档路径；无业务断言 FAIL；当时机器并行负载 loadavg≈7），原日志保留 c5c1-workpulse-full-timeout.log。
- cmd/workpulse 整包复跑（-timeout 25m，v1 件）：rc1（672s，非超时），唯一 FAIL＝TestEmptyDBHubEntryMigratesAndCreatesNoAccount（migrate_refuse_test.go:76「账上 18 条，要 16 条」）——🔴 既有钉值失配，非 C5-C1 引入：该格钉 newplat PG 账本 16 条，基线 5248e813 已含 18 条迁移（0112_np_agent_display_name／0113_extseat_groups 为它片并入）；C5 片与 C5-C1 均不动 newplat 迁移。因果对照：冻结源 9816df8e4 临时树单跑同格同签名红（c5c1-frozen-emptydb-red.log），当前树单跑同红（c5c1-current-emptydb-red.log）。按「不修无关格」纪律不在本片改钉值，登记报组长裁定（归集成片或另派钉值修订）；复核方最终长门会遇同红，先此披露。排除该格的整包对照：v1 件 -skip 轮 rc0（768.6s，c5c1-workpulse-full-skip-v1-intermediate.log）；终版件 -skip 轮 rc0（518.5s，c5c1-final-workpulse-full-skip.log）。
- go build ./...（终版）：rc0（c5c1-final-build-all.log）。
- focused race（终版，store -run TestDeliveryArchive -race）：rc0（75.4s），0 DATA RACE（c5c1-final-focused-race.log）。
- openspec 1.16.0（终版）：change c5-delivery-archive strict rc0 valid；--all strict 51 通过 0 失败（c5c1-final-openspec-change.log／-all.log）。
- 全新克隆 VERIFY rc0：推送后从 origin 全新克隆（--single-branch qwen38mvb4/c5-archive，克隆目录 /tmp/verify-c5-c1-clone-20261120T135858Z），HEAD=68dcac098ab2f6bd6dda5ed8f2f418bae081d11d，VERIFY_OK products=11 tests=7 raw_files=115 mutations=11 scope_changed=135。本行读数由紧随的 docs 追加提交补记（仅改本行与 SHA256SUMS 内 REPORT 摘要）。
- canonical run-build-tests／m8 整包／浏览器全量等长门：不在本次聚焦门内冒称已跑，留复核方在新锚一次跑（组长令）。

### 提交与边界

只追加提交链：v1（秒前缀超集方案，组长补点前）产品 0ba8258d2e4a83687d63d2cbdc4eec8893939455→测试 015cf159cb33445518b4950bd1714e22a64c05ba→openspec 2028e48ad8f30e6b1c3ea241e3b57319d4f98b97，保留为中间历史；终版（组长 13:0xZ 补两点后）产品 72a9cd3f059ed4de1d5d65bfcd2ed9a7e0344ccf（session_delivery_archive.go＋delivery_archive_cli.go）→测试 4e55bc672c804d8109f99077a3a93e0e445972d6（store＋CLI 两测试件）→openspec a6de8e8e4b89996039f1b28e076eb0d8ad7729f2（design 终版机制＋tasks T-11）→本 docs 提交（REPORT 追记＋证据＋manifest＋SHA256SUMS）。manifest 产品/测试 SHA 按终版 Git 对象更新；旧冻结锚 91e0eb649/9816df8e4 与旧证据保留历史不抹除。修前红因果对照（c5c1-prefix-red.log）系 v1 测试面对冻结产品件所跑（边界语义与终版相同；终版新增计数 API 为新增面，冻结源无此 API、不可编译对照，如实披露）。未推 main、未部署、未执行任何现网归档；期限 2026-11-23T06:00Z。

## C5-C2 追记（2026-11-20T14:2xZ，仅测试；组长令 dw-dlv_48931f9b，期限 2026-11-22T06:00Z）

### 缺陷与修法

复核方在 7ceae36c7 上跑 canonical rc1，红在首个 repo-boundary-gate：cmd/workpulse/delivery_archive_cli_test.go 的 TestDeliveryArchiveDryRunReportsUnparseable 用 sql.Open("sqlite", …) 直连库文件注入畸形 created_at 行，令「仓储包外建库」计数 5→6，该文件无例外。修法照仓内既有探针做法（migrate_refuse_test.go ledgerProbeExec 模式）：改走 internal/repo 受控 Pool——repo.OpenSQLite(f.ctx, f.dbPath)＋repo.NewAccessCtx("test", "delivery-archive")＋pool.Exec 执行同一条 INSERT，用后 Close；删除 database/sql 导入。不放宽闸、不加例外清单、不动基线；畸形行注入语义与全部 unparseable/C5_CUTOFF 断言逐字保留（仅建库路径与 Exec 调用形变化，7 加 3 删）。

### 门读数（组长要求 3）

- scripts/repo-boundary-gate.sh：rc0，建库 5（回基线）·逃逸 1（既有 board.go:84，持平未回升）；债/SystemCtx 各键持平（evidence/c5c2-repo-boundary-gate.log）。
- cmd/workpulse -run DeliveryArchive -count=3：rc0，5 顶层×3＝15 PASS／0 FAIL（含 TestDeliveryArchiveDryRunReportsUnparseable 3/3；evidence/c5c2-cli-focus-count3.log）。
- internal/store -run TestDeliveryArchive -count=3：rc0，21 顶层＋24 子格＝45 PASS／0 FAIL（evidence/c5c2-store-focus-count3.log）。
- 产品文件 SHA 不变：session_delivery_archive.go c3d13940b95287c1290dd36c94ad1c703e52c0663ed680b005f2b1c0d1691742／delivery_archive_cli.go 5419ad3fb5223bbc9a7daad1c8309d909a560ba8fd6dca45a2b5f9572f2adfc4（与 C5-C1 终版逐字同）；store 测试件亦未动。复核方已跑的产品长门读数按组长令保留；canonical 由复核方在新锚完整重跑，本席不冒称。
- 全新克隆 VERIFY rc0：推送后从 origin 全新克隆（--single-branch，克隆目录 /tmp/verify-c5-c2-20261120T141526Z），HEAD=d76c33c7cc26e90a21d7befab017f412d54db5e4，VERIFY_OK products=11 tests=7 raw_files=118 mutations=11 scope_changed=138。本行读数由紧随的 docs 追加提交补记（仅改本行与 SHA256SUMS 内 REPORT 摘要）。

### 提交与边界

只追加：测试 58db3c672f71b453858d13c9c44ebaa717d5351c（仅 delivery_archive_cli_test.go 一件）→本 docs 提交（追记＋3 件证据＋manifest 测试 SHA/test_commit 更新＋SHA256SUMS）。C5 分支按组长令为此解冻一次，交件后再冻结候复核。未动产品/闸/例外清单/基线，未推 main、未部署。
