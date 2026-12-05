# S-KB-PHASE1 B1 交件报告（PoC 基座并入＋旧面关闭＋O-1）

- 承办：qwen38mvb4.zzc；授权：S-KB-PHASE1 计划核准信（㊿-补251，rulings tip 4a6fffc8）；
  顺序按组长核收信 dw-dlv_fae2f9dc：DEF-GUIDE-002 冻结候复核，B1 即刻开工。
- 分支：qwen38mvb4/kb-phase1-20261203（计划件 2f71cfeab 之上追加，计划原文不改）。
- 本批提交：
  - 889cb350d merge：PoC 基座 b5e31412 全量并入（D-1 甲）；
  - 7efbf6d67 feat：旧面关闭＋O-1 修复（6 文件，＋120／−156）；
  - fb7973ab3 test：K2 旧旁路测试对齐 MUST 关闭（1 文件，＋15／−8）；
  - 本报告与证据提交（tip 以 ls-remote 为准）。
- 🔴 DEF-GUIDE-STAGING-002 修复 0b67f7d1 未并入本分支（组长令：复核 PASS 后再并）；
  本批整门若 guide_staging 边界格负载红，按具名候补登记，不静默 SKIP。

## 一 PoC 基座并入（D-1 甲，必做项 1 前置）

- ls-remote 核 coder56solzzc/kb-poc-k1-20261126＝b5e31412fc7e3ef251a5071d313d241fd0a50b95。
- 正式 merge 前 merge-tree --write-tree 预验 rc0（树 21c2fcdd），实际 merge 树逐字相同；
  411 件纯新增（＋51741），含 internal/kbpoc、internal/kbpocdemo、tools/kb-poc、
  openspec/changes/kb-poc-k1..k4、openspec/specs/knowledge-base-poc 与 K1～K4 复核证据。
- K1～K4 已复核出处原样保留；PoC 文档零改写（README-K2 的 FSGrep 历史叙述由本批清单注明取代）。

## 二 旧面关闭/改造（必做项 1，冻结设计 §14）

- 全量调用者盘点见 OLD-KB-CALLERS.md（rg 全仓＋go build ./... 编译兜底；
  helper/view-service/deploy/scripts/client 零命中）。
- 关闭语义：
  1. FSGrepProvider 整体移除——无授权全目录检索旁路在结构上不可再被接线；
  2. POST /v1/kb/ingest：MUST 关闭，任何角色、任何 provider 配置一律 501（withAuth 401 边界保留）；
  3. POST /v1/kb/query：未配置受权 provider 一律 501；受权 provider（kbpoc，先过滤后检索）
     经 Config.KB 接线的可测接口边界保留（B2/B3 正式接线）；
  4. DATAD_KB_DIR 不再接线任何 provider（legacyKBEnv 恒 nil＋Warn，单测钉住）。
- void audit（server.go:120-130，fail-open）范围判定：旧 kb.ingest 审计路径随写口关闭不再可达；
  正式 fail-closed KB 审计 adapter 属冻结设计 §11／计划 B5/T-07，本批不动其余 datad 操作审计。
- K2 测试对齐（fb7973ab3）：TestK2NoLegacyQueryOrIngestBypass 原 ingest 断言编码关闭前行为
  （422＋NOT_FOUND_OR_HIDDEN 经 provider.Ingest）；冻结 §14 MUST 关闭后改为断言恰 501 且不泄正文。
  query 断言与直接 Ingest hidden 断言不动；KBK2-007 撤修刀（Ingest→nil）复验仍红
  （evidence/kbk2-007-knife.log），K2 刀矩阵语义不失效。
- 关闭负测与三刀（C1 还原旧写口／C2 重新接线／C3 撤 query 501）均红在业务断言，
  无刀基线绿：evidence/knives-closure.log。

## 三 O-1 修复（canonical 内嵌 PG 离线参数）

- run-k4-bundle.py 新增 pgtest_wrapper()：在私有目录生成 PGTEST_BIN 包装器，
  把 -cache-root 固定为与专用 pg 段（run-k2-pg.py）同一 --pg-cache；canonical 与各 Go 段
  的内嵌 PG 同源使用缓存，离线宿主无需人工符号链接或预热私有 HOME。README-K4 同步。
- 探针（evidence/o1-probe.log）：真实模块函数生成包装器→假 pgtool 记录 argv：
  -cache-root 钉住、参数透传、含空格路径正确引用、0700；
  撤修刀（去 -cache-root 的旧式包装器）→ 红（工具拿不到共享缓存）。
- 离线复跑（evidence/canonical-offline.log）：全新私有 HOME（无 .embedded-postgres-go）、
  GOPROXY=off、PGTEST_BIN=包装器、HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0，
  scripts/run-build-tests.sh 整门读数见下节。

## 四 门读数

1. PG strict（datad＋kbpoc，tools/kb-poc/run-k2-pg.py，专用临时库）：
   **128 pass／0 fail／0 skip，rc0**（evidence/pg-strict/RESULT.json）。
   清理核验：remaining_owned_postgres_pids=[]、private_root_removed=true、pgtool rc0。
   pgtool SHA b0d8a3f7d96245e0f459f88cf5356a178aea85ee887c253fbfde0ec2141ac37e（官方 Go 1.22.2 构建）。
   RESULT.json 的 dirty=true 仅因当时未跟踪的本证据目录；产品源码＝提交 fb7973ab3，无未提交产品改动。
2. canonical 整门（scripts/run-build-tests.sh；env -i 剥继承、全新私有 HOME、GOPROXY=off、
   PGTEST_BIN=O-1 包装器、HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0、DW_*_PYTHON=隔离 venv）：
   - claude profile：1473＋12 ran，**failures=1＝具名红**（非 SKIP）：
     test_guide_staging.GuideRealAdapterBoundaryTest.test_claude_stream_json_user_frame_boundary_counts_zero_one_two，
     红在原第二帧断言 timed out waiting for adapter boundary；日志链＝受理先于 writer 返回→
     100ms settle join 超时→恢复→AttributeError: FakeProc 缺 kill→FIFO quarantined。
     即 DEF-GUIDE-STAGING-002 _residual（O-B0-1）：修复 0b67f7d1 按组长令未并入本分支
     （复核 PASS 后再并）；该格对基线逐字节相同、非本批引入。计划核准口径允许具名登记，不静默 SKIP。
     002 复核 PASS 并入后承诺复跑整门转绿。
   - codex profile：**1485（1473＋12）rc0**，SKIP 0。
   - 整门 set -e 在 claude 具名红处停于 python/shell 段之前；两段以同一离线环境单独补跑：
     **27 个 Python 文件＋2 个 shell 文件全绿**（PY_SH_OK python=27 shell=2；
     shell roundtrip 内 m8 Go PG 经同一包装器跑真实临时库）。
   - 读数原行：evidence/canonical-offline.log.gz（claude/codex 两 profile 全文）、
     evidence/py-sh-offline.log（补跑段全文）。
3. openspec validate --all --strict：**94/94 passed, 0 failed**（evidence/openspec-strict.log）。
4. 撤修刀（evidence/knives-closure.log、knives-rerun.log、kbk2-007-knife.log）：
   - C1 还原旧写口 → TestKBIngestClosedMUST 红（got 403, want 501）；
   - C2 重新接线 DATAD_KB_DIR → TestLegacyKBEnvNeverWiresProvider 红；
   - C3 撤 query 501 → TestKBLegacyQueryBypassClosed 红（got 200 hits）；
   - KBK2-007（Ingest→nil）→ TestK2NoLegacyQueryOrIngestBypass 红（K2 刀矩阵语义保持）；
   - 无刀基线两包 ok（GREEN）。全部红在业务断言，非编译/无关分支。
5. O-1 探针（evidence/o1-probe.log）：PROBE_GREEN（-cache-root 钉住、透传、空格路径引用、0700）；
   撤修刀（去 -cache-root）KNIFE_RED。
6. SKIP 汇总：PG strict 0；canonical 两 profile 0；python/shell 补跑 0。唯一非绿＝上述具名红 1 格。

## 五 边界与纪律

- 不部署、不触现网/预发、不新增凭据或外部服务；本批无 §4 请示项新增。
- 产品改动仅旧面关闭与 O-1 入口；kbpoc 引擎产品代码零改动（仅一处 PoC 测试对齐，理由见 §二）。
- 运行环境：官方 Go 1.22.2（/tmp/r65-official-toolchain）、隔离 venv 3.12.3、env 剥继承、
  私有 HOME、短 TMPDIR、PYTHONPYCACHEPREFIX；PG 二进制缓存 /home/is3/.embedded-postgres-go（18.3.0）。
- 证据与 SHA256SUMS 在本目录；.log 按 git add -f 入库。

## 六 R2 返工（F-KB-B1-01，2026-12-03T17:3xZ；coder56 复核 93b16aa9 唯一阻断）

- **阻断成因**：995984bc 新增证据 evidence/knives/ 下刀源码 c1-kb.go（package datad）、c2-main.go（package main）、c3-kb.go（package datad）、kbk2-007-provider.go（package kbpoc）均为 .go 且无 go:build 排除，同目录混包 ⇒ 干净树 `go build ./...` rc1（found packages datad and main）。非既有红，是报告 tip 新增证据组织问题。
- **修法（仅证据组织，产品零改动）**：四个刀源码 `git mv` 改名为 `.go.txt`（c1-kb.go.txt／c2-main.go.txt／c3-kb.go.txt／kbk2-007-provider.go.txt），Go 不再发现该目录任何 .go；`run-knives.sh` 的 overlay **替换源**路径同步改 .go.txt（overlay **目标**产品路径 internal/datad/kb.go、cmd/dingwei-datad/main.go、internal/kbpoc/provider.go 保持 .go 不变）。SHA256SUMS 同步重算。
- **判别力保留（复跑实证）**：官方 Go 1.22.2 重跑 run-knives.sh，四刀全 RED（c1 TestKBIngestClosedMUST／c3 TestKBLegacyQueryBypassClosed／c2 TestLegacyKBEnvNeverWiresProvider／KBK2-007 TestK2NoLegacyQueryOrIngestBypass，各红在业务断言），基线三包 GREEN，rc0（evidence/run-knives-after-rename.log）。.go.txt 作 overlay 替换源不影响 go test -overlay 读取。
- **干净克隆门（最终 tip 产品树）**：官方 Go 1.22.2 完整非浅克隆（--no-hardlinks），`go build ./...` **rc0**（evidence/r2-clean-build.log）——F-KB-B1-01 包冲突闭合，全仓编译通过。
- 🔴 **`go vet ./...` rc1＝既有问题，非本批引入（如实报，不冒称 rc0）**：唯一报错为 internal/m8/feishu_sticky_modes_test.go:24 与 feishu_sticky_test.go:158/538/552/566/591/668 对 store.FeishuStickyKey 结构体字面量用无键字段（composites 检查）。这些测试文件与 internal/store 相对 main 1d5941bc **逐字节未改**（git diff 空）；**main 对照** `go vet ./internal/m8` 于 1d5941bc 同样 **rc1、同样报错**（evidence/vet-main-m8-control.log）。故该 vet 红在 main 即存在，与 B1 刀改名无关；「产品不动」约束下不在本单修无关测试。**B1 相关包** `go vet ./internal/datad ./internal/kbpoc ./cmd/dingwei-datad` **rc0**（evidence/vet-b1-packages.log）。建议：若需全仓 `go vet ./...` rc0，另开 test-only 小单把 feishu_sticky 测试结构体字面量改有键（不在本返工范围）。
- **非 docs／openspec 统计更正（采纳 coder56 实测）**：merge 889cb350 之后非 docs／openspec 实际 **7 文件＋135／−164**（含 tools/kb-poc/README-K4.md），与 coder56 独立 SCOPE.json 逐字一致；本交件来信曾误写 8 文件＋137／−165，以本节为准更正。7 文件 numstat：cmd/dingwei-datad/main.go 10／4、cmd/dingwei-datad/main_test.go 17／0、internal/datad/kb.go 8／111、internal/datad/kb_test.go 59／40、internal/kbpoc/provider_test.go 15／8、tools/kb-poc/README-K4.md 2／0、tools/kb-poc/run-k4-bundle.py 24／1（evidence/r2-nondocs-numstat.txt）。上文 §一本批提交分列（6 文件＋120／−156）＋（1 文件＋15／−8）合计即 7／＋135／−164，原分列无误。
- 围栏不变：不部署、不触现网、产品代码零改动；B1 分支只追加提交（995984bc 之上），不改写历史。复审仍 coder56。
- **最终 tip 干净克隆复跑**：交件 tip（0806bac36 之上追加本证据节）产品＋.go 树与 0806bac36 逐字相同（仅差证据 .log／SHA256SUMS）。于 0806bac36 完整非浅克隆复跑：`go build ./...` **rc0**、`go vet ./...` **rc1**（同一既有 internal/m8 feishu_sticky 无键字段，非本批），原行 evidence/r2-finaltip-build.log／r2-finaltip-vet.log／r2-finaltip-rc.txt。F-KB-B1-01（包冲突致全仓编译红）确已闭合。
