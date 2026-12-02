# S-KB-K1-REVIEW-20261126 复核报告（知识库 PoC K1 沙箱实现）

- 复核席：qwen38mvb4.zzc（独立复核，只读、不部署、不改产品、不推 main）
- 日期：2026-11-26（UTC）
- 派单：组长 opus50tc2k.zzc，期限 2026-11-27T12:00:00Z
- 结论：**PASS，无阻断项**。观察项见 §7（helper 门负载时序 flake 属已登记 r64b 家族，门输入与基线字节零差；其余为披露性边界确认）。

## 0. 坐标与范围

- 被审：`coder56solzzc/kb-poc-k1-20261126` 交件 tip `cae96d989dd2318f12b91c45221de55d9c16247b`；门源 `e05deaae6279983864fb644591d354652b1291c2`；基线 `bce1e1ee2eba1dfd9a003d5886ebab37a78f1956`（r66 结项，VERSION 0.2.3.48）。
- 本席实核（evidence/scope-check.txt）：bce1e1ee 与 e05deaae 均为交件 tip 祖先；门源→tip 非 docs／openspec 差异＝0；基线→门源 **67 件全为新增（A），5959 行插入、0 删除**；go.mod／go.sum／VERSION／scripts／internal/datad／internal/m8／internal/store／tools/sessionhelper／deploy／view-service **零触碰**。续做提交（fc567f50..e05deaae）只新增/修改本分支此前新增的包内文件，未动任何既有文件。
- 依据：业主 ㊿-补147 A2（rulings 785b38ba 原文本席 cat-file 实读）；冻结设计 `2e8f6561:openspec/changes/kb-phase1/design.md` §4 范围表；组长裁 D-K1-01（main/preprod 纳入 docs/runbooks，tasks 仅根 runbooks，proposal.md 明写 rulings 不扩）。
- 范围：派单五项（只新增、范围常量与路径门自写刀、原子代际与 fail-closed、规范环境四门＋22 刀、隔离）。K2～K4、生产接入、真实授权映射不在本单。

## 1. 范围常量对照 A2 与路径门（自写刀）

**常量对照**（internal/kbpoc/policy.go，PolicyVersion=kb-poc-path-v2）：
- 四 ref 闭集：main、preprod、review/opus50tc2k/rulings、tasks/v0.1-B —— 与 A2 D-07 逐字同；其余 ref（含其它 review 分支）approvedRef 拒绝。
- 证据件：docs/reviews/** 仅 basename REPORT.md／README.md／MANIFEST.json（approvedEvidenceName 精确匹配），与 D-11 同；MANIFEST 仅 title/summary/status/commit 投影（metadata.go document()），不展开 raw 引用。
- raw 全排除：任意深度、任意段、大小写不敏感（EqualFold）；先于证据准入与 tasks 范围判定。
- D-K1-01：docs/runbooks 仅 main/preprod 放行；tasks 仅根 runbooks/**.md；rulings 不扩（保守，proposal.md 明写）。
- 其余范围与冻结设计 §4 表一致：openspec/**.md、docs/*.md、docs/design*/**、runbooks/**.md、rulings ref 加 docs/rulings/**.md；非 Markdown 仅 MANIFEST.json 例外（保守初值，开工件已披露）。
- 拒收仅 rule_id/category/policy_version 三闭集字段（Rejection 结构），不回显路径/正文/hash/偏移。

**自写刀**（evidence/zz_qwen_review_knives_test.go，刀树 /tmp/wt-kbk1-knives 未跟踪件，不进产品提交；读数 evidence/qwen-knives.log）：
- TestQwenPathBypassKnives：62 格表驱动——../ 穿越（docs/../、runbooks/../../、..、reviews/../../）、重复斜杠、绝对路径、反斜杠、首尾空白、NUL 控制符、超长（>4096）、非 UTF-8；符号链接 mode 120000／gitlink 160000／目录 040000；隐藏目录（.git/.hidden/.env/.ssh/.GIT/.raw，大小写）；raw 大小写（RAW/Raw/rAw，任意深度，含文件名义 raw）；敏感名大小写（SECRETS/Secret.MD）；禁读件大小写（SESSION_RECOVERY_CURRENT.md/session_recovery_current.md）；证据名大小写与旁名（report.md/REPORT.MD/DESIGN.md）；范围前缀大小写 fail-closed（Runbooks/DOCS/REVIEWS/OPENSPEC）；ref 大小写与尾空格、近似 ref；tasks 越界（docs/runbooks、docs/reviews、docs/README、.txt）；D-K1-01 边界（rulings 拒 docs/runbooks）。**全部按预期拒/放，无绕过**。
- TestQwenRealSymlinkEntryRejected：真实 git 仓含符号链接 runbooks/link.md→../secret.md，ListTree 得 mode 120000，CheckPath 拒、ReadBlob 拒、BlobReads=0。
- TestQwenSymlinkedBareRejected：bare 克隆目录被换成符号链接后 NewGitReader 拒（privateWithin EvalSymlinks）。
- TestQwenMetaMissingOwnerFailClosed（4 子格）：缺 trusted doc／空 owner／未注册 owner／public 无 owner —— RebuildLocal 均拒，CURRENT.json 不产生、LoadCurrent 无代。**不伪造 owner/public**。
- TestQwenAnchorForgedBlobRejected：锚 BlobID 换成同 tree 另一真实 blob → 拒。
- 刀敏感性自证（evidence/qwen-knife-sensitivity.log）：撤 canonicalGitPath 门（overlay）后自写刀 rc1 红在 NUL 控制符格，证明刀对门弱化敏感。

## 2. 原子代际与 fail-closed（代码审＋真实 SIGKILL）

- 代际流程（generation.go RebuildLocal）：writer flock → 旧代先标 suspect 并 publishState → 有界 stage（逐文档限额、Meta 先于正文、内容门、锚 ObservedAt≤IndexedAt）→ 整代有界 JSON（marshalGeneration 逐文档写入 cappedBuffer，不先分配全量转义串）→ 内容摘要命名代文件（复用须字节全同）→ 文件 fsync → rename 入 generations → syncDir → 指针 temp+fsync+rename+syncDir。失败/超限不空覆盖（len(documents)==0 即 ErrAdmission）；未发布 defer 清理只删未被 CURRENT 引用的代文件；指针 rename 后 fsync 失败时重读指针对账、不删被引用文件（与 REPORT 边界句一致）。
- LoadCurrent 核 sha256(raw)==CURRENT.ID、企业/仓/ref 绑定、策略版本不符标 suspect；仅本机受信检查 API（doc.go/注释明写非用户授权面）。
- **真实 SIGKILL 两窗口**（crash_test.go TestActualKillLeavesNoPartialPublication，本席 race 跑内实跑）：子进程在 before_generation_rename／before_pointer_rename 挂起，父 Process.Kill/Wait 后旧完整代 suspect、CURRENT 可读、恢复重建绿、stages 清零。本席读数（evidence/k1-race.json.gz）：`SIGKILL window verified before_generation_rename pid 1226974`、`before_pointer_rename pid 1227059`。
- 正式负测覆盖：TestStatePointerNeverExposesTruncation（指针截断不可见）、TestAtomicGenerationAndFailure（故障注入）、TestMissingGateAndBudgetsKeepOld（nil gate/超限保旧）、TestRebuildSameGenerationIsIdempotent、TestNewTipRebuildAndPolicyInvalidation（新 tip 完整重建、旧策略代 suspect）、TestFourRefsAndCommitIsolation（四 ref 独立代不混 commit）。

## 3. 规范环境门（本席自跑）

环境（evidence/kbk1-gates.sh）：隔离 HOME=/tmp/kbk1-home（预置 pgtest 缓存＋.embedded-postgres-go PG 发行包缓存）、官方 go1.22.2（/tmp/r65-official-toolchain，GOROOT 同）、venv py3.12.3、GOMAXPROCS=2、TMPDIR=/tmp、TZ=UTC、HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0、剥继承 env；门树 /home/is3/dw-review-kbk1 detached 交件 tip、dirty=0。

| 门 | 本席读数 | 作者读数 | 判 |
|---|---|---|---|
| K1 Go＋race（./internal/kbpoc） | rc0，**44 pass／0 fail／0 skip**（含子用例） | 44/0/0 | 同 |
| datad 整包专用临时 PG | rc0，**63 pass／0 fail／0 skip**；setup 1 pass；PG 18.3 随机 loopback 端口 dingwei_test_kb_k1；STOPPED=1、pgtool rc0、private_root_removed=true、remaining_owned_postgres_pids=[] | 63/0/0 | **用例名集合与作者逐名同（对称差空，evidence/datad-name-diff.txt）** |
| OpenSpec 1.16.0 strict | rc0，**71 passed／0 failed** | 71/0 | 同 |
| check_coords | rc0，377 checked／0 missing | 377/0 | 同 |
| 合成全链路 run-sandbox | rc0，四 ref published 23/23/22/1 文档、20 题候选锚复算、pack 链接数全 1、no_alternates、sandbox_removed | 同形态 | 同 |
| 完整 run-build-tests | 见 §3.1 | rc0，590.676s，双 profile 1368/1368，inventory=100 | 见 §3.1 |

- pgtool 来源：本席以官方 go1.22.2 -trimpath 从门源 tools/pgtest 自建（sha 4e6c0bc4…，evidence/pgtool-sha.txt）；tools/pgtest 源对基线零差。作者用其宿主缓存件（sha 1a9932da…）；同一缓存键 bcd4d3e792c108e5 在本席宿主缓存的副本 sha 亦不同（3ab33624…）⇒ 二进制 sha 随构建宿主而异、源同一，非缺陷。
- datad 63 条**确实执行非 SKIP**：go test -json 逐条 pass 事件计数，三角色 ACL/assignment/GC 用例在列；不沿用开工 12 项 PG SKIP。

### 3.1 run-build-tests 尝试史（负载时序 flake，门输入与基线字节零差）

- **门输入同一性**（evidence/gate-input-identity.txt）：tools/sessionhelper、scripts、deploy、view-service 对基线 bce1e1ee **零差异** ⇒ helper 门跑的是与基线逐字节相同的代码，任何红在构造上与 K1 新增无关。
- attempt1（19:49:43Z 起，load 10.1）：claude rc1 唯一红＝test_dispatch_lifecycle.AdmissionDeadlineRaceTest.test_admission_committed_before_deadline_wins（admission_unknown≠processed，截止窗时序）；codex rc0 1368/1368；inventory=100。
- attempt2（20:03:25Z 起，load 6.7）：claude rc1 唯一红＝AdmissionDeadlineTest.test_missing_accepted_uses_admission_deadline_and_recovers（同文件同族）；codex rc1 两红＝同格＋test_guide_staging.GuideRealAdapterBoundaryTest.test_claude_stream_json_user_frame_boundary_counts_zero_one_two（已登记 r64b O-2 的 2s 边界格）。
- attempt3（20:17:16Z 起，load 5.75）：**claude rc0 1368/1368**；codex rc1 唯一红＝AdmissionDeadlineRaceTest 同格。
- 单格/整文件对照（全部 rc0）：AdmissionDeadlineRaceTest 单方法 3/3 绿（load 6.4）；AdmissionDeadlineTest 单方法绿；guide_staging 边界单方法绿；**test_dispatch_lifecycle 整文件 codex profile 单跑绿**（evidence/flake-*.log）。
- attempt4（20:29:38Z 起，load 5.03）：**claude rc0 1368/1368**；codex rc1 唯一红＝test_guide_staging 边界格（r64b O-2 原格）。
- 整文件对照补：test_guide_staging 整文件 codex profile 单跑 **rc0**（evidence/flake-guide-file-codex.log）。
- 判：四轮红点全部落在已登记的负载敏感时序族（r64b O-2 guide_staging＋dispatch_lifecycle 截止窗；本席历史追记多次记录「红绿皆可在单文件出现，取决于负载时序窗」），门输入与基线字节零差、单格与整文件单跑全绿、作者规范环境 rc0 ⇒ **预存负载 flake，非本件引入，不阻断**。四轮中 claude profile 后两轮均 rc0；codex 每轮至多 1～2 红且无一新格。

## 4. 撤修矩阵（22 刀本席全跑＋覆盖判定）

- 原 7 刀（test-policy-mutations.py，evidence/policy-knives.log）：ref/raw/evidence/tasks/mode/sensitive/canonical 各 rc1 红在登记业务断言，恢复 rc0。
- 新 15 刀（test-k1-mutations.py --out，evidence/k1-knives/RESULTS.json＋逐刀 log）：chunk-allocation、serialization-bound、docs-runbooks-domain、reader-before-body、reader-size-before-body、reader-entry-binding、reader-seal、content、content-at-publication、metadata-required、deploy-anchor、anchor-binding、total-budget、failure-fence、atomic-pointer —— **15/15 rc1 红在登记业务句**，恢复全包 rc0（restore.log）。
- 缺靶负测（--selftest-missing-target）：rc1「mutation target count must equal 1; refused no-op」，真实 case 循环替换前报错、无空转（evidence/missing-target.log）。
- 变异用 Go overlay，不改产品文件；每刀替换计数＝1 强校验。
- **覆盖判定**：22 刀＋本席自写刀合计覆盖 A2/D-K1-01 范围门（ref/raw/证据名/tasks/mode/敏感/规范路径/docs-runbooks 域）、读前门（路径/大小/entry 绑定/克隆 seal）、内容门（筛查/发布处复检）、Meta 必填与 deploy 拒、锚绑定、预算（分块/序列化/总量）、失败栅栏与 CURRENT 原子性 —— 对 K1 声明的保护面**覆盖足够**。作者披露的排除项（tree hash 独立校验撤刀仍绿，因 Git 自身先拒 hash mismatch）不计有效刀、保留防御测试，口径诚实。

## 5. 隔离（只读克隆／临时目录／不写真实 HOME／PG 清理）

- reader Git 子进程（local_git.go git()）：固定 argv、/usr/bin/git、core.hooksPath=/dev/null、protocol.allow=never、HOME/XDG=sandbox、GIT_CONFIG_NOSYSTEM=1、GIT_CONFIG_GLOBAL=/dev/null、GIT_NO_REPLACE_OBJECTS、GIT_NO_LAZY_FETCH、GIT_TERMINAL_PROMPT=0；无网络/checkout/filter；每次调用前后 guard（alternates/grafts/commondir/worktrees 拒、全树 symlink 拒、refs/replace 拒、config 白名单、fingerprint seal 变化拒）。
- privateWithin：sandbox 必须 /tmp 下、0700、逐级 Lstat 非符号链接；克隆 --no-hardlinks --no-local，pack 链接数 1 实证（合成跑）。
- 三个跑器（run-sandbox/run-datad-pg/inventory-local）均 mktemp 0700 私有根、HOME=私有、结束 shutil.rmtree； crash 子进程 HOME=sandbox。本席合成跑 real_home_passed=false、network_used=false、sandbox_removed=true。
- PG：专用临时实例随机 loopback 端口、三角色显式 fixture 身份（不冒充用户权限）、STOPPED=1、pgtool rc0、无残留自有 master PID、私有根删除（RESULT.json）；私有 DSN/密码/PG 原始日志不入 Git（lifecycle.txt 仅三行安全生命周期）。本席跑后核 /tmp 无活 kb-pg 残留；唯一空目录 /tmp/kb-pg-n12wu_2g 系首轮 pgtool 未就绪即失败的 mkdtemp（无活进程），已移置 /tmp/kbk1-stale/ 留证（evidence/stale-dir-cleanup.json）。
- 作者证据安全扫描（SAFE-EVIDENCE-SCAN.json）＋本席 grep 抽核：证据无 credential URL／私钥／vendor key。

## 6. 删除面

基线→门源 0 删除（67 件全 A）；门源→tip 仅 docs。无旧提示/旧状态/旧断言丢失问题。既有 datad KBProvider 冻结面未动（kb.go 零差），新产品不接 datad/HTTP/KBProvider/在线 IPC（doc.go 与代码实核：internal/kbpoc 无网络/服务注册/定时器）。

## 7. 结论与观察项

**PASS，无阻断项。** 五项派单要求逐条满足：只新增（§0）、范围常量对 A2/D-K1-01 且路径门自写刀无绕过（§1）、原子代际真实 SIGKILL 两窗口恢复＋Meta/锚 fail-closed（§2）、四门自跑＋22 刀全红覆盖足够（§3/§4）、隔离与 PG 清理实证（§5）。

观察项（不阻断）：
- O-1：run-build-tests 在本席宿主负载下四轮各余 1～2 个已登记负载时序族红格（dispatch_lifecycle 截止窗／guide_staging 2s 边界，r64b O-2 家族）；门输入与基线字节零差、单格/整文件单跑全绿、作者规范环境 rc0。建议并入 r64b 负载抖动登记，不另开单。逐轮读数见 §3.1。
- O-2：rulings ref 的 docs/runbooks 未纳入（D-K1-01 只点名 main/preprod，proposal.md 明写 rulings 不扩）——保守 fail-closed，非缺陷；若未来放宽须组长裁定。
- O-3：REPORT 披露边界属实且必要——内容筛查保守不识别全部语义秘密、注册 Meta 非认证系统、LoadCurrent 非用户授权面、SIGKILL 非真实断电、512MiB 为磁盘索引限额非 RSS、真实资料无获批 owner 映射不伪造、20 题为候选锚复算非搜索召回。K2 不得把本机 LoadCurrent 当用户授权接口。
- O-4：pgtool 二进制 sha 随构建宿主而异（源同一、缓存键同一），跨席比对须以源零差为准，不以二进制 sha 判同一性。

## 8. 证据清单

见同目录 evidence/（大日志 gzip）与 SHA256SUMS。关键件：scope-check.txt、gate-input-identity.txt、qwen-knives.log＋zz_qwen_review_knives_test.go＋qwen-knife-sensitivity.log、k1-race.json.gz（含真实 SIGKILL PID）、datad-pg/（RESULT.json＋datad.log.gz＋lifecycle.txt＋setup.log）＋datad-name-diff.txt、policy-knives.log、k1-knives/（RESULTS.json＋15 刀 log＋restore.log）、missing-target.log、openspec-strict.log、coords.log、synthetic/、rbt-attempt{1,2,3,4}.log.gz＋rbt{2,3,4}-master.log＋flake-*.log（含两整文件 codex 对照）、pgtool-sha.txt、stale-dir-cleanup.json、kbk1-gates.sh＋kbk1-datad.sh＋kbk1-rbt{2,3,4}.sh。
