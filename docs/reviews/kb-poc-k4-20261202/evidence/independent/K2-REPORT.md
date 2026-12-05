# S-KB-POC-K2 独立复核

被审仓：`wego-ai/dingwei`。被审分支 `coder56solzzc/kb-poc-k1-20261126`，tip `ed4e516b403b2a5c1ba1edbbd0850916e2870a94`，tree `7040489aa722b897ffc2fb73e88ae4f84e2fab39`。本次检查固定在该 tip；相对合并基 `9e3c19d68e32ad5b95b0d0bc03baeea432278faf` 共40个新增文件，无修改/删除既有文件。

## 结论

**FAIL** — 派单要求每次分页与 fetch 引用同时绑定主体、企业、查询、scope、策略、revision、generation。分页 cursor 包含查询摘要，但 fetch 使用的不透明 Source reference 不含查询摘要，`Fetch` 也没有查询参数可检查。独立探针用同一 Source 分别命中 `needle` 与 `answer`，两个 Source reference 完全相同，解封后的 `Query` 均为空；探针在“fetch ref 必须绑定发起查询”业务断言上红。代码位置见 `internal/kbpoc/provider.go:324-326, 363-364, 496-501, 508`，证据 `evidence/fetch-query-binding/`。

## 派单要求逐项核对

| # | 要求 | 判断与证据 |
|---|---|---|
| 1 | 先形成受权候选集，再枚举/计分；先查后滤撤修刀须业务红 | **PASS。** `view` 先以主体显式 grant 形成 ID 集，engine 只接收 `CandidateSet`；`Read` 再核 ID。未授权 Source body spy 为0。独立复跑 selector 刀时 `TestK2AuthorizedBeforeBodyAndScoring` 红在“unauthorized source reached engine enumeration”；见 `evidence/mutations/KBK2-002-selector-mutant.log`。 |
| 2 | Source ID、同代 Meta/锚、分页与 fetch 均绑定主体、企业、查询、scope、policy、revision、generation；变化即拒 | **FAIL。** ID/Meta/锚同代关联正确；cursor 的 `Binding`（含主体、企业、策略版本、revision、grants）、generation、scope、query hash 均校验。fetch Source reference 只封装 kind、授权指纹、generation、scope、Source ID，缺 query hash，且 Fetch 不接 query；不同查询可生成同一 Source reference。其余身份、权限变化仍会通过 `Binding` 失效。见前述探针和 `provider.go`。 |
| 3 | 无 public/owner 默认；可靠审计失败关闭、不返回正文；独立关闭 audit writer 刀 | **PASS。** 默认无 grant 即拒；PG writer 真实关闭后 Query 无正文。另自写 overlay 撤掉 append-error 检查：审计 writer 失败时业务断言“closed audit writer returned query body”红，baseline/restore rc0。详见 `evidence/audit-writer-knife/`。 |
| 4 | Ingest 仅走 K1 验证构建；旧 FSGrep 处置与报告一致 | **PASS（范围明确）。** `Ingest(KBDoc)` 拒绝，内部 `BuildVerifiedLocal` 使用 K1 Reader/Gate；无旧 HTTP/工具接线。FSGrep 旧实现保留且仍有旧行为，报告明确说正式一期接线前必须另行关闭/改造；本次 diff 没改 FSGrep 或既有入口，未把原型误称为生产修复。 |
| 5 | 独立跑 build、OpenSpec strict、专用 PG datad+kbpoc、race 和九刀；每刀基线绿、变异业务红、恢复绿 | **门通过；第2项语义缺口仍阻断。** 见下方读数。 |
| 6 | 核 `SOURCE-EQUIVALENCE.json`；证明不足则最终 tip 重跑 canonical | `VERIFY.py` 在原 tip rc0；报告的 equivalence JSON 仅列2af至f75的4个变化路径和文字说明，没有可逐项复算的完整执行闭包清单。为避免依赖该摘要，本席在最终被审 tip `ed4e516b` 独立重跑完整 `scripts/run-build-tests.sh`：隔离 Python 环境 rc0，静态门全部通过，构建门终标记通过。因而最终源门读数直接成立；该 JSON 本身的闭包证明仍不够自描述。 |

## 独立读数

- `scripts/run-build-tests.sh`：默认 `/usr/bin/python3` 首跑 rc1，helper case discovery 未收齐4个模块；按承办记录使用隔离 Python 环境重跑 rc0。helper Claude、Codex 各 1368/1368（各100文件）；其余 Python 27文件共316项；2个 shell 脚本通过，Hub roundtrip含6个顶层用例；终标记 `BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`。官方 Go `1.22.2`。原始输出 gzip 与 rc 在 `evidence/build/`。
- OpenSpec `1.16.0` strict：rc0，73 passed、0 failed，`evidence/openspec/strict.log`。
- 隔离专用 PostgreSQL 实跑 datad + kbpoc：rc0，126 pass、0 fail、0 skip；专用临时根清理，owned postgres PID 为0，证据 `evidence/pg/`。
- K2 focused：`go test -count=1 -json ./internal/kbpoc` rc0，62 pass、0 fail、1 skip。K2 race：rc0，18 pass、0 fail、1 skip、0 data race；唯一 skip 是无 DSN 时的 `TestK2AuditDedicatedPostgres`，该用例已在上述专用 PG 门通过。读数见 `evidence/focused.jsonl`、`evidence/race/`。
- 九把撤修刀逐把独立复跑：每把 baseline rc0、mutant rc1、restore rc0，mutant log 均命中对应 Go 测试业务断言，不是编译失败。selector、Meta、片段、cursor binding、generation、审计失败关闭、拒绝审计、统一错误、Ingest 共九刀；读数 `evidence/mutations/RESULT.json`，各 mutant 原始输出同目录。
- 本席另写的 audit-writer failure 刀：baseline 0 / mutant 1 / restore 0，变异红在“closed audit writer returned query body”；原始测试和输出见 `evidence/audit-writer-knife/`。
- Source/query 探针：rc1，失败信息为 `fetch refs lack distinct originating query binding: query fields "" / ""`，见 `evidence/fetch-query-binding/probe.log`。这是产品绑定缺口的复现，不是被审作者撤修刀之一。
- 对被审报告入口 `VERIFY.py` 独立复跑：`VERIFY_OK source_files=9 evidence_sha=all scope=additions_only`。它证明原交件哈希和文件范围，但不替代上述语义复核。

所有门均在最终被审提交上执行。专用 PG 使用本机临时实例和非生产 DSN；未访问生产数据库、外部身份服务或真实知识库。

## 交付坐标

复核分支：`review/togpt60lunazzc/kb-poc-k2-review-20261129`。本报告及独立证据仅新增于该复核分支；被审分支保持不变。

## 派单更正后重判

依据 2026-11-29T07:28:37Z 的派单更正，原派单第 2 项超出了已批准的 K2 判据。重判采用开工件 `docs/design/KB-POC-KICKOFF-20261126.md` 第 84 行：旧引用在撤权/换主体/策略/代际变化时拒绝，cursor 绑定查询；不要求 Source/fetch 引用绑定发现它的查询。上文原 FAIL 结论和 `evidence/fetch-query-binding/` 原探针、原始 rc/log 保持原样，留作派单措辞错误下的历史记录。

**更正后结论：PASS。**

| 原判据 | 重判与证据 |
|---|---|
| cursor 绑定查询摘要及其余身份/授权域 | `provider.go` 在 cursor seal 中写入 `Query: qhash`（约第 501 行），`QueryPage` 解封后比较 `s.Query != qhash` 并拒绝（约第 435 行）。`TestK2CursorBindsQueryPrincipalScopePolicy` 以同一主体换查询复用旧 cursor 验证拒绝，也覆盖换主体、篡改 cursor、策略 revision 与另一企业绑定。Source reference 不带查询本身不影响 cursor 契约。 |
| fetch 引用在撤权/换主体时失效 | 既有 `TestK2FetchReauthorizesAndRevocation` 分别以 beta 主体和 revoked alpha 引用 Fetch；均统一拒绝，且 revoked fetch 正文为空。 |
| fetch 引用在企业、scope、policy version、revision、generation 变化时失效 | 为补齐直接读数，新增 reviewer-only 最小 probe `evidence/fetch-binding-recheck/probe_test.go`，经 Go overlay 将 probe 临时并入 `provider_test.go` 运行，不改产品文件。7 个 subtest 先验证旧引用可正常 Fetch，再分别改变授权企业、Provider scope、policy version、policy revision 或 generation，或撤权/换主体，然后 Fetch；7/7 返回 `ErrHidden` 且正文为空，rc=0。复跑入口、完整原始输出及 rc 为 `evidence/fetch-binding-recheck/run_probe.py`、`probe.log`、`probe.rc`。generation 另由既有 `TestK2GenerationChangeRejectsOldCatalogAndReferences` 覆盖。 |
| Source/fetch 引用是否绑定首次发现它的 query | **观察项，不阻断。** 原 `TestReviewFetchReferenceBindsOriginatingQuery` 及其红读数原样保留，只说明两个查询可能拿到可复用的同一 Source 引用，且其 token 不记 query。经派单更正，该行为不是 K2 判据；引用在授权域和代际变化后仍被拒绝。 |

其余第 1、3～6 项沿用本报告原复核读数；没有重跑 build、OpenSpec、PG、race 或九刀。此次只运行上述 fetch 引用最小探针。原产品分支及被审 tip 未改。
