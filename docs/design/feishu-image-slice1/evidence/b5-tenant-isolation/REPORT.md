# B5 租户隔离裁定 A（附条件）实施 ＋ 全门根因修复批

- 裁定来源：组长 opus50tc2k 2026-12-04T06:1xZ 信（S-FEISHU-IMAGE-SLICE1 租户隔离闸裁定 A 附条件；本席回执 request_id 535a074b54584d3cac867133f400d692）。
- 分支：qwen38mvb4/feishu-image-slice1-20261203（基 main 1d5941bc）；本批自 B4 tip 55b170d0 追加。
- 期限：2026-12-05T06:00Z。

## 一、裁定符合性（乙组四项 × 两域）

- 闸脚本零改动、零豁免、零空标记：scripts/tenant-isolation-gate.sh 与 specs/tools/tenant-schema 未动（git diff 可核）。
- fileservice 域四标记：internal/fileservice/feishu_media_yizu_test.go（TestYizuFeishuMediaPEPBeforeResolve／DenyNotEmptySet／ExistenceIndistinguishable／MinimalDenyAudit），查询 spy 经隔离 sqlite 驱动包装计数。
- identity 域四标记：internal/m8/feishu_inbound_image_yizu_test.go（TestYizuFeishuImageProofPEPBeforeResolve／DenyNotEmptySet／ExistenceIndistinguishable／MinimalDenyAudit），绑定 spy 包装 *identity.PGStore 七个绑定方法；测试落 m8、标记域按闸口径记 identity。
- 逐项「原判据／适配判据／理由／对应测试名」见 SLICE-PLAN.md 第 8 节（8.1 fileservice、8.2 identity、8.3 刀）。
- MINIMAL_DENY_AUDIT 不豁免：产品最小加性拒绝记录——fileservice MediaDenyAudit{At,Domain,Reason}＋OnDeny 钩子＋denyAudit（默认结构化日志），拒绝点 service_auth／bad_request／tenant_or_missing／expired；identity FeishuImageOnDeny＋feishuImageDenyAudit（domain=identity，reason=feishu_image_proof）。记录只含时刻／域／原因码，不含 image_key／file_id／资源 id 明文／正文。无新迁移；响应字节不变（负测钉住）。
- 八刀撤修：run-knives-b5.py，每刀撤对应实现红在本条业务断言、恢复即绿；读数 knives.log（ALL_KNIVES_OK）。K-ID-PEP 红在 PROOF_PEP_BINDING_CALLS_BEFORE_GATE 1 want0（bad-proof 夹具用 64 位十六进制错摘要，确保红在 spy 断言而非绑定校验错）。
- tenant-isolation-gate rc0（四域 extseat／fileservice／identity／store 各四标记齐）：tenant-isolation-gate.log。

## 二、全门首跑暴露的四处根因与修复（本批新增，超出裁定最小加性范围，单列供复核）

B2/B3/B4 交付时完整 run-build-tests 被租户隔离闸阻断（闸红即停，未到 helper 门）；本批闸绿后首次全门实跑（run-build-tests-before-fix.log）：双 profile 各 Ran 1522，claude failures=12 errors=16、codex failures=13 errors=16。逐一定位为四处独立根因（根因 1～3 由 helper 全门暴露；根因 4 由 Go m8 PG strict 整包暴露——pgstrict-m8-r2.log 仅红 TestFeishuImageSlice1HappyPathOnceAndReplaySilent），全部修复并各配撤修刀（根因 1～3：run-knives-b3fix.py／knives-b3fix.log；根因 4：run-knives-b5wire.py／knives-b5wire.log；均 ALL_KNIVES_OK）：

### 根因 1：B2/B3 新增热路径无条件属性访问 vs 部分构造夹具
- 现象：test_ack_outbox（object.__new__(SessionHelper)）、test_connection_claim_cancellation（AST 抽取 delivery_worker_loop 在 SimpleNamespace 上 exec）、test_connection_receive_quiescence、test_ipc_socket_path_isolation、test_task_blocker 等级联 AttributeError／TimeoutError。
- 修复（产品，行为保持）：三处 getattr 容忍——worker 循环 drain 调用点（方法缺失即跳过，覆盖 AST/SimpleNamespace 夹具）、drain 方法内队列 getattr（覆盖 object.__new__ 夹具）、recv_loop 媒体客户端 getattr、_run_once 任务表 cleanup-loop 按 feishu_media_cache 存在与否条件化（与 default_rules 同款范式）。完全构造的真实 helper 行为逐字节不变（队列存在时照常 drain／handle_response／cleanup）。
- 刀：K-FIX-DRAIN（红在 claim 夹具 assertTrue False 业务断言）、K-FIX-RECV、K-FIX-CLEANUP。

### 根因 2：B3 换图拒绝宽于规格契约（真实产品缺陷）
- 规格原文（SLICE-PLAN B3 行）：「同 delivery 换图拒绝」。B3 实现却对任意逻辑摘要不等都拒（含纯文本红投），导致：①基线 test_driver_interrupt 两格（账本幂等命中，夹具存占位摘要）红；②更重的真实缺陷——媒体尝试失败（failed 行、未起 turn）后，诚实占位文本重投会被 media_swap_rejected 误拒，占位永远到不了模型。
- 修复（产品）：拒绝收窄为「入站带媒体且摘要不等」（claudeDriver／codexDriver 各一行）。文本→图升级仍拒、图→换图仍拒（既有契约测试不变）；纯文本幂等命中恢复基线语义；失败媒体→占位文本重投放行。logical_body_hash 纯文本本就与历史 sha256(body) 逐字节一致，升级兼容不受影响。
- 回归：每驱动 +2 格（text_then_media_upgrade_refused；failed_media_attempt_then_placeholder_text_redelivery_proceeds，claude 侧另钉占位帧内容）。
- 刀：K-FIX-SWAP-CODEX／K-FIX-SWAP-CLAUDE（红在 assertNotIn media_swap_rejected 业务断言）。

### 根因 3：基线夹具补丁泄漏（非本片引入；根修一行）
- 现象：本片 fullchain 7 格在全门上下文红（turn/start params not captured），单文件绿。ALERT：codex app-server daemon start failed … can't open file '<td>/app-server'。
- 定因（二分证据 bisect-*.log）：test_driver_failure_faces.HubDeliveryPathTest._mk 借 DriverFailureFacesTest() 作 rig，addCleanup 注册在 rig 上而 rig 不是被运行的 TestCase ⇒ cleanup 永不执行 ⇒ StdioJsonRpc.__init__ 的 faces 假前缀补丁永久泄漏给后续所有模块。本片 fullchain 的 mk_adapter 捕获「orig」时拿到泄漏补丁 → 起 faces 已删除临时目录的假件 → 首启失败 → adapter 恢复替换驱动（默认 daemon_ws）→ app-server ENOENT。test_sub_agent_helper 既有注释（"Stock failure-face fixtures can leave a patched constructor"）佐证该泄漏早被知晓并以子进程绕行。
- 修复（基线夹具，一行）：_mk 内 self.addCleanup(rig.doCleanups)，把 rig 的 cleanup 挂到被运行的测试上。faces 自身各格断言不变、全绿。
- 刀：K-FIX-RIG（撤该行 → faces+fullchain 红在 wait_params 业务断言；恢复绿）。
- 🔴 复核面：test_driver_failure_faces.py 为基线文件（本批前零改动），此一行根修请独立复核方认可。

### 根因 4：B2 wire 描述符泄露 manifest 身份字段（真实产品缺陷）＋ B1 夹具能力位缺口
- 现象：m8 整包 PG strict 首跑 TestFeishuImageSlice1HappyPathOnceAndReplaySilent 红（IMAGE_PLACEHOLDER_NOT_ROUTED）；隔离复跑仍红＝确定性。B4 tip 工作树对照同红 ⇒ 非 B5 引入。
- 定因一（夹具缺口）：imgFixture 手工能力位只设 deliveryACKV1／helperReady，未设 feishuImageInputV1；B2 加入协商判定后该夹具模拟的席位被视为未协商 ⇒ 占位「尚不支持图片」。修：夹具补 client.feishuImageInputV1=true（与既有手工能力位同范式；transport 测试本就直设该位）。
- 定因二（产品泄露）：能力位补齐后下一断言红 IMAGE_RESOURCE_KEY_OR_FILE_ID_LEAKED_TO_ENVELOPE。B2 的 attachFeishuMediaDescriptor 把整份 manifest_json 放进信封 meta，而冻结设计的 Manifest 规范 JSON 含 image_key／message_id／sender／tenant 等身份字段（规格 FIS-002 要求持久 manifest 绑定身份——持久层正确）⇒ wire 泄露资源键给 helper 信封，违反 B1 泄露断言与首片隐私契约。前批「相关 PG strict」的 -run 未覆盖本格（验证缺口，如实登记）。
- 修复（产品，最小，两处）：①wire 描述符不再携带 manifest_json（持久绑定与 chunk 再鉴权仍用完整 manifest 规范字节及其摘要，规格 FIS-002 不变）；manifest_sha 作为不透明 64hex 继续随描述符下发供 chunk 绑定；helper 侧 manifest_json 改为可选——存在则照验 sha256(manifest_json)==manifest_sha（B2 假 Hub 测试不变），不存在则跳过内容核验，asset_sha 对下载字节的完整性核验与逐 chunk 活目标再鉴权一律不放宽。②wire asset_id 由 FileID（私有仓储存储柄）改为 asset_sha（内容摘要，本就在 wire 上供完整性核）：helper 从不直连 fileservice（Hub 代理分片），FileID 上 wire 属纯多余暴露；chunk  handler 绑定核同步改 binding.AssetSHA!=assetID，transport 测试 chunkRequest 参数同步（业务断言不变）。helper 测试夹具本就假设 asset_id=sha，Go 侧至此对齐。B1 泄露断言原样保留、零放宽。
- 回归：Go 侧 HappyPath 增钉「描述符 meta 不含 manifest_json」（IMAGE_MANIFEST_JSON_LEAKED_TO_ENVELOPE）；helper 侧 +2 格（无 manifest_json 可取图；无 manifest_json 时字节完整性仍强制）。
- 刀：K-FIX-CAP（撤能力位→红在 IMAGE_PLACEHOLDER_NOT_ROUTED）、K-FIX-WIRE（manifest_json 放回 wire→红在 IMAGE_RESOURCE_KEY_OR_FILE_ID_LEAKED_TO_ENVELOPE）、K-FIX-ASSETID（asset_id 改回 FileID→红在同断言）、K-FIX-OPT（helper 恢复无条件核验→红在无 manifest_json 取图格）；run-knives-b5wire.py，读数 knives-b5wire.log：四刀 red_rc=1／sig_present=True／green_rc=0，ALL_KNIVES_OK rc0。运行器恢复机制为字节快照（编辑前读原文字节、红跑后写回），不用 git checkout，确保不抹未提交修复。
- 🔴 复核面：internal/m8/feishu_media_transport.go／feishu_inbound_image.go（wire 字段删除）、tools/sessionhelper/sessionhelper/feishu_media.py（可选核验）为本片自有产品代码修复；持久 manifest 格式与绑定表零改动、无迁移。

## 三、门读数（官方 Go 1.22.2；剥继承 SH_／DW_／DINGWEI_；隔离 HOME；短 TMPDIR；-p 1）

- run-build-tests 完整门（B4 口径·终跑·权威读数，run-build-tests-final.log）：三质量闸 rc0；HELPER_INVENTORY_OK files=112；claude profile rc0（Ran 1528 in 841.134s 全绿＋supervise_connection_loops 12 例 OK；actual=expected=1540，groups［1528,12］）；codex profile rc1 failures=1＝唯一红格 test_guide_staging.GuideRealAdapterBoundaryTest.test_claude_stream_json_user_frame_boundary_counts_zero_one_two（预存，第四节；基线 main 同格同根因 get_by_envelope 红）。四计时格（dispatch_lifecycle／default_rules_client／update_release_core／project_context）本轮双 profile 全绿、无 errors。🔴 run-build-tests.sh set -e 于 helper 门 codex 红即停 ⇒ python27／shell2 阶段在整门内未达（与基线 main 同口径：基线亦 codex guide_staging 预存红、整门 rc1）；为给完整图景，python27／shell2 已另跑（python27-shell2-final.log，读数见下）。计数 1526→1528 系本批 c6e8ca23d 新增 2 条 helper 负测（test_wire_descriptor_without_manifest_json／test_asset_integrity_still_enforced_without_manifest_json）。
- run-build-tests 完整门（修复后首跑，run-build-tests.log，历史·间歇见证）：三质量闸全过；files=112；claude Ran 1526 failures=1（dispatch_lifecycle 一格，见第四节）＋12 OK；codex Ran 1526 failures=2 errors=2（guide_staging 预存格＋三格负载间歇，见第四节）＋12 OK。级联 ERROR（修复前 16／profile）与 fullchain／driver_interrupt／claim 红全部清零。
- run-build-tests 完整门（切片第二跑，run-build-tests-rerun.log，历史·间歇见证）：三质量闸全过；claude Ran 1526 failures=1（仅 update_release_core hung-candidate 一格，首跑该格在 codex 红、claude 绿——跨 profile 漂移）；codex Ran 1526 failures=1（仅 guide_staging 预存格）；双 profile 12 例组 OK。首跑的 dispatch_lifecycle／default_rules_client／project_context 三格二跑全绿。终跑（run-build-tests-final.log）四计时格双 profile 全绿，印证其间歇性。
- 基线全门对照（main 1d5941bc 干净工作树，baseline-full-gate.log）：HELPER_INVENTORY_OK files=109；claude rc0 全绿；codex failures=1 ＝ 同一 guide_staging 预存格（Ran 1473 in 801.738s）。其余四格基线全门绿。
- Go PG strict 整包（含新 YIZU 负测在包上下文：identity 域 4 条在 m8、fileservice 域 4 条在 fileservice）：m8 ok 1434.968s rc0（pgstrict-m8-r3.log；前次 pgstrict-m8-r2.log 仅红 HappyPath＝根因4，修后整包绿）；fileservice ok 18.951s rc0（pgstrict-fileservice-r2.log）。identity 整包见第四节（R31 admin 预存 flake 簇）。
- 三质量闸终跑均 rc0：tenant-isolation-gate-final.log（四域 extseat／fileservice／identity／store 各四项乙组负测标记齐；存在性机器判、语义归乙域人审）；repo-boundary-final.log（建库 5·逃逸 1 持平未回升）；dependency-ratchet-final.log（依赖清单棘轮未回升）。openspec validate feishu-image-slice1 --strict：rc0「Change 'feishu-image-slice1' is valid」（OpenSpec 1.16.0，Node v22.23.1，OPENSPEC_TELEMETRY=0；CLI 经 npmmirror 重装至 /tmp/qw-openspec，原全局件已被磁盘清理移除）。
- B5 八刀：knives.log ALL_KNIVES_OK；B3 修复六刀：knives-b3fix.log ALL_KNIVES_OK；B5 根因4 四刀：knives-b5wire.log ALL_KNIVES_OK（字节快照恢复）。
- python27／shell2 阶段（整门内被 set -e 遮蔽，另跑补全）：首跑 python27-shell2-before-pinfix.log 暴露 deploy/test_build_entrypoints.py 的 helper-inventory 钉值 109 陈旧（本批合法 +3 feishu 套件→112，随 4df5f53ae 登记必须同步）；同步钉值 ce31771c4 后重跑 python27-shell2-final.log：PY27_RC=0（27 件）／SHELL2_RC=0（2 件），无失败。该钉值在正常整门与基线 main 均被 codex guide_staging 预存红 set -e 遮蔽，故此前未暴露。
- 修复前全门（定因证据，保留原样）：run-build-tests-before-fix.log。

## 四、预存／间歇项（不改写为绿）

- guide_staging codex profile「test_claude_stream_json_user_frame_boundary_counts_zero_one_two」：修复后全门仍红（timed out waiting for adapter boundary；日志同格 deliver raised '_DeliveryStore' object has no attribute 'get_by_envelope'）。**基线对照已实跑**：main 1d5941bc 干净工作树（/tmp/wt-b5-base）、同 venv、同隔离运行器、codex profile 单文件 ⇒ 同格同根因红（baseline-codex-guide-staging.log：Ran 25, failures=1, rc1；切片侧 isolated-codex-test_guide_staging.py.log 同格红）。判定：**预存缺陷，非本片引入**（本片未改 guide_staging／driver_adapter never_sent 探针／claudeDriver._DeliveryStore；git diff 可核）。即 r64a 复核登记、DEF-GUIDE 线在办的 get_by_envelope 缺口（O-DRC-BUDGET 同族），不在本单范围修。
- 其余四格（claude：dispatch_lifecycle.AdmissionDeadlineTest.test_prior_nonterminal_wait_is_aborted_before_replacement_dispatch；codex：default_rules_client no_cache、update_release_core hung-candidate marker、project_context scope=all）：切片树隔离单模块复跑全绿（isolated-*.log，rc0）；全门双 profile 并行负载下偶发。基线全门对照（baseline-full-gate.log）四格全绿；切片树隔离单模块复跑全绿（isolated-*.log rc0）；切片第二跑：dispatch_lifecycle／default_rules_client／project_context 全绿，update_release_core 改在 claude profile 红（codex 绿）——红格随负载漂移、非确定性。四格均为基线既有计时敏感用例（本片未改其代码路径；B3 对 dispatch 路径仅加非媒体命令下 no-op 的租约释放），判定负载间歇、非本片确定性回归。
- identity Go PG 整包：本批终跑 pgstrict-identity-r3.log ok 983.064s rc0（R31 admin 两格本轮通过）。🔴 照 wiring 批口径单列其间歇性、不改写为绿：前次 pgstrict-identity-r2.log 同包红 2 格（TestR31AdminAgentPGNodeProjectionFailureRollsBackAudit 17.48s／TestR31AdminAgentPGConcurrentRevokeListFirst 18.72s，均 context deadline exceeded，944.847s rc1）；隔离单跑（identity-flake-isolated.log）NodeProjectionFailureRollsBackAudit 仍红 17.75s、ConcurrentRevokeListFirst 绿 15.38s ⇒ 该簇为负载/时序敏感间歇 flake。归属判定：本片 internal/identity/admin_agents.go 与 admin_agents_tx_test.go 对 main 1d5941bc 零改动（git diff 可核），identity 仅新增 feishu_inbound_media.go/.sql/_test.go＋pgstore.go 4 行 ⇒ R31 admin 簇预存、非本片引入，不在本单范围修。

## 五、复核面与非目标

- 复核面（请独立复核方逐项认可）：①specs/gates/repo-packages.txt 允许清单 +1（internal/fileservice/feishu_media_yizu_test.go，仅 criterion-1，同 internal/store/tenant_deny_test.go 先例；40760f398）；②基线夹具一行根修 test_driver_failure_faces.py（ff54bbf33）；③产品行为修复 getattr 容忍＋swap 收窄（ff54bbf33，本片自有代码）；④产品 wire 身份泄漏修复＋helper 可选核验＋fixture 能力位（c6e8ca23d，本片自有代码，持久格式／绑定表零改动、无迁移）；⑤裁定授权最小加性拒绝记录产品钩子（b8242b2de，纯加性 0 删、无迁移、响应字节不变）；⑥deploy 契约测试 helper-inventory 钉值 109→112 同步（ce31771c4，仅钉值与注释，拒绝缺失文件／条目契约逻辑不变）。均在本片自有代码、基线夹具或 deploy 契约钉值，无迁移、无响应字节变化。
- 不并 main、不部署；版本位发布时统一分配；真飞书端到端验收待组长安排业主测试图；im:message:readonly／im:resource 已具备（9e98baf1）；PG 0125 已登记（下一可用 0126）；FS-SQLITE-feishu_private_media 已登记。
