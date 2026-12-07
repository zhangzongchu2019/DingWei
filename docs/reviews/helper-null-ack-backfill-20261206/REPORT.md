# S-HELPER-NULL-ACK-BACKFILL 交件报告

- 席：qwen38mvb4.zzc；分支 `qwen38mvb4/helper-null-ack-backfill-20261206`；基 main `84e9181168d7db92a21eca2fdf4b994210ba312d`（r72 结项）。
- 授权：组长批甲（限定）裁定（S-NOTICE-TOAST 项5 定因信 2026-12-06T06:2xZ；登记见 docs/design/notice-toast-20261206/LOCALIZATION-AND-PLAN.md §12.14，分支 qwen38mvb4/notice-toast-20261206）。期限 2026-12-10T18:00Z。
- 产品 SOURCE：见交件信（实现检查点 ef82cf5469add6bc267dc52a189f37cad9a40a00，其后仅证据追加）。

## 1 缺陷与根因（main 上逐行复核）

迁移遗留行 ack_protocol 为 NULL 的三个产生路径：`migrate_lifecycle`（inbox_lifecycle.py 旧表复制不带 ack 列）、`_migrate_state_check`、`_import_legacy_shared_inbox`（inbox.py）。两处机制使其永不 ACK：

1. `inbox_ack.py enqueue_lifecycle_ack` 首行守卫 `row['ack_protocol'] is None ⇒ return`（历史未知来源不获 v2 证据——该守卫本身正确，保留不改）。
2. `inbox.py _initialize` 启动恢复只选 `WHERE ack_protocol IS NOT NULL` 补 queued/injected/processed ⇒ NULL 行重启也不补。

后果：NULL 行经正常 driver lifecycle 到达 processed/completed 却永不回 ACK，Hub session_delivery 停在未收尾、View 等待条永卡。本席收件库实证 2/514 行（dw-dlv_8627e0d1…、dw-dlv_70bf2ba4…），两行 envelope meta 三字段齐全而行内 NULL。

## 2 实现（批甲限定，最小加性）

产品改动仅两文件（inbox_ack.py 在允许清单内但无需改动，NULL 守卫原样保留）：

- `inbox_lifecycle.py`：新增 `backfill_ack_provenance(db, session_name, delivery_id=None)`。回填条件（全部满足才回填）：
  1. 行内 `ack_protocol IS NULL` 且 `state<>'cancelled'`；
  2. 行自身持久 envelope 可解析，meta **同时含** delivery_ack_protocol、processing_mode、ack_generation 三字段（不走 delivery_protocol 的缺省值）；
  3. `meta.delivery_id` 与行键 delivery_id 逐字一致；
  4. 三值经既有 `delivery_protocol` 校验合法（协议∈{1,2}、v2 必 driver、代次≥1、mode∈{driver,desktop,legacy}）。
  另有形状守卫：envelope 不可解析、envelope 非对象、meta 非对象一律跳过——任何历史行形状不得使启动失败。任一不满足 ⇒ 跳过，维持 NULL 原口径。UPDATE 带 `ack_protocol IS NULL` 守卫，非 NULL 来源永不覆盖；不改 state/时间戳/updated_at；无 schema、无迁移。
- 挂点三处（均在既有事务内）：
  1. `inbox.py _initialize`：先于状态恢复 UPDATE 与补 ACK 循环 ⇒ 已 processed 的 NULL 行回填后经**既有幂等 outbox**补发 queued/injected/processed（原始时间戳）；
  2. `inbox.py claim_next`：FIFO 认领事务内、转 processing 之前（覆盖启动后经 legacy 导入新产生的 NULL 行）；
  3. `inbox_lifecycle.py claim_recovered`：重启恢复认领事务内、SELECT 之前。
- 不改 accept 的「首存来源拥有重复件」口径：回填只信行自身持久 envelope，不从新到线路 meta 重标。
- meta 不全行的 dispatch 行为不变（照常认领/处理，只是不获 ACK）。

## 3 OpenSpec（Requirement 先行）

`openspec/changes/helper-null-ack-backfill/`：HNB-001（ADDED，helper-delivery-evidence）＋场景 S001～S005；proposal/tasks 同目录。实现前先行提交。

## 4 测试

### 4.1 契约测试（tests/test_null_ack_backfill.py，13 格）

S001 完整 meta NULL processed 行启动修复＋全链补 ACK（原始时刻逐字）；S002 缺任一字段/缺 delivery_id/不一致/空 meta 六变体保持 NULL 零 ACK；非法值五变体（99/bool/v2+desktop/代次0/字符串代次）保持 NULL；不可解析 envelope 保持 NULL；非对象 envelope/meta 四形状（null/字符串/数组/meta 为数组）保持 NULL 且启动不崩；S003 claim_next 认领事务内先回填再 processing、其后 injected/processed 正常；meta 不全照常认领零 ACK；claim_recovered busy 行回填；S005 确认后二次重启零重复入队；非 NULL 来源不被覆盖；cancelled 不参与；legacy 迁移同启动修复（完整 meta 修复＋无 meta 行保持 NULL）；席位隔离。

### 4.2 真实 Hub 回环一格（internal/m8/delivery_ack_null_backfill_loopback_test.go）

- 生产面：真实 Hub（生产 handler＋SQLite store）经真实 loopback WebSocket；真实 Python helper 子进程跑真实 `DeliveryInbox` 启动恢复/回填、生产 `SessionHelper.delivery_ack_outbox_loop`、生产 `confirm_delivery_ack`。仅 app 壳（driver 启动与无关循环）为夹具 glue；不涉原生 CLI/模型，不连部署 Hub。夹具种子＝迁移遗留形状：NULL 三字段＋完整 driver 生命周期证据＋自身完整 meta。
- 断言：行回填 (2,driver,1)；Hub 到达 processed/completed 且 ProcessedAt/InjectedAt 与 helper 原始时刻逐字相等；恰好一条 primary turn_processed 投影；helper cursor confirmed_sequence=3 三相全确认。
- **重复 ACK 无副作用实证（S004）**：全链确认后子进程在**同一真实连接**上逐字节重放同一 processed ACK 帧 ⇒ Hub 持久状态（state/processed_at/turn_id/turn_outcome/injected_at）零变化、仍回 confirm（processed confirm 计数 2）、helper cursor 零变化。事件按既有设计重发当前最大阶段（delivery_ack_v2.go 注释明示 replay 语义），不构成状态副作用。
- 运行环境：DW_DESKTOP_INTEGRATION_PYTHON=隔离 venv（Python 3.12.3＋websockets 15.0.1），env -i、隔离 HOME、短 TMPDIR、GOMAXPROCS=2。

## 5 撤修刀（原样读数见 evidence/）

- 刀①（撤回填）：删 `_initialize` 的 backfill 调用 ⇒ 回环格红在业务断言 `NULL provenance row was not backfilled from its own complete meta`（knife1-red.log，rc1）；恢复即绿（knife1-restored-green.log，rc0）。
- 刀②（放宽完整性）：删 meta 三字段完整性守卫 ⇒ `test_incomplete_or_mismatched_meta_never_backfilled` 红在具名断言 `AssertionError: Tuples differ: (1, 'driver', 1) != (None, None, None)`（variant 0/2；knife2-red.log，rc1）；恢复即绿（knife2-restored-green.log，12/12 OK）。

## 6 门（读数见 evidence/chain.meta 与各 log）

首轮门两处同步红（均非产品缺陷，产品代码未变）：① deploy/test_build_entrypoints.py 库存钉值 118 未随新增测试文件更新 ⇒ 按「取并集、按最终号更新、不删断言」口径更新为 119 并保留断言；② HNB-001 需求文本超 strict 长度限 ⇒ 精简正文、边缘情形移入场景。修复提交 2956289db（仅 deploy 测试钉值＋openspec 文本），随后在最终 tip 重跑整链，读数如下。

第二轮 canonical 一处环境红（非业务、非本改触及）：TestDeviceClaimAcrossActualClientAndPostgres 内嵌 PG 试图连 repo1.maven.org 下载（env -i 隔离 HOME 无缓存软链、未设 PGTEST_BIN）⇒「cannot identify isolated PostgreSQL version」，与 r72 集成登记的环境类同形。首红原文保留 canonical-env-red.log／chain-env-red.meta。修正＝按既有口径补 PGTEST_BIN 缓存 wrapper＋HUB_TEST_PG_STRICT=1／HUB_TEST_PG_SKIP_OK=0＋隔离 HOME 内 .embedded-postgres-go 缓存软链，随后重跑整链。

- go build ./...：rc0（chain.meta，SOURCE 2956289dbdc0a8598dcc1892cbe6066e58f9f7be）。
- m8 相关格（新回环格＋TestDeliveryACKV2*＋TestHostedBodySend*）：13／13 PASS、零 SKIP（m8-ack-grid.log，ok 10.797s）。
- 相关 helper 整包（test_null_ack_backfill／test_inbox_lifecycle／test_ack_outbox／test_inbox_lookup_miss／test_inbox_progress）：Ran 56 tests，OK（helper-related-packages.log）。
- run-build-tests 双 profile（隔离 venv、env -i、短 TMPDIR；含 repo-boundary／dependency-ratchet／tenant-isolation 三质量闸）：rc0，BUILD_TESTS_OK helper_profiles=2 python=27 shell=2；claude／codex 两 profile 各 Ran 1619 tests 全绿（842.790s／845.248s）；inventory 119；shell 回环 m8 ok 113.457s（含 TestDeviceClaimAcrossActualClientAndPostgres 修正环境后全绿）。见 canonical.log。
- openspec validate --all --strict：104 passed／0 failed（openspec.log）。
- 清单同步：scripts/helper-test-files.txt 增 test_null_ack_backfill.py（deploy/test_build_entrypoints.py 集合一致性断言覆盖）。
- 负载：起跑 loadavg 11.74、结束 13.98（均低于 16）；跑前 df 614G 可用（高于 100GB 下限）。

## 7 边界与观察

- 未动 inbox_ack.py 守卫、未动 accept 重复件口径、未动 Hub/View/协议、无迁移、无版本位、不部署、不并 main。
- 启动回填使「完整 meta 的 NULL processing 行（无 dispatch intent）」按既有 v2 规则映射回 received（与已知来源行同一安全条件：无 intent/无 submission/无 admission）；meta 不全行仍映射 admission_unknown，原口径不变。
- 无新观察项。已知负载敏感观察（O-ADMISSION-WINDOW 等）如在本门出现，按纪律具名＋main 对照，不冒充新红。

## 8 R2 返工（复核第①项：delivery_id 严格字符串匹配；2026-12-07）

- 复核：togpt60 `review/togpt60lunazzc/helper-null-ack-backfill-review-20261207` tip `8df860bb`，总判 FAIL 仅第①项（②～⑤ PASS）。缺口：`inbox_lifecycle.py:101` 用 `str(meta.get('delivery_id') or '')` 比较，JSON 数字 123 被强转成 "123" 与 TEXT 行键匹配并获回填（复核探针 `repaired=['123'] provenance=(2,'driver',1)`）。
- 组长返工令：delivery_id 必须是 str 类型并与行键逐字相等；数字／布尔／null／对象／数组一律跳过；补类型不同负例＋一把撤修刀（恢复 str() 强转必须红）；只改这一处，原分支追加。期限 2026-12-08T06:00Z。
- **R2 产品 SOURCE：`cd3e90f4d955cf91677c2a8680c2391fc7d575cf`**（父 `be757eb13`，只追加、未改写）。产品差量恰一处：原比较行改为 `meta_delivery_id = meta.get('delivery_id')` ＋ `if not isinstance(meta_delivery_id, str) or meta_delivery_id != row['delivery_id']: continue`。bool 是 int 子类非 str ⇒ 跳过；None／数字／dict／list ⇒ 跳过；str 逐字相等 ⇒ 回填。其余产品代码零改动（`git diff be757eb13..cd3e90f4d -- tools/sessionhelper/sessionhelper/` 仅 inbox_lifecycle.py 该 3 行）。

### 8.1 新增测试（test_null_ack_backfill.py，13→15 格）

- `test_non_string_delivery_id_never_backfilled`：8 个**强转碰撞**变体（旧 str() 口径下都会误匹配行键，故刀刀见红）：('123',123)（复核原探针）、('123.0',123.0)、('True',True)、('',False)、('',0)、('',None)、("{'v':123}",{'v':123})、('[123]',[123])。每格先断言 `str(bad_id or '')==key`（碰撞前提），再断言 provenance=(None,None,None)、outbox 零新增、state 仍 processed。
- `test_string_delivery_id_verbatim_match_backfilled`（正对照）：meta.delivery_id='123'（str）与行键 '123' 逐字相等 ⇒ (2,driver,1)＋queued/injected/processed 全链。证明修法是**类型严格**而非拒绝非 dw-dlv_ 形状的值。
- 夹具配套：seed_null_row／row／outbox 三处 `did or self.did` 改为 `self.did if did is None else did`，仅为支持空串行键（''）；对既有全部调用（did=None 或非空串）语义逐字不变。
- OpenSpec 同步（语义对齐裁定，非新需求）：HNB-001 正文「meta.delivery_id 与行键一致」→「为字符串并与行键逐字一致」；HNB-S002 WHEN 增「delivery_id 非字符串（数字／布尔／null／对象／数组）」。`validate --all --strict` 104 passed／0 failed（openspec-r2.log）。

### 8.2 探针与撤修刀（knives-r2.meta，SOURCE cd3e90f4d）

- 类型探针（delivery-id-type-probe-r2.log）：直接对 `backfill_ack_provenance` 复现复核反例——数字 123 ⇒ `repaired=[] provenance=(None,None,None)`；改 str '123' ⇒ `repaired=['123'] (2,'driver',1)`。PROBE_OK rc0。
- **刀③（恢复 str() 强转）**：knife3-red.log rc1，`test_non_string_delivery_id_never_backfilled` 8 变体全红在具名业务断言 `AssertionError: Tuples differ: (2, 'driver', 1) != (None, None, None)`；恢复即绿 knife3-restored-green.log rc0（15/15 OK）。
- 刀①②在 R2 SOURCE 复跑不回退：刀①（撤启动回填）回环红在 `NULL provenance row was not backfilled from its own complete meta`（knife1-red-r2.log rc1）恢复绿 rc0；刀②（撤完整性守卫）红在 `(1,'driver',1)!=(None,None,None)`（knife2-red-r2.log rc1）恢复绿 rc0（15/15）。

### 8.3 门（chain-r2.meta／chain-r2-attempt2.meta；官方 Go 1.22.2，sha 0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4）

- go build ./... rc0（build-r2.log）；m8 ACK 回环格＋DeliveryACKV2＋HostedBodySend 13/13 PASS 零 SKIP（m8-ack-grid-r2.log，ok 11.448s）；helper 相关整包 58 tests OK（56＋2 新格，helper-related-packages-r2.log）；库存 HELPER_INVENTORY_OK files=119（新增为既有文件内方法，不增文件数）。
- canonical attempt1（canonical-r2.log）**rc1**：codex profile rc0（1633=1621＋12）；claude profile 2 红＝`test_dispatch_lifecycle.AdmissionDeadlineRaceTest.test_admission_committed_before_deadline_wins`（['queued','admission_unknown']≠['queued','injected','processed']）＋`AdmissionDeadlineTest.test_blocked_deliver_is_aborted_before_next_dispatch`（'admission_unknown'≠'processed'，test_dispatch_lifecycle.py:555）。两红均 **O-ADMISSION-WINDOW 同形**（既有具名观察，r71 REPORT 第 61 行登记；第二格即 r72 集成 REPORT 第 194 行具名原红）。首红原文保留。
- 定性证据（admission-diag-r2.meta＋10 份日志）：① dispatch 路径文件 inbox.py／test_dispatch_lifecycle.py／driver_adapter.py 在 be757eb13..cd3e90f4d **逐字节相同**（本改仅回填比较行，且这些夹具行走非 NULL 来源、回填查询不选中）；② 安静隔离（loadavg 11.90～14.30，均<16）候选 5/5 rc0＋基线 be757eb13 同环境 5/5 rc0，两格均实跑非跳过 ⇒ 双 profile 并行自负载时序瞬态，非新红、非本改引入。基线侧首轮因临时工作树检出中断未跑成，reset --hard 修复后重跑（meta 内注明）。
- canonical attempt2（安静复跑，canonical-r2-attempt2.log）**rc0**：claude／codex 双 profile 各 Ran 1621 tests（894.109s／893.237s）＋shell 回环 12 全绿（各 1633=1621＋12，rc0）；python27 shell 12 OK；Go canonical 段 internal/m8 ok 119.299s；repo-boundary／dependency-ratchet／tenant-isolation 三质量闸过；BUILD_TESTS_OK helper_profiles=2 python=27 shell=2；零 FAIL。两先前红格安静完整门不复现 ⇒ 瞬态定性成立，最终 canonical 以 rc0 为准。
- openspec validate --all --strict：104 passed／0 failed rc0（openspec-r2.log）。
- 负载与盘：attempt1 起 loadavg 13.72／df 579G；attempt2 起 loadavg 12.77／df 576G、收 loadavg 13.61／df 577G（均<16、高于 100GB 下限）；全程串行单 PG 链。

### 8.4 边界

- 只改第①项这一处比较逻辑；未动 inbox_ack.py 守卫、accept 口径、Hub/View/协议、迁移、版本位；不部署、不并 main。②～⑤ 已 PASS 项零回退（刀①②复跑＋m8 回环 13/13＋相关整包 58 OK 为证）。
