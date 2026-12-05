# KB B2 demo 冻结期望 v3 坐标刷新（kbpocdemo 修复）

- 授权：组长第二次停报裁定 dw-dlv_42b9cb56316403dfd19a6790ca4e6b23（2026-12-05T19:11Z）第一节；r72 集成停报 request dcd04996c4ef478fb2e5f7d3528ba38e。
- 分支：qwen38mvb4/kb-b2-demo-v3-refresh-20261205，基 f70b1914b8a79ae890f175b820ea6b4df5a4845d（KB B2+B3 r72 冻结点；🔴 不含 B4——B4 不进 r72，与 m8/k31 修复同流程：新分支基于被并 commit，不带后续批）。
- 复核：k31 增量复核（组长派）；组长发 commit 后并入 r72。决断点 2026-12-06T12:00Z（未过复核则件5 整件退出 r72 顺延 r73）。

## 1. 机制更正（🔴 与裁定前提不同，报组长核）

裁定前提为「v3 新准入 rulings runbooks 文档进入索引 ⇒ 期望外命中」。实核机制不同：

- demo 语料闭集（corpus.json，8 文档）中**没有** rulings docs/runbooks 路径文档；rulings 侧唯一文档 docs/rulings/decision.md 走 `ref==RefRulings && HasPrefix(p, PathRulings)` 分支，**v2/v3 均准入**。v3 的白名单扩展（CheckPath docs/runbooks 分支加 RefRulings）对本语料准入面**零影响**。
- 真机制：chunk 坐标公式含 PolicyVersion——internal/kbpoc/metadata.go:300 `key=json.Marshal([enterprise, RepositoryID, Ref, Commit, PolicyVersion, path, ordinal, digest])`，chunk ID=sha256(key)。PolicyVersion v2→v3 使**全部** chunk ID 重算；冻结期望（answers.json，v2 下测得）的 chunk 坐标整体失配 ⇒ 每题 returned=1、hit=0、false_positive=1（K3_UNEXPECTED_HIT／K4_FALSE_POSITIVE）。
- 命中文档集合与内容**零变化**：18 正例的 ref/commit/path/ordinal/内容 digest 与 v2 冻结期望逐一相同，仅 chunk ID 因公式政策输入变化。无新文档、无检索质量变化；裁定第 1 条「不相关⇒真假阳性另报」分支不适用。

## 2. 修复口径（符裁定四条件）

1. **不抄实测输出**：期望坐标由公式独立推导——derive_chunks.py（本目录）以 Python 重实现 makeChunks 分块（heading flush／16384 字节界／UTF-8 边界回退／fence 跟踪，逐行对照 metadata.go:282-363）＋chunk ID 公式；对冻结 v2 期望自证 **18/18 精确复现**（selfcheck.log），证明推导器与引擎等价后，仅将公式政策输入换 v3 算出新坐标（derived-v3.json）。引擎读数只用于验证（修后绿），不作期望来源。
2. **判定语义零放宽**：server_test.go／k4_bundle_test.go 零改动（hit/miss/false_positive 计算与阈值原样）；corpus.json 零改动（闭集不删 rulings 文档）；answers.json 仅 18 处 chunk 字符串替换（6 唯一坐标，多题共享同 chunk），题目、query、kind、pins、notice 逐字节不变（answers-v2-to-v3.diff）。
3. **刀**：PolicyVersion 回退 v2 ⇒ 新期望必红在具名断言（K3_UNEXPECTED_HIT／K4_FALSE_POSITIVE）；恢复即绿。读数 §4。
4. **KB 门清单增补**：docs/design/kb-phase1-impl/PLAN.md 追加「门清单增补」节——internal/kbpocdemo 整包列入 KB 每批门；PolicyVersion 变更必须同步刷新 demo 冻结期望（按本件推导口径）。

## 3. 逐题裁定表（18 正例；2 负例 Q19/Q20 无期望坐标、零改动）

| 题 | 期望文档（ref:path，与 v2 同） | ordinal | 内容 digest（前 16，与 v2 同） | v3 chunk（前 16） | 裁定 |
|---|---|---|---|---|---|
| K3-Q01/02/03/15 | main:docs/guide.md | 0 | b89d020d9794aca6 | 56a86904adf017d1 | 同文档同内容，坐标按公式重算 |
| K3-Q04/05/06 | preprod:docs/design/preview.md | 0 | 8146208bc00cc104 | f28b4f302d254d88 | 同上 |
| K3-Q07/08/09/16/17 | review/opus50tc2k/rulings:docs/rulings/decision.md | 0 | 87e6d5a61959f267 | 052f9e02274c75c6 | 同上（该文档 v2 已准入，非 v3 新增） |
| K3-Q10/11/12/18 | tasks/v0.1-B:runbooks/check.md | 0 | d9291481f021f88a | fdda957182898061 | 同上 |
| K3-Q13 | main:docs/reviews/demo/REPORT.md | 0 | 09009365edd1c8de | b0c3b8b7bde0af44 | 同上 |
| K3-Q14 | main:docs/private.md | 0 | e85f346e0fcef9d2 | 9da023975fcec167 | 同上 |

全 18 题新命中即原冻结答案文档本身（相关性自明）；无期望外文档。完整 64 位坐标见 derived-v3.json 与 diff。

## 4. 门与刀读数（已收，原始日志在本目录）

环境：官方钉定 Go 1.22.2（/tmp/r65-official-toolchain，sha256 0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4）、env -i、HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0、GOMAXPROCS=2、-count=1 -p=1。

| 项 | rc | 读数 | 日志 |
|---|---|---|---|
| kbpocdemo 整包 PG strict（修后终验） | 0 | ok 12.545s | kbfix-demo-final.log/.rc |
| kbpocdemo 整包（修后首验） | 0 | ok 13.542s | （首验读数，终验以上行为准） |
| 刀：PolicyVersion v3→v2 回退（internal/kbpoc/policy.go:11） | 1 | K4_FALSE_POSITIVE K3-Q01（k4_bundle_test.go:223）＋K3_UNEXPECTED_HIT（server_test.go:78），TestK3FrozenTwenty 14 子格红＋TestK4FreshExistingAndRestoredSandbox 红 | kbfix-knife-red.log/.rc、kbfix-knife-state.txt |
| 刀恢复（v3） | 0 | ok 13.268s | kbfix-restore-green.log/.rc |
| kbpoc 整包 PG strict | 0 | ok 46.720s | kbfix-kbpoc.log/.rc |
| datad 整包 PG strict | 0 | ok 14.197s | kbfix-datad.log/.rc |

刀满足裁定第 3 条：回退政策版本 ⇒ 新期望红在具名业务断言（非编译错/夹具错）；恢复即绿。

## 5. 交件坐标

- 分支：qwen38mvb4/kb-b2-demo-v3-refresh-20261205；基 f70b1914b8a79ae890f175b820ea6b4df5a4845d（不含 B4）。
- commit：本提交（tip 以 ls-remote 回读为准，交件信同步报原行）。
- 改动面：internal/kbpocdemo/fixtures/answers.json（18 处 chunk 字符串）＋docs/design/kb-phase1-impl/PLAN.md 第 8 节（追加）＋openspec/changes/kb-phase1-impl/tasks.md（追加一行）＋本证据目录。测试、corpus.json、产品引擎代码零改动。
- SHA256SUMS：本目录（不含自身）。
