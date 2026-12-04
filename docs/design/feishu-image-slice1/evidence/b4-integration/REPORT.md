# B4 集成与交件批（full-chain integration + dual-engine browser）

状态：候选，待独立复核。基线 main 1d5941bc；本批接在 B3 驱动输入批 366769d6f 之上。不并 main、不部署、不改 VERSION。功能开关默认关不变。

## 交付物

- tools/sessionhelper/tests/test_feishu_image_fullchain.py（3 例跨阶段全链）：fake Hub WS 分片响应 → FeishuMediaClient.fetch → 私有缓存 → DriverAdapter（resolver 按 app.py 接线）→ 真 CodexProtocolDriver → fake app-server CLI localImage。
  - test_full_chain_fetch_cache_driver_local_image：多片（128×128 噪声 PNG >16KiB，4 片）offset 连续、tombstone、turn input [text, localImage] 路径＝缓存资产 realpath、终态释放读租约。
  - test_full_chain_replay_never_second_fetch_or_turn：重放取流被墓碑拒（delivery_tombstoned）、重复信封不开第二 turn。
  - test_full_chain_tampered_chunk_refused_honest_placeholder：篡改 manifest_sha → chunk_binding_mismatch、缓存无资产 → 派发解析 fetch_failed → 如实占位（无「随本条输入提供」）＋告知 (did, fetch_failed)。

## 全链场景对照（计划 B4 四场景）

| 场景 | 覆盖 |
|---|---|
| 事件重放只一次 | Go TestFeishuImageSlice1HappyPathOnceAndReplaySilent（B1）＋本批 helper replay 用例 |
| unknown 不重投 | B3 test_unknown_redelivery_never_second_turn＋test_full_chain_redelivery_no_second_turn |
| 过期占位 | B3 test_full_chain_near_expiry_honest_placeholder（临期 300s） |
| 撤权拒读拒投 | Go TestFeishuMediaChunkRevokedTargetRefused/ForeignBindingRefused（B2）＋本批 tampered chunk 拒读→如实占位 |

## 门（官方 Go 1.22.2，PG strict，剥继承变量、隔离 HOME、短 TMPDIR、-p 1）

| 门 | 结果 |
|---|---|
| go build ./internal/... | rc0（go-build.log） |
| m8 TestFeishuMedia PG strict（Chunk 4＋FailedNotice 3） | 7/7 rc0（m8-feishu-media-pgstrict.log） |
| helper test_feishu_image_fullchain（本批新） | 3/3 OK（helper-fullchain.log） |
| helper test_feishu_media_input（B3 回归） | 31/31 OK |
| helper test_feishu_media（B2 回归） | 15/15 OK |
| helper test_hub_notice_no_inject（含漂移闸 6/6） | 13/13 OK |
| 全量浏览器 runner 双引擎（92 套件腿） | 业务全绿；2 WebKit TLS 环境腿＋2 缓存假红（重跑绿），见下节 |
| openspec validate feishu-image-slice1 --strict | rc0（openspec-slice1.log） |
| scripts/tenant-isolation-gate.sh | rc1（tenant-isolation-gate.log）——切片级待裁，见下 |

## 全量浏览器 runner 读数与归类（首片无 Console 改动，跑既有套件证不回归）

全量 runner（tools/run-browser-regressions.py，92 套件腿，Chromium＋WebKit）aggregate_rc=3。逐项归类（browser-full.log／browser-receipt.json）：

- 88 腿 rc0。
- console_feishu_contacts_panel 全量跑 rc1：**业务两引擎全 PASS**（FEISHU_CONTACTS_PANEL_BROWSER_PASS engines=2），rc1 仅因收尾 rimraf 隔离 TMPDIR 下只读 Go mod 缓存目录 EACCES。本批以正确 GOMODCACHE/GOPATH（真实已填充缓存）重跑 **rc0**（rerun-contacts-panel.log）。
- mcp_zero_consent 全量跑 rc1：隔离 Hub 构建失败——全量跑用隔离 HOME 且未设 GOMODCACHE，`go env GOMODCACHE` 落到空缓存＋GOPROXY=off ⇒ 构建失败。重跑设真实缓存 **rc0**（rerun-mcp-zero-consent.log）。
- console_view_startup：Chromium **rc0**（4/4 CSG_PASS）；WebKit rc1＝4 场景全为 `page.goto: TLS support is not available`（本机 WebKit 构建无 TLS 支持，环境限制，非产品回归；rerun-view-startup-webkit.log）。
- renderer_idle_stream_http2：Chromium rc0；WebKit **rc3**（ENVIRONMENT_UNAVAILABLE，同 TLS 根因）。

结论：全部业务断言绿；唯一未跑绿的是 2 条依赖 HTTPS/TLS 导航的 WebKit 腿（本机 WebKit 无 TLS，环境限制，与切片无关，Chromium 对应腿均绿）。2 条全量跑假红（contacts_panel 收尾 EACCES、mcp_zero_consent 空缓存）已以正确 Go 缓存重跑证绿。归类汇总 rerun3.summary。本切片不改 Console/View 前端，上述套件为不回归见证。

环境注：全量 runner 须显式 GOMODCACHE/GOPATH 指向真实已填充缓存（隔离 HOME 下默认空缓存会让构建 Go Hub 的套件假红）；本批重跑已据此修正。

## 完整门与四件（阻断，待组长裁定）

run-build-tests.sh 第三道质量闸 tenant-isolation-gate rc1（fileservice／identity 两领域乙组四项负测标记缺），set -e 即停 ⇒ run-build-tests 整门与 build.sh 四件当前被阻断。成因与二选一建议见 evidence/wiring/TENANT-ISOLATION-GATE-FINDING.md（承办倾向 A：服务认证＋租户过滤查询＋Hub 证明门隔离模型，由乙域门方人审四项语义后补真实负测；不自行改闸、不植假标记）。组长裁定前本批不跑 build.sh 四件、不宣称完整门 rc0。SOURCE/四件按组长届时指示。

## 非目标/待外部

租户隔离闸裁定（组长／乙域）、飞书 scope 只读取证（prodops 9e98baf1 已证在）、版本位统一分配、真飞书端到端（组长安排业主测试图，开关默认关、验收只对指定席位开）、各 Claude 席 CLI 版本验收时核。
