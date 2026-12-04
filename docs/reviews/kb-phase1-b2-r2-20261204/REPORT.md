# KB B2-R2 修复交件（F-KB-B2-01：周期采集路径告警）

- 分支：`qwen38mvb4/kb-phase1-20261203`；被审 tip `44f43114fb81951f1a811f93514b9c6c0e94ceaf`（k31 复核 `afadf2e5` FAIL）。
- 本交件产品改动只有 `internal/kbpoc/collector.go`（＋43／−9 行级）；其余为测试两件、openspec spec／tasks。相对被审 tip 共 5 文件＋165／−9（含本报告前的两个提交）。
- 只读复核边界不变：不部署、不连现网、不开凭据、不动他席分支。

## 1. 修法：聚合口径（二选一之「并入 Sync 返回」），理由

`Collector.Sync` 原实现把 `RebuildRef`／`Refresh` 的原始错误吞掉（只并入 `MarkSuspect` 自身错误），缺 ref suspect 事件同样静默；`Run` 只在 Sync 返回非 nil 时调 `OnError`，故周期路径护栏触发不告警（k31 实证 `K31_KB009_GUARD_ALERT_MISSING sync_err=<nil> alerts=[]`）。

选择**把失败归约为闭标签后并入 `Sync` 返回值**，不在 Sync 内直接调 `OnError`。理由：

1. 复用 `Run` 既有单一告警缝：每周期 Sync 返回一个聚合错误，`OnError` 恰被调一次（多 ref 失败也聚合为一封），天然满足「告警恰一次」契约，无需在 Sync 内另设计数／去重。
2. Sync 全程持 `c.mu`；若在锁内回调受信 `OnError`，回调再调 `Seen()`（同样取 `c.mu`）即死锁。聚合口径把回调留在锁外（Run 层），无重入面。
3. 逐 ref 继续处理、失败计数与「同 tip 三次退避」、保旧代、不发布语义逐字未动；`Run` 本身零改动。

三条 suspect 路径全部覆盖（collector.go）：

- `Refresh` 失败（:145）：`syncErr = errors.Join(syncErr, closedSyncError(ref, e))`，随后 `MarkSuspect`，其自身错误也归约并入。
- `RebuildRef` 失败（:154，含护栏 `ErrGuard`）：同上。
- 已见 ref 缺失（:129）：并入闭标签 `KBK_SOURCE:ref_missing:<ref>`，再 `MarkSuspect`（其错误归约并入）；不再提前 `return`，与逐 ref 继续一致。

告警重复语义（如实写明）：重建／刷新失败沿既有退避——同一坏 tip 处理三次后跳过，告警随之停发；缺 ref 无退避，ref 持续缺失期间每周期告警一次（持续 suspect 态持续可见；节流归 B5 告警接线，不在本件引入）。

## 2. 闭标签归约（closedSyncError）与错误泄漏审计

并入返回值前一律经 `closedSyncError(ref, e)`（collector.go:85）归约：

| 输入错误类 | 输出（再 wrap 获准 ref 名） |
| --- | --- |
| `errors.Is(e, ErrGuard)` 且消息恰为 `KBK_GUARD:reject_ratio`／`KBK_GUARD:pass_drop` | 原闭子标签错误 |
| 其余 `ErrGuard` 链 | `KBK_GUARD` |
| `ErrLimit` 链 | `KBK_LIMIT` |
| `ErrAdmission` 链 | `KBK_ADMISSION` |
| 其余（含原始 OS 错误、ctx 错误） | `KBK_SOURCE` |

ref 只来自闭集 `mirrorRefs`（main／preprod／review/opus50tc2k/rulings／tasks/v0.1-B），输出消息只含闭标签常量与获准 ref 名，不含路径／命中值。

逐路径审计（为何必须归约而非直传）：

- `RebuildRef` 各失败路径（NewGitReader／ResolveLocal／ListTree／ReadBlob／verifyTrees／RebuildLocal／poisonGuard）返回闭哨兵或 ctx 错误；`readSmall` 的原始 `os.OpenFile`／`ReadAt` 错误在 `state()`／`poisonGuard`／复用判定内部即被消费为 `ErrSource`，不外逸。
- 🔴 `Refresh → fetchPins → normalizeMirrorConfig`（mirror.go:86）末行 `return os.WriteFile(...)` 直传原始 `*PathError`，消息含 bare 仓 config 绝对路径——这是真实存在的泄漏向量，直传并入即违 KB-009 闭标签契约。归约后该路径输出恰为 `KBK_SOURCE:<ref>`（集成测试实证，见 §4）。
- `ProbeTips`／`probeWithRetry` 失败本就闭（mirrorGit 只返回 `ErrSource`／ctx），Sync 顶部直传不变。

## 3. Requirement 先行

- `openspec/changes/kb-phase1-impl/specs/knowledge-base/spec.md` KB-009 增两场景：「周期采集路径告警」（失败 MUST 并入 Sync 返回、Run 每周期至多 OnError 一次、逐 ref 继续／保旧代／不发布不变、告警只含闭标签与获准 ref 名）与「告警闭标签化」（含路径系统错误 MUST 归约，不回显）。prose 加一句指针（strict 要求 ≤500 字符，细节在场景内；首跑 rc1 即因此，修正后 95/0）。
- `tasks.md` 增 T-11（B2-R2）登记。
- 先落 spec／tasks，后改产品（提交 ca509fd49 内顺序可核：spec 与产品同提交，spec 场景先行写就）。

## 4. 契约测试（新增 3＋调整 2）

新增：

1. `TestKB009PeriodicGuardAlertOnce`（kb009_kb010_test.go）：真实本地镜像，先成一代 1 好文档；源前进加 9 坏文档（90% 拒收）；`Run`（interval 1h，OnError 内 cancel，2s 兜底超时）⇒ 断言 `alerts` 恰 1（`KB009_PERIODIC_ALERT_NOT_EXACTLY_ONCE`）、`errors.Is(ErrGuard)` 且含 `reject_ratio`（`KB009_PERIODIC_ALERT_NOT_GUARD`）、告警不含源／索引路径（`KB009_PERIODIC_ALERT_LEAKS_PATH`）、旧代保留 suspect 且 commit 为旧钉（`KB009_PERIODIC_OLD_GEN_NOT_KEPT`）、Seen 未前进（`KB009_PERIODIC_NEW_GEN_PUBLISHED`）。
2. `TestPeriodicSyncAggregatesOneAlert`：四 ref 全部 meta 失败 ⇒ OnError 恰一次（`KB009_AGGREGATED_ALERT_NOT_ONCE`）、聚合错误含全部四个 `KBK_ADMISSION:<ref>`（`KB009_AGGREGATED_ALERT_REF_MISSING`）。
3. `TestSyncFailureClosedLabels`（mirror_collector_test.go）：初代后 chmod mirror config 0400（非 root uid 1006 可触发），源前进 ⇒ Refresh 末段 `os.WriteFile` 原始 `*PathError`；断言 Sync 错误消息恰为 `KBK_SOURCE:main`（`KB009_SYNC_ALERT_LEAKS_RAW`）、`errors.Is(ErrSource)`；另以构造的原始／wrap 错误单测归约函数（`KB009_SANITIZER_LEAKS`）。

调整（按 k31 报告明示的告警契约）：

- `TestFailureKeepsOldGenSuspect`：失败 Sync 由「期望 nil」改为期望非 nil 且 `errors.Is(ErrAdmission)`（`KB009_SYNC_FAILURE_ALERT_MISSING`）；旧代 suspect／恢复绿断言原样保留。
- `TestMissingRefNoOverwrite`：缺 ref Sync 由「期望 nil」改为期望非 nil、`errors.Is(ErrSource)` 且含 `ref_missing:main`（`KB009_MISSING_REF_ALERT_MISSING`）；旧代不覆盖断言原样保留。

五测试定向跑（-v）：全 PASS（evidence/targeted.log）。

## 5. 撤修刀（独立 detached worktree /tmp/qw-kb-b2r2-knives，字节快照恢复）

新三刀（run-knives-b2r2.py，evidence/knives-b2r2.log）：

| 刀 | 变异 | 红断言 | 恢复 |
| --- | --- | --- | --- |
| K-B2R2-SWALLOW | 删 RebuildRef 分支的 syncErr 并入（恢复吞错原形） | `KB009_PERIODIC_ALERT_NOT_EXACTLY_ONCE`（alerts=0） | rc0 |
| K-B2R2-MISSING | 删缺 ref 的 errRefMissing 并入 | `KB009_MISSING_REF_ALERT_MISSING` | rc0 |
| K-B2R2-RAW | 归约 default 分支改直传 `closed = e` | `KB009_SYNC_ALERT_LEAKS_RAW` | rc0 |

三刀均 rc1 且 assertion_hit=True，恢复 rc0，`ALL_B2R2_KNIVES_OK`。

作者五刀复跑（run-knives-b2r.py 之 ROOT 替换副本，同 knife worktree）：K-B2R-SKIP／GUARD／SYSFAIL／ROOT／0700 全红在原名断言、恢复 rc0，`ALL_KNIVES_OK`（evidence/knives-author-five-rerun.log）——证明本次 collector 改动未破坏既有刀锚。

## 6. 门读数（本环境，串行）

- 跑前 df：`overlay 3.7T 2.8T 731G 80% /`（㊿-补256 ≥100GB 满足）。
- `go build ./...` rc0；scoped vet（kbpoc／datad／cmd/dingwei-datad）rc0（evidence 链内 BUILD_RC／VET_RC；全树 vet 之 feishu_sticky 既有红＝O-VET-FEISHU-STICKY，不在本件）。
- kbpoc＋datad 私有临时 PG strict（HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0、短 TMPDIR、-p 1、剥继承 env）：`ok internal/kbpoc 30.677s`、`ok internal/datad 13.857s`，KB_RC=0（evidence/kb-gates.log）。
- openspec 1.16.0 `validate --all --strict`：95 passed／0 failed，rc0（evidence/openspec.log；首跑 94/1 为 KB-009 prose 超 500 字符警告，场景化修正 011ae382f 后复跑绿）。
- 完整 `scripts/run-build-tests.sh`（剥继承 env、官方 Go 1.22.2、venv python 3.12.3；18:27:40Z～18:45:01Z，约 17 分钟）：**rc0**，末行 `BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`（evidence/canonical.log）。
  - helper 双 profile 各 **1497/1497 rc0**（files=109，groups=[1485,12]；claude 与 codex 均首轮绿）；日志内 `[driver-adapter][FAILED]` 行为负测夹具预期噪声，所在用例全 PASS。
  - python 27／shell 2 全绿；go m8 真实 helper→WS→Hub 回环 `ok internal/m8 107.805s`。
  - 本环境本轮未现 k31 所报 no_cache／None body／admission_unknown 间歇簇；如后续复跑出现，按 O-1 负载簇口径单列，不改写本读数。

## 7. 边界与残余

- k31 所报 helper 标准 build 间歇红（no_cache／None body／admission_unknown）与本件无关，不处理；本环境完整门读数如实附 §6，若遇同簇负载红按 O-1 口径单列，不改写为绿。
- 缺 ref 持续缺失期间每周期告警（无退避）为本次明示语义；节流归 B5 告警接线。
- 真实语料内容准入（B5）、dw123 部署（另 GO）不在本件。
- 产品树相对 ca509fd49 至最终 tip 仅 openspec 文档差（011ae382f），完整门所跑产品代码与最终 tip 逐字相同。
