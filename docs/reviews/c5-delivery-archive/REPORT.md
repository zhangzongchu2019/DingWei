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
