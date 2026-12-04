# B3 驱动 typed 输入批（driver typed image input）

状态：候选，待独立复核。基线 main 1d5941bc；本批接在 B2 传输批 12a9890ce 之上。不并 main、不部署、不改 VERSION、不新开通凭据/scope。功能开关默认关不变。

## 交付物

helper（Python）：
- feishu_media.py：读租约（LEASE_TTL=1800s，acquire/release/lease_active/remaining_lifetime；cleanup 跳过在租资产）；resolve 返回 {asset_id,path,cache_root,media_type,sha256,manifest_sha,width,height}；版本化逻辑摘要 logical_body_hash（纯文本＝sha256(body) 不变；带图＝canonical v2 JSON {text_sha, parts:[{sha256,media_type,manifest_sha}]}）；失败闭集 MEDIA_FAILURE_REASONS=(fetch_failed,expired,unsupported,integrity)＋中文占位 MEDIA_FAILURE_PLACEHOLDERS；failure_placeholder 把成功宣称「随本条输入提供」正则替换为如实占位；临期守卫 NEAR_EXPIRY_GUARD=300s。
- unified_queue.py：QueuedCommand.media（env.meta.feishu_media）。
- driver_adapter.py：_prepare_media（解析→租约；失败→占位改写＋on_media_failure 回调）；_release_media_lease；控制命令守卫（带图绝不走控制通道，_deliver_command 与 _bounded_deliver.run 双处）；media 仅在 _which∈(codex,claude) 时以关键字传驱动；租约在 _finish_settled_command、_publish_terminal_failure、claude 早失败、_transport_unknown 四路释放。
- codexDriver.py：deliver(media=…)；逻辑摘要换图拒绝（media_swap_rejected，不开新 turn）；_local_image_inputs（realpath 限于 cache_root＋读时 SHA/尺寸复核→media_path_invalid/media_integrity_mismatch，failed 行先于 dispatch-pending 落账）；input=[context?, text, {type:localImage,path}…]；feishu_image_input_ok＝endpoint_mode∈(legacy,private)。
- claudeDriver.py：CLAUDE_FRAME_BUDGET=8MiB；_image_blocks（路径限于缓存、读时 SHA、png/jpeg、帧预算在任何 turn 状态之前核）；user 帧 content=[text, {type:image,source:{type:base64,media_type,data}}]；逻辑摘要换图拒绝。
- app.py：FEISHU_MEDIA_DISPATCH_WAIT=60s；accept_delivery 先建 future 再取流；worker 认领后 shielded 等取流（≤60s）；_resolve_feishu_media_for_dispatch（能力不支持→unsupported、缺资产→fetch_failed、SHA/manifest 不符→integrity、剩余寿命≤守卫→expired）；_report_feishu_media_failure 入队 feishu_media_failed meta 信封，worker 循环顶 _drain 发送；_build_adapter 接线 cache/resolver/回调。
- hub_meta.py：重生成（feishu_media_failed 入闭集；漂移闸 6/6 绿）。

Hub（Go）：
- internal/model/model.go：MetaTypeFeishuMediaFailed="feishu_media_failed" 入 hub-meta-types 闭集。
- internal/m8/hub.go：入站链在 handleFeishuMediaChunkRequest 后挂 handleFeishuMediaFailed。
- internal/m8/feishu_media_transport.go：handleFeishuMediaFailed——reason 闭集、manifest 不透明、须协商席、绑定 state=dispatched 且 delivery/manifest/asset 匹配、活投递目标 KeyID/SessionName 等于本连接、席位 active，才经 feishuImageNotice 告知发送者；notice id "feishu-image:"+binding.ID+":"+text 去重。

测试：tools/sessionhelper/tests/test_feishu_media_input.py（31 例：逻辑摘要/租约/codex typed/claude typed/适配器/派发解析/全链 fake CLI）。

## 门（官方 Go 1.22.2，PG strict，剥继承变量、隔离 HOME、短 TMPDIR、-p 1）

| 门 | 结果 |
|---|---|
| go build ./internal/... | rc0（go-build.log，go1.22.2） |
| m8 TestFeishuMedia PG strict（Chunk 4＋FailedNotice 3） | 7/7 ok rc0（m8-feishu-media-pgstrict.log，113.078s） |
| helper test_feishu_media_input | 31/31 OK（helper-test_feishu_media_input.log） |
| helper test_feishu_media（B2 回归） | 15/15 OK |
| helper test_hub_notice_no_inject（含漂移闸 6/6） | 13/13 OK |
| 真 CLI codex 驱动路径看图（产品适配器→产品驱动→真 app-server 0.174.0） | 3/3 精确命中＋负对照 NOIMAGE（codex-driver-result.json；attempt1 2/3 一次 0→O 模型误读如实保留 codex-driver-result-attempt1.json） |
| Claude 帧夹具＋组长代测 | ClaudeTypedInputTest 帧逐字节核 PASS；组长 2.1.234 代测 3/3＋NOIMAGE（LEAD-CLAUDE-PROXY-20261203.md 逐字转录）；本席无 Claude 登录态，未跑真 Claude 模型回合，如实报 |

环境说明：helper 用带 pexpect 的 venv（/tmp/qwen-defguide-venv）；系统 python3 缺 pexpect。run-build-tests 整门仍被 tenant-isolation-gate 阻断（B1 切片级待裁 finding，组长裁定前不自行改闸、不绕过）；完整门属 B4 范围。

## 撤修刀（红在业务断言，还原绿；run-knives-b3.py / knives.log）

| 刀 | 撤掉的守卫 | 必红业务断言 | 还原 |
|---|---|---|---|
| K6a | codexDriver turn input 追加 localImage（extend→pass，成功占位保留） | test_local_image_input_ordered_after_text＋test_full_chain_local_image_delivered：AssertionError 1 != 2（input 必须含图项） | ok rc0 |
| K6b | claudeDriver user 帧 content 追加 image blocks（帧只剩 text，成功占位保留） | test_image_block_ordered_after_text：AssertionError 1 != 2（帧必须含 base64 图块） | ok rc0 |
| K7 | codexDriver unknown（dispatch-pending）重领守卫（state!="failed"→not in ("failed","unknown")） | test_unknown_redelivery_never_second_turn：AssertionError 'processing' not found in ('failed','unknown')（不得开第二 turn） | ok rc0 |

注：本批 K7 与 B1 接线批的 K7 编号相同但不同批不同守卫（本批＝驱动 unknown 重领；B1＝入站派发接线）。

## 设计取舍（供复核）

- 逻辑摘要 v2 只影响带图投递；纯文本摘要与旧版逐字节一致（test_pure_text_digest_unchanged / test_pure_text_store_hash_unchanged），旧纯文本投递幂等不受影响。
- 读租约保护真实模型读取晚于清理：cleanup 跳过在租资产；租约随终态四路释放；terminal_timeout  watchdog 也释放（全链用例验证）。
- 临期（剩余≤300s）不开始新提交：改如实占位＋feishu_media_failed 告知发送者，绝不谎称已提供。
- 失败告知走闭集 reason＋Hub 侧绑定/活目标/active 重核，notice 按绑定＋文本去重；helper 不直接发飞书。
- 带图投递绝不路由控制命令（/compact 等）；控制守卫在适配器两处。
- Claude 帧预算 8MiB 在建 turn 状态之前核，超限拒且无帧、不留 active。

## 非目标/待外部

B4 全链路 fake-API 集成、全量浏览器双引擎、openspec strict、完整门 rc0。租户隔离闸裁定（组长）、飞书 scope 只读取证（prodops 9e98baf1 已证 im:message:readonly+im:resource 在）、版本位统一分配、真飞书端到端（组长安排业主测试图，开关默认关、验收只对指定席位开）仍待外部。各 Claude 席 CLI 版本验收时核（代测 2.1.234）。
