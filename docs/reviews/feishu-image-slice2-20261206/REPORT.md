# S-FEISHU-IMAGE-SLICE2 实现交件报告（飞书 post 富文本入站：文字＋多图）

日期：2026-12-06（UTC）。承办：qwen38mvb4.zzc。派单：S-FEISHU-IMAGE-SLICE2（业主 ㊿-补267「做第二片」；设计核收 1a5cff770，D-1～D-13 全部按推荐裁定）。归 r74；不并 main、不部署、不改 VERSION（版本位组长分配）。实现期限 2026-12-13T18:00Z；k31 设计复核期限 2026-12-10T12:00Z，意见到后按意见调整（本交件为意见前实现）。

🔴 R2 更新（2026-12-07）：设计复核 FAIL（k31t2075/review-feishu-image-slice2-design-20261206 tip af9b6766）三项 F-FIS2-01/02/03 全部采纳并已实现，**§15 为 R2 权威口径**（R2 产品 SOURCE 77e0c2ed1；设计 R2 件 d133c1027，DESIGN.md §18）。§0～§14 保留为 B1～B5 历史交件记录；与 §15 冲突处以 §15 为准。

## 0. 锚

- 分支：qwen38mvb4/feishu-image-slice2-20261206；基 main 84e9181168d7db92a21eca2fdf4b994210ba312d（r72 结项后，含首片）。
- 产品 SOURCE：cd6b898b5（B4 5e681f4cb＋门红修正 cd6b898b5）。其后提交仅两笔测试钉值加性并入（111311b48 cmd/workpulse migrate_refuse、6fee9f392 m8 claim_client，各 1 个测试文件，§10.1b/§10.1e）与 docs/openspec/evidence；产品树对 SOURCE 零差（git diff cd6b898b5..交件tip --stat 仅上述两测试文件与 docs/openspec，可核）。
- 设计件：qwen38mvb4/feishu-image-slice2-design-20261206 tip 1a5cff770（docs/design/feishu-image-slice2-20261206/DESIGN.md）。
- openspec change：openspec/changes/feishu-image-slice2（Requirement 先行，FIS2-001～008；提交 3d86769ed）。
- 迁移：PG 0127_feishu_inbound_post.sql（组长已登记；0124 联系人 B、0125 首片、0126 lite 已占）。fileservice 零改动、无新 SQLite 迁移。
- 开关：DW_FEISHU_INBOUND_POST_ENABLED 默认关，须首片 DW_FEISHU_INBOUND_IMAGE_ENABLED 同开（D-7）。
- 真飞书端到端不在本交件内：组长安排业主验收（开关默认关，验收只对指定席位开）。

批次提交链（只追加）：

| 批 | commit | 内容 |
|---|---|---|
| openspec | 3d86769ed | FIS2-001～008 Requirements＋proposal/design/context/tasks（D-1～D-13 已批口径） |
| B1 | a79c25ad7 | internal/inboundpost 解析核心＋单测（FIS2-001） |
| B2 | 742c87f5e | 绑定 kind/text_content/parts_json＋PG 0127＋manifest v2 canonical＋钉值 30/29（FIS2-003） |
| B3 | 53c98bcf5 | Hub post 编排＋选择器全角归一＋纯文字 post＋控制命令拒绝＋开关接线＋测试（FIS2-004～006） |
| B4 | 5e681f4cb | helper v2（capability/resolver/占位/帧预算/合并上报）＋21 单测＋inventory 119（FIS2-007） |
| docs | 42d85c1fc | B4 实现决策＋r74 发布说明（D-1 行为增量） |
| evidence | 55396b25c、a0980f1ab、99b409d1a、ba542fd8c | 16 刀红绿日志＋b3 轮次＋多图实测＋content_v2 官方出处 |
| fix | cd6b898b5 | 门红修正：0127 注释分号破坏 identitytest.splitSQL（§10.1）；DDL 零改动＋约定守护测试 |
| test-pin | 111311b48、6fee9f392 | 两处全账本固定钉值加性并入 0127（28→29；§10.1b/§10.1e），仅测试文件 |
| gates | （本提交） | 全门原始日志＋零暴露/PG 升级探针＋REPORT＋SHA256SUMS |

## 1. B1 post 解析核心（internal/inboundpost，FIS2-001）

- 输入形状：扁平 {title,content} 与 locale 包装 {zh_cn:{…},en_us:{…}}；content_v2 存在则优先（顶层兄弟段落数组），否则回落 content（D-5 口径之解析面；官方出处见 §8）。
- locale 选择进摘要（FeishuPostPreferredLocale）；标签白名单按原顺序渲染（D-12 渲染表：text/md/a/at/img/media/emotion/code_block/hr/未知）；md 按原文文本渲染，不执行任何标记语义。
- 限额（D-10）：raw≤128KiB、抽取文本≤32KiB、4 图位置、累计 10MiB；单图沿首片校验（PNG/JPEG、5MiB、≥10px）。
- 有界拒绝不截断：超限/未知标签整条安全拒绝，不做部分截断投喂。
- 单测：internal/inboundpost/post_test.go（顺序保真、locale、content_v2 优先、白名单、限额拒绝）。

## 2. B2 绑定扩展＋迁移 0127＋manifest v2（FIS2-003）

- 0127 纯加性三列：kind text NOT NULL DEFAULT 'image'、text_content text NOT NULL DEFAULT ''、parts_json text NOT NULL DEFAULT ''。无新表、无索引改动；既有行默认值保持字节语义。post 每消息一行（image_key 空串复用既有 (bot_channel_id,message_id,image_key) 唯一索引）。
- internal/identity/feishu_inbound_post.sql 为 go:embed PG schema 片段，与迁移 0127 同字节（非 SQLite 迁移）；PGSchemaSQL 加性拼接。
- parts_json 两阶段：受理骨架（position/image_key/status:pending）→ Complete 一次性不可变终态；中途进度不落库，崩溃恢复整条重取。
- manifest v2 canonical：{v:2,bot_channel_id,app_id,tenant,sender_open_id,message_id,event_id:"",content_sha,text_sha,source,locale,parts:[…]}；序列化沿首片（SetEscapeHTML(false)、声明序、去尾换行）；text_sha 对不含图片占位的纯抽取文本。单测钉字节（TestManifestV2CanonicalBytesPinned）。
- 钉值同步：migrate ledger 30／Hub 29（consent/domains/extconsole/ledger/migrate 测试）；migrate 包 PG strict rc0（两轮钉值修正红日志保留 evidence/b2/migrate-rerun*.log）。
- 分块逐片授权（FIS2-006）：kind=post 时 manifest_sha==binding.ManifestSHA(v2)、asset_id∈stored parts、按 part file_id 取字节；跨 part/租户/代际负测＋刀 k07。

## 3. B3 Hub post 编排（FIS2-004～006）

- 钩子分流：feishu_inbound_image.go:167 在首片钩子内、开关开且 LooksLikePost 时进 post 路径；回复通道 post 透传（四 text 硬门不动，刀 k11）；开关关零行为变化（刀 k12）。
- 主流程：受理（身份证明门 feishuImageProof，刀 k08）→ 异步逐 part 下载（位置≤4、累计≤10MiB、同 key 共用下载与字节缓存，刀 k13）→ 一次不可变发布 → 一次派发（文字＋成功图占位＋失败占位）。
- 部分失败（D-3/D-4）：超限/失败位置记 failed 占位；有文字即派发；纯图全失败 terminal failed＋合并通知（TestFeishuPostAllImagesFailedNoText）。占位文案：成功「[飞书图片N，PNG|JPEG，W×H，随本条输入提供]」、失败「[飞书图片N未提供：…]」。
- 选择器（D-1/D-2）：parseSelector 单点归一首个非空白全角井号（U+FF03→半角）；只在抽取全文（含 title 首行）开头识别；sessionName 内全角井号同拒；纯文字与 post 同规、同一授权与补全。行为增量入发布说明（§12）。
- 纯文字 post（D-6）：同步改写 msg.Content 重入 Dispatch，无绑定；重放由 text 路径 msg.ID 去重兜住（四层幂等点见 §9.5；刀 k16）。
- 控制命令 post（D-13）：feishu_inbound_post.go:151 feishuPostIsControlCommand 复用派发链同款纯解析函数（parseNewPlatformCommand/parseConsoleLoginCommand/parseSyncCommand/parseApplyKeyCommand/parseTerminalInputCommand/parseViewUnlockV2Command/parseMirrorCommand）＋roster 精确词＋secOps 提及＋ListSystemRoutes 关键词＋l1_command_ 规则，零下载零执行；会话选择器不属命令；聚合周报类上下文关键词不入探针（来源校验与纯文字同链同身份）。
- 群聊 post 明确拒绝（D-11）。
- 重放矩阵（FIS2-008）：绑定 first-wins（ON CONFLICT DO NOTHING，刀 k15）；dispatched 重放静默（刀 k06）；换内容重放忽略（TestFeishuPostReplaySwappedContentFirstWins）。
- 合并通知：handleFeishuMediaFailed 对 kind=post 且 parts 明细合法（位次∈stored parts、reason 闭集、无重复）发 feishuPostConsolidatedNotice（第N张＋原因）；明细非法回落通用通知；通知身份绑定派生、重复不重发。
- 轮次证据：evidence/b3/post-round3.log（最终绿，ok 118.410s）；post-tests.log／post-round2.log 为开发期红轮原样保留（round1：happy-path/v1 占位实现中；round2：合并通知未实现 POST_FAILED_NOT_CONSOLIDATED），非交件红。

## 4. B4 helper v2（FIS2-005/007）

- 能力 feishu_image_input_v2（driver mode）：post 统一要求 v2（含单图 post，D-5）；单图消息仍 v1。v1 席位收 post：文字保留＋不支持占位（刀 k09/k10）。
- descriptor v2：env.Meta.feishu_media={"v":2,"manifest_sha":…,"parts":[{position,asset_id,asset_sha,media_type,width,height,size,expires_at}]}；logical_body_hash v2 零改动。
- resolver v2：逐 part cache.resolve＋sha/manifest_sha 核＋临期守卫；返回（有序 records, [(position,reason)]）；失败闭集 integrity/fetch_failed/expired/unsupported/frame_budget。
- 取流：FeishuMediaClient.fetch_parts 逐 stored part 复用 v1 分块核（_fetch_asset），整条消息一次 tombstone（记录 asset_ids 列表）；v1 fetch 与 tombstone 字节语义不变；part 失败不中断其余。
- 占位泛化：_SUCCESS_PLACEHOLDER 正则任意位置序号；failure_placeholder_at 只改写指定位次；v1 failure_placeholder 字节不变。
- 帧预算前缀拟合（adapter _fit_media_frame_prefix）：保守估算＝64＋6×正文 UTF-8 字节＋每块 128＋4×ceil(size/3)；按位置顺序装入前缀，首个装不下者及其后全部记 frame_budget；驱动提交时仍精确预算核（防御纵深，绝不拆轮）。claudeDriver feishu_frame_budget=CLAUDE_FRAME_BUDGET=8388608（实测入证据）；codex localImage 走文件路径无此约束。
- 合并上报：envelope feishu_media_failed 增 parts 明细（闭集 reason，不含 image_key/file_id/字节）；Hub 侧闭集同步加性扩展。
- 21 个 post-v2 单测；helper inventory 119／entrypoints 钉值 119（FIS2-007 安全拒绝矩阵与零暴露）。

## 5. D-1～D-13 裁定实现对照

| 裁定 | 实现落点 | 验证 |
|---|---|---|
| D-1 甲 全角归一单点 | hub.go normalizeLeadingFullWidthHash→parseSelector | 刀 k02/k03；TestParseSelectorFullWidth、TestFeishuPostFullWidthSelectorRoutes |
| D-2 全文开头（含 title） | inboundpost 抽取全文＋选择器位置口径 | TestParseSelectorFullWidth（MIDTEXT_FULLWIDTH_SELECTOR／FULLWIDTH_IN_NAME_ACCEPTED 负例） |
| D-3 部分失败占位 | feishuPostFailedPlaceholder | 刀 k05 |
| D-4 文字＋占位仍派发 | post 派发条件（有文字即投） | TestFeishuPostPartialDownloadFailureKeepsText |
| D-5 统一 v2 | transport negotiatedV2 门槛 | 刀 k09/k10 |
| D-6 纯文字 post | msg.Content 改写重入 Dispatch | 刀 k16；TestFeishuPostTextOnlyNoBinding |
| D-7 独立开关默认关 | DW_FEISHU_INBOUND_POST_ENABLED（须首片开关同开） | 刀 k12；零暴露探针（§10） |
| D-8 0127 加性三列 | migrations/0127＋identity embed 同字节 | migrate PG strict rc0；PG 升级探针（§10） |
| D-9 私有链路 | 沿首片分块授权，无公共 URL | 刀 k07；跨 part/租户/代际负测 |
| D-10 限额 | 128KiB/32KiB/4 位置/10MiB/单图 5MiB | 刀 k04；TestFeishuPostOverCapPartial |
| D-11 群聊排除 | post 群聊明确拒绝 | TestFeishuPostGroupRefused |
| D-12 渲染表 | inboundpost 白名单渲染 | B1 单测（顺序保真/未知标签拒绝） |
| D-13 控制命令整条拒 | feishuPostIsControlCommand（零执行） | TestFeishuPostControlCommandRefused |

## 6. 撤修刀（16 把，全部 RED_OK 红在具名业务断言，sha 核恢复）

运行器：evidence/knives/knives-runner.py（多站点＋kid 过滤；每把：改→跑具名测试→核断言命中→sha256 核恢复）。读数：knives.meta（主轮）＋knives-fix*.meta（k10/k16 修正轮）。PG 刀绿＝最终 m8 整包（§10）；k02/k14 另有显式绿复跑日志。

| 刀 | 站点 | 撤修 | 具名测试 | 断言 |
|---|---|---|---|---|
| k01 | feishu_inbound_image.go | post 钩子短路 | TestFeishuPostHappyPathOnceAndReplaySilent | POST_ACCEPT_ACK_LOST |
| k02 | hub.go | 去全角归一 | TestParseSelectorFullWidth | FULLWIDTH_SELECTOR |
| k03 | feishu_inbound_post.go | 渲染前缀污染 | TestFeishuPostFullWidthSelectorRoutes | FW_SELECTOR_NOT_STRIPPED |
| k04 | feishu_inbound_post.go | 去位置上限 | TestFeishuPostOverCapPartial | OC_FIFTH_NOT_OVERCAP |
| k05 | feishu_inbound_post.go | 失败占位置空 | TestFeishuPostPartialDownloadFailureKeepsText | PARTIAL_FAILED_PLACEHOLDER_MISSING |
| k06 | feishu_inbound_post.go | dispatched 重放不静默 | TestFeishuPostHappyPathOnceAndReplaySilent | POST_REPLAY_NOT_SILENT |
| k07 | feishu_media_transport.go | 跨 part 取首片放行 | TestFeishuPostChunkCrossBindingAssetRefused | POST_CHUNK_CROSS_PART_NOT_REFUSED |
| k08 | feishu_inbound_post.go | 证明门伪造放行 | TestFeishuPostProofGateRefused | POST_PROOF_GATE_NOT_ENFORCED |
| k09 | feishu_media_transport.go | v1 不支持占位缺失 | TestFeishuPostV1SeatTextPreserved | V1_UNSUPPORTED_PLACEHOLDER_MISSING |
| k10 | feishu_media_transport.go | v1 正文替换为占位 | TestFeishuPostV1SeatTextPreserved | V1_TEXT_LOST |
| k11 | feishu_inbound_image.go | 回复通道被截 | TestFeishuPostReplyChannelPassthrough | POST_REPLY_INTERCEPTED |
| k12 | feishu_inbound_image.go | 开关关仍进 post | TestFeishuPostFlagOffZeroChange | FLAG_OFF_POST_REFUSE |
| k13 | feishu_inbound_post.go | 同 key 重复下载 | TestFeishuPostSharedKeySingleDownload | DUP_DOWNLOAD_COUNT |
| k14 | manifest_v2.go | canonical 尾换行不去 | TestManifestV2CanonicalBytesPinned | canonical bytes mismatch |
| k15 | identity/feishu_inbound_media.go | first-wins 改覆盖 | TestFeishuPostReplaySwappedContentFirstWins | SWAP_REPLAY_NOT_SILENT |
| k16 | feishu_inbound_post.go | 纯文字 post 身份随机化 | TestFeishuPostTextOnlyNoBinding | TEXT_POST_REPLAY_REDISPATCH |

harness 修正史（原日志保留，不掩盖）：
- k10 初版撤修站点误选致 strings import 孤儿→编译红（非业务断言红），k10-red-initial.log 保留；修正为单站点 env.Body 替换后 RED_OK（knives-fix1.meta）。
- k16 初版两计数口径误（rig 局部计数 vs 全 rig 派发计数）与站点选择两轮修正（k16-red-initial/fix1/fix2.log 保留）；最终刀＝单站点去身份保持（ID/FeishuMsgID 加随机后缀），测试改用 rig 级 deliveryCount（隔离 rig 仅此 post 流动），RED_OK 红在 TEXT_POST_REPLAY_REDISPATCH（knives-fix.meta）。此刀同时实证 D-6 重放去重根因＝身份保持（四层幂等点见 §9.5）。

## 7. 多图 typed-input 实测（evidence/vision-probe-multi/）

- 真实 helper 路径离线核（两驱动）：_fit_media_frame_prefix（budget 8388608、text_used 1330、两图 need 8968/6204、fitted=[1,2]）；ClaudeProtocolDriver._image_blocks 双 image block base64 解码 sha 逐一相同；CodexProtocolDriver._local_image_inputs 双 localImage 路径均在私有 cache_root。完整性篡改负例 media_integrity_mismatch 拒绝；预算溢出负例（budget 2048）确定性前缀 fitted=[]、failures=[(1,frame_budget),(2,frame_budget)]，不拆轮不越序。
- Codex 席 live（自有登录态，codex-cli 0.174.0，模型 qwen4-max）：2/2 双标记精确命中且顺序正确（DA644715,6A467DDE／C24BA1E4,CDD2697B），负对照 NOIMAGE 未泄漏。
- Claude 席 live NOT_RUN（如实）：本席无自有 Claude 登录态，按组长首片裁定不借他席凭据；helper 帧构造路径已离线实证且帧格式与组长代测 PASS（2.1.234，首片 evidence/vision-probe/LEAD-CLAUDE-PROXY-20261203.md）完全一致；本机 CLI 2.1.215≥前提。live 双图复测待组长安排 Claude 席代测（可直接用 probe_multi.py 产物帧），不阻断交件。
- attempt1 401 为环境配置（全新 CODEX_HOME 缺 qwen provider config→默认 OpenAI），原结果保留备查；非产品红。

## 8. content_v2 官方出处（evidence/content-v2-sources.md）

open.feishu.cn message_content（md 只在 content_v2、推荐优先）＋create_json（md 完整保留、优先读取）＋apifox 镜像 doc-1945309（post 形状/段落数组/标签集）。实现口径：content_v2 优先、locale 选择、白名单原序渲染、md 按原文文本、未知标签有界拒绝。未自行取现网正文（A1 遵守：官方文档为据）。

## 9. 设计 §15 实现期核验项（逐条）

1. content_v2 形状：官方三出处核证（§8）；未取现网样本。
2. WS ingress 逐字透传：feishu.go:469 messageFromEvent→normalizeContent（feishu.go:702）——raw 可解析为 JSON 对象即原样返回（仅 TrimSpace），post JSON 完整到达 Hub 钩子；ContentSHA 对归一后 content（feishu.go:483）；MessageType 经 FeishuReplyMetadata 透传。worker extractText（schedule_worker.go:491）只抽顶层 text/content，为旧控制/日程路径；post 钩子在其前分流。journal 路由决策不记 message_type（prodops 诊断 NOT_LOGGED）；补记属加性日志须组长批——本片不做，列可选后续项。
3. 控制命令判定复用点：feishu_inbound_post.go:151（七个纯解析函数＋roster 精确词＋secOps＋系统路由关键词＋l1_command_ 规则；零执行）。
4. CLAUDE_FRAME_BUDGET=8388608 实测；4 图前缀拟合见 §7（两图 need 实测＋溢出负例）。
5. 纯文字 post 重放去重覆盖（四层，k16 修正史实证）：control-task ID 去重；sticky FeishuMsgID 操作账本单次使用（RecordFeishuStickyIntent status='pending'）；envelope claim h.envelopeIDs；sticky 新鲜度。身份保持（msg.ID/FeishuMsgID 原样）是四层共同前提。
6. Claude CLI：本机 2.1.215≥首片已验前提；组长席 2.1.234 代测 PASS 在案；各席实际版本首片验收前须核（沿首片口径）。

## 10. 门（串行、单 PG 链、GOMAXPROCS=2、-p 1；env -i 隔离；原始日志 evidence/gates/）

### 10.1 门红修正（red1，如实记录）

首轮全门链（20:52Z 起，SOURCE a0980f1ab＝B4 产品树）：build rc0、internal/m8 整包 rc0（ok 1987.016s）；internal/identity 整包 rc1——大量 PG 夹具报 `ERROR: syntax error at or near "image_key" (SQLSTATE 42601)`。

定因（非负载 flake，本片真缺陷）：identitytest.splitSQL 先按 ";" 切语句、再逐段剥注释行（其注释明言约定「文件里没有函数体与字符串内分号」，既有内嵌片段注释均无分号）。本片新增内嵌片段 feishu_inbound_post.sql 的两行注释含分号（"…part records; image_key is ''" 与 "…no index change; fileservice…"），被切成伪语句 `image_key is ''…` ⇒ 所有经 identity.PGSchemaSQL 建夹具的 identity PG 测试红。migrate Runner 整文件执行不受影响（故 B2 migrate rc0）。m8 rc0 亦一致：m8 唯一经 splitSQL 路径的夹具 TestMuxProductHTTP1EightSeats 为环境门控 SKIP（MUX_PUPPETEER 未设，具名 SKIP 入 §10.2 清单）；其余用 identity.PGSchemaSQL 的 m8 夹具（ext_target_fix/extseat_sender_e2e）单 Exec 整串执行，PG 原生处理注释、不受影响。

修正 cd6b898b5：两行注释分号改句号；迁移 0127 与内嵌片段同字节同步（cmp 核一致）；DDL 三列零改动；名单式钉值（30/29）不受影响；fileservice/SQLite 仍零改动。加约定守护测试 TestEmbeddedSchemaCommentsSemicolonFree（内嵌 schema 注释行禁分号，绿）。

验证：具名红格复跑（R31 Contract/Audit/NodeProjection、DeviceClaim Contracts/Cancellation、FirstAdminWaits、RegistrationCodeRecoverable，PG strict）语法错误清零；唯一余红 TestR31AdminAgentPGNodeProjectionFailureRollsBackAudit context deadline＝已登记 O-IDENTITY-R31-LOAD-FLAKE 同形（组长 r72 裁定在案），安静负载（loadavg 13.3）隔离 count=3 rc0（red1/r31-iso-cand-count3.log）。

处置：停首轮链（store 进行中即止），red1 原始日志全保留（evidence/gates/red1/：chain.meta、build/internal-m8/internal-identity/internal-store.log、fix-verify-identity.log、r31-iso-cand-count3.log）；全门链于 21:55:27Z 在修正 SOURCE cd6b898b5 重启（包列表加 internal/store/migrate 整包，因迁移文件被修正）。以下 §10.2 读数为重启后最终链。

### 10.1b cmd/workpulse 首轮两红（环境缺口＋钉值漏更，候链尾修正复跑）

重启轮 cmd/workpulse 整包 rc1（1141.399s，安静 load 13.4），两红格：

1. TestExternalRealMCPHelperHubNativeQueryRoundTrip（0.00s）：`DW_DESKTOP_INTEGRATION_PYTHON required`。该测试以 t.Fatal 要求环境提供桌面集成 python（venv）；本门链 PGENV 漏设该变量（浏览器段环境有、PG 段无）＝运行器环境缺口，非产品红。r72 同测试 rc0（其门环境含该变量，final-cmd-workpulse.rc=0 在案）。修法：补跑环境 PGENV 加 DW_DESKTOP_INTEGRATION_PYTHON=/tmp/qwen-defguide-venv/bin/python3（与 rbt/浏览器同 venv）。
2. TestEmptyDBHubEntryMigratesAndCreatesNoAccount（migrate_refuse_test.go:86）：「账上 29 条，要 28 条」——固定迁移清单钉值（注释明言不从待测迁移器动态取 expected）止于 0126，B2 漏更 0127。修法：清单加性并入 "0127_feishu_inbound_post.sql"（28→29，取并集、不删断言不放宽，r72 迁移钉值口径）；该清单同文件两处共用（85/99 行），一处补即两断言同步。cmd/workpulse 仅此一处迁移清单钉值（grep 0125/0126 核）。

两修均测试/环境面，产品 SOURCE 不变（cd6b898b5）。按串行单 PG 链纪律候全链（rbt/浏览器/探针）完成后：应用钉值修正→补跑 cmd/workpulse 整包（含环境变量）＋identity 整包安静复跑（§10.2 R31 闭合），读数记 supplement.meta／cmd-workpulse-rerun.log／internal-identity-rerun.log。首轮红日志原样保留。

### 10.1c run-build-tests 双 profile：claude rc0／codex rc1（O-LITE-OAUTH-LOOPBACK-LOAD 同形）

rbt 首轮（23:14:45Z 起）：HELPER_INVENTORY_OK files=119；claude profile 1639/1639 rc0（Ran 1627 OK＋12 OK）；codex profile 1639/1639 计数符但 rc1，唯一错误 test_lite_oauth.test_public_dcr_pkce_roundtrip_and_callback_once_business → LiteError http_unavailable_or_invalid（lite_transport.py:65，/oauth/register loopback 假提供者 HTTP 瞬态）。

定因：已登记观察 O-LITE-OAUTH-LOOPBACK-LOAD（组长 r72 裁定 dw-dlv_9d17a151…：build.sh 双 profile 并行自负载下 loopback 假提供者 HTTP 超时瞬态，与 O-ADMISSION-WINDOW 同类；r72 证据＝codex 隔离诊断 3 轮 rc0＋两先前红格非跳过实跑 ok×3＋安静完整 build attempt1 rc0 不复现）。本片对 lite_oauth.py／lite_transport.py／test_lite_oauth.py 零改动（git diff 84e918116..cd6b898b5 --stat 空）⇒ 非本片引入。

处置与结果：补跑链 RBT2 完整 run-build-tests 双 profile——claude 1639/1639 rc0、codex 1639/1639 rc0，lite_oauth loopback 通过 ⇒ O-LITE-OAUTH-LOOPBACK-LOAD 按 r72「安静完整复跑 rc0」口径闭合。RBT2 整体 rc1 非 lite_oauth，乃 Go m8 集成子集 claim_client 钉值（§10.1e）。首轮 rbt.log 原样保留。

### 10.1d 浏览器全量首轮 aggregate_rc=2（history_event_object frame 竞态瞬态）

首轮全量浏览器 runner（23:29:16Z 起，双引擎，WebKit 26.6 http2 正常）：108 套中 107 套 rc0，唯一红 suite.history_event_object.rc=1 → `TypeError: Cannot read properties of undefined (reading 'waitForFunction')`（history-event-object-regression.js:189 waitForHistory，openSession 的 iframe frame 查找在全量 runner 负载下返回 undefined＝页面/iframe 附着竞态）。

定因：本片对 view-service/ 零改动（git diff 84e918116..cd6b898b5 --stat 空）；该套自带 server＋chromium 单引擎、非产品逻辑红。安静隔离复跑 ×3 全 rc0（HISTORY_EVENT_OBJECT_OK，load 11.3，gates/heo-iso/）。r72 同型先例：history_capacity_webkit 负载敏感单跑 rc0 9/9 登记，终值以安静全量复跑 aggregate_rc0 为准（r72 REPORT §285 fin3-browser aggregate_rc=0）。

处置：登记浏览器负载瞬态观察 O-HISTORY-EVENT-OBJECT-FRAME-LOAD（main 代码、本片零差、隔离 ×3 绿）；按 r72 终值口径候补跑链安静全量浏览器复跑取 aggregate_rc0（supplement BROWSER2／browser2.receipt）。首轮 browser.log／browser.receipt 原样保留。

### 10.1e claim_client_integration 全账本钉值漏 0127（B2 第二处漏更，修正 6fee9f392）

RBT2（run-build-tests 双 profile）helper 两 profile 均 rc0，但整体 rc1：Go m8 集成子集 TestDeviceClaimAcrossActualClientAndPostgres 五子格红，claim_client_integration_test.go:75「production Hub migration ledger did not initialize expected identity/claim schema」——该处固定全账本清单（28 项，0001…0300）止于 0126、漏 0127，与 §10.1b migrate_refuse 同类（B2 漏更）。该测试仅在 DW_DESKTOP_INTEGRATION_PYTHON 设置时跑 postgres 变体（run-build-tests 内设之；首轮链 m8 PGENV 未设故 m8 整包 rc0 时该变体为具名 SKIP）。

修正 6fee9f392：清单加性并入 0127（28→29，取并集、不删断言）。全仓扫描（含 0300 末项的全账本清单）确认此为唯一剩余漏更处：extconsole_test／consent_test／extwire schema_test 为领域子集断言（链中 internal/store/migrate 整包 rc0 已证校准，0126 出现处非全账本清单）；docs/reviews/lite-helper-l03 VERIFY.py 为冻结复核证物不动。修正后 RBT3 复跑 run-build-tests 取整体 rc0（rbt3.meta／rbt3.log）。

### 10.1f 浏览器第二轮 aggregate_rc=2（history_capacity_webkit＋renderer_offturn_fold 负载瞬态）

browser2（SOURCE 111311b48，01:23:55Z～02:10:16Z，双引擎 108 套）：106/108 rc0；首轮唯一红 history_event_object 本轮绿（HISTORY_EVENT_OBJECT_OK，generation=0fda970a…，direct_and_console=true）。两红：

1. suite.history_capacity_webkit.rc=1：AssertionError HCG_REAL_FAILURE_CARDS_DO_NOT_BLOCK_MANUAL_PAGING（history-capacity-gap-regression.js:107——合成 wheel 手势后 4 秒窗内等待 HCG_OLDER_AFTER_FAILURES 文本）。同套 chromium 同轮 9/9 PASS；webkit 前 6 格 PASS 后红在第 7 格。r72 已登记该套负载敏感（隔离 9/9 绿在案，r72 REPORT 先例）。
2. suite.renderer_offturn_fold.rc=2：17 格 PASS 后 page.waitForFunction Timeout 10000ms（renderer-regression-selfhost.js:103 scrollToHistoryTop，renderer-offturn-fold-regression.js:256）；发生在全量 runner 尾段负载尖峰（结束时 loadavg 20.20/17.64/16.08，他席并行）。

定因：本片对 view-service/ 零改动（git diff 84e918116..HEAD --stat -- view-service/ 空）；两红均为时限窗/滚动等待类负载瞬态，非产品逻辑红。处置（r72 终值口径）：隔离 ×3（gates/browser-iso/hcg-webkit-iso-*.log、offturn-iso-*.log）＋main 84e918116 同环境隔离对照（offturn-main-iso-1.log、hcg-webkit-main-iso-1.log）＋第三轮安静全量 BROWSER3 取 aggregate_rc0（browser3.meta／browser3.receipt）。

隔离读数（iso.meta，02:25～02:33Z，loadavg 16.5～19.1 他席并行）：offturn 候选 3/3 rc0＋main 对照 rc0；hcg-webkit 候选 iso-1/2 rc0（load 18.7/19.1）、iso-3 rc1（load 18.0，page.waitForFunction Timeout 30000ms，history-capacity-gap-regression.js:104——与 browser2 的 :107 断言同套不同窗，均负载敏感）、main 对照 rc0（load 15.5）。BROWSER3 安静全量中 history_capacity_webkit 9/9 PASS（load≈12.4，browser3.log）；另补隔离 ×3（hcg-webkit-iso-4/5/6，RBT4 后串行，loadavg≈18 他席高峰、无安静窗）：iso-4 rc1（:107 同断言，load 18.0）、iso-5/6 rc0。安静判据以 browser3 全量（load 11～15.7）该套 9/9 绿＋main 隔离（load 15.5）绿为准：全部红读数均出现于 load≥18，安静全量/隔离无红⇒负载敏感分类成立。BROWSER3（SOURCE 6fee9f392，02:33:17Z～03:20:24Z，loadavg 11～15.7）：108/108 rc0，aggregate_rc=0（browser3.receipt）⇒ 浏览器门闭合，三红套（history_event_object／history_capacity_webkit／renderer_offturn_fold）安静全量全绿。browser2.log／browser2.receipt 原样保留。

### 10.1g RBT3 claude profile 单红（O-ADMISSION-WINDOW 负载窗复发；Go 子集未跑到）

RBT3（HEAD 6fee9f392，02:10:24Z～02:25:07Z，起跑 loadavg 20.26）：codex profile 1639/1639 rc0；claude profile Ran 1627 FAILED（failures=1）——test_dispatch_lifecycle.AdmissionDeadlineRaceTest.test_admission_committed_before_deadline_wins（test_dispatch_lifecycle.py:710，assertEqual phases ['queued','admission_unknown'] != ['queued','injected','processed']，「截止前admitted不得再产生admission unknown」）。

定因：已登记观察 O-ADMISSION-WINDOW（admission 截止窗负载敏感）同形复发。本片对 app.py／driver_adapter.py 的改动仅限 feishu media v2 路径（_prepare_media_v2／帧预算前缀拟合），admission/dispatch 时序逻辑零改动；test_dispatch_lifecycle.py 零改动（git diff 84e918116..HEAD 可核）。同轮 codex profile 该用例绿（负载降至≈15 时段）。RBT3 claude 段运行于 loadavg 18～20（他席并行）。

连带影响：run-build-tests.sh set -e 在 helper 闸 rc1 后中止——RBT3 未跑到其后 python/shell 测试与 Go m8 集成子集（scripts/test-desktop-hub-roundtrip.sh，含 TestDeviceClaimAcrossActualClientAndPostgres）⇒ claim_client 钉值修正（6fee9f392）尚未在 RBT 链验证，须 RBT4 复跑。

处置：browser3 完成后串行——安静隔离该用例 ×3（gates/admission-iso/，claude profile 同闸环境）：3/3 rc0（03:20:36Z～03:20:38Z，loadavg 14.46）⇒ O-ADMISSION-WINDOW 负载窗复发确认、非产品红。RBT4 完整 run-build-tests（rbt4.meta／rbt4.log，03:20:38Z～03:39:42Z）：RBT4_RC=0——claude／codex 各 1639/1639 rc0（admission 用例绿）、Go m8 集成子集 ok 123.981s（TestDeviceClaimAcrossActualClientAndPostgres 五子格全过⇒claim_client 钉值修正 6fee9f392 验证闭合）、BUILD_TESTS_OK helper_profiles=2 python=27 shell=2。rbt3.log 原样保留。

### 10.2 门读数汇总

首轮全门链（SOURCE cd6b898b5，21:55:27Z～00:16:52Z，串行单 PG 链、GOMAXPROCS=2、-p 1、env -i）：

| 门 | 首轮读数 | 处置 |
|---|---|---|
| go build ./... | rc0 | — |
| internal/m8 PG strict | rc0（ok 1987.016s） | PG 刀绿证据 |
| internal/identity PG strict | rc1（首轮 1019.056s 红 NodeProjectionFailureRollsBackAudit／补跑 1071.384s 红 ConcurrentRevokeFirst，各 1 例） | 语法错误清零（§10.1 修正生效）；余红均在 R31 admin 并发撤销三用例簇内 context deadline＝O-IDENTITY-R31-LOAD-FLAKE（见下对照），非本片引入 |
| internal/store PG strict | rc0 | — |
| internal/store/migrate PG strict | rc0（301.074s） | 0127 修正后钉值 30/29 绿 |
| internal/fileservice PG strict | rc0（3.529s，61 例） | — |
| internal/feishu PG strict | rc0（0.515s，38 例） | — |
| internal/worker PG strict | rc0（5.288s，19 例） | — |
| internal/inboundimage PG strict | rc0（0.036s，15 例） | — |
| internal/inboundpost PG strict | rc0（0.009s，10 例） | — |
| cmd/workpulse PG strict | 首轮 rc1（1141.399s）；补跑 rc0 | 两红：环境缺 DW_DESKTOP_INTEGRATION_PYTHON＋migrate_refuse 28 钉值漏 0127；§10.1b 修正（111311b48）后补跑 rc0 |
| openspec validate --all --strict | rc0 | — |
| run-build-tests 双 profile | 首轮 rc1（codex lite_oauth）；RBT2 双 profile rc0 整体 rc1（claim_client）；RBT3 rc1（claude admission 负载窗，Go 子集未跑到）；RBT4 rc0（03:39:42Z，含 Go 子集） | lite_oauth 闭合（§10.1c）；claim_client 修正 6fee9f392（§10.1e）；admission＝O-ADMISSION-WINDOW 复发（§10.1g），安静隔离＋RBT4 |
| 浏览器双引擎全量 | 首轮 aggregate_rc=2（107/108）；browser2 aggregate_rc=2（106/108）；BROWSER3 aggregate_rc=0（108/108，03:20:24Z） | 首轮唯一 history_event_object（§10.1d 隔离 ×3 绿）；browser2 两红 history_capacity_webkit／renderer_offturn_fold（§10.1f 负载瞬态，隔离＋main 对照＋第三轮全量） |
| 零暴露探针 | 全 PROBE_RC=0 | 见下 |
| PG 顺序升级探针 | PG_UPGRADE_RC=0 | 见下 |

用例数非 0 核（go test -list，gates/testcounts.txt）：inboundpost 10／inboundimage 15／fileservice 61／feishu 38／worker 19。

identity R31 对照（O-IDENTITY-R31-LOAD-FLAKE，组长 r72 (a) 裁定在案；r73 后续项 S-FIX-R31-ADMIN-DETIME 去时序化，不归本片）：本片对 admin_agents.go／admin_agents_pg_test.go／admin_agents_tx_test.go／admin_agents_tx.go 零改动（git diff 84e918116..111311b48 --stat 空）。三用例（NodeProjectionFailureRollsBackAudit／ConcurrentRevokeListFirst／ConcurrentRevokeFirst）隔离 count=3 同环境对照（gates/r31-compare/）：候选 rc1 红 5/9、main 84e918116 rc1 红 5/9，红率相同（main 不低于候选），断言逐字同形（admin_agents_tx_test.go:84/95/157 context deadline exceeded），负载 loadavg≈14（RBT2 helper 并行自负载）。另：安静（load 13.3、无并行门）NodeProjection 单用例隔离 count=3 绿（red1/r31-iso-cand-count3.log）。⇒ 负载敏感时序竞态、main 同现，登记观察不阻断（与 r72 §4.14 同口径）。

零暴露探针（evidence/probes/，候选 off／on 与 main 84e918116 三侧）：PATTERNS_OFF_EQ_MAIN=True、PATTERNS_ON_EQ_OFF=True、REQUESTS_OFF_EQ_MAIN=True、PATTERN_COUNT=234。⇒ post 开关关/开路由表与 main 逐项相同、入口响应（状态码/体/安全头）与 main 兜底一致，本片零新路由零行为变化（D-7）。234＝main 现值（含 r72 lite 3 条例外＋文件树 B 9 条常开，已在 main 基线内）；本片差集为空。

PG 顺序升级探针（evidence/probes/pg-upgrade.log，PG_UPGRADE_RC=0）：空库全账本 applied＝ledger 全数 skipped=0；main 84e918116 形状库（冻结迁移字节）先建再升候选账本，delta＝[0127_feishu_inbound_post.sql]，旧账零变。0127 加性三列、无新表/索引、旧 Hub 回退安全。

补跑链（SOURCE 111311b48＝钉值修正，00:25:44Z 起，安静 load 10.85、串行单链）：cmd/workpulse（含 DW_DESKTOP_INTEGRATION_PYTHON）→ identity → run-build-tests 双 profile → 浏览器全量。读数（supplement.meta）：WP_RC=0（ok 1248.317s，§10.1b 两红清零）；IDENT_RC=1（1071.384s，唯一红 TestR31AdminAgentPGConcurrentRevokeFirst，admin_agents_tx_test.go:157 context deadline＝O-IDENTITY-R31-LOAD-FLAKE 同形，load 14.8）；RBT2_RC=1（helper 双 profile claude／codex 各 Ran 1627 OK，lite_oauth 通过⇒O-LITE-OAUTH-LOOPBACK-LOAD 闭合；整体 rc1 仅因 Go m8 集成子集 claim_client 钉值五子格，§10.1e，已修 6fee9f392）；BROWSER2_RC=2（106/108 rc0，history_event_object 转绿；两红 history_capacity_webkit／renderer_offturn_fold＝§10.1f 负载瞬态，处置中）。RBT3（HEAD 6fee9f392，浏览器后串行）：RBT3_RC=1（claude profile admission 单红＝O-ADMISSION-WINDOW 负载窗复发，§10.1g；codex rc0；set -e 中止致 Go 子集未跑到）。RBT4（安静隔离 admission ×3 后完整复跑）：RBT4_RC=0（双 profile 1639/1639＋Go 子集 ok＋BUILD_TESTS_OK，§10.1g）。

## 11. 迁移 0127 加性与顺序升级

- 0127 原文三列 ADD COLUMN IF NOT EXISTS（§2）；无新表/索引/触发器；旧 Hub 回退安全（旧代码不读新列，默认值保持既有行语义）。
- 顺序升级实跑（evidence/probes/pg-upgrade.log＋pg-upgrade.meta）：PG_UPGRADE_RC=0；空库全账本 applied＝ledger 全数、skipped=0；main 84e918116 形状库先建再升候选账本，delta=[0127_feishu_inbound_post.sql]，旧账零变。

## 12. 发布说明（随 r74，版本位组长分配）

- 行为增量（D-1 已批）：纯文字消息以全角井号（＃）开头者，由默认会话改为显式 Agent 选择，与半角井号同授权同补全；post 富文本同规。中段井号仍不识别。
- 新增：业主私聊 post（文字＋多图）拆解送达已验证席位；文字段选择器生效；每图沿首片私有链路（无公共 URL）。开关 DW_FEISHU_INBOUND_POST_ENABLED 默认关，须首片开关同开。
- 限额：4 图位置/累计 10MiB/单图 5MiB/PNG/JPEG；超限/失败位次占位明示，文字不因图废；纯图全失败明确告知。
- 群聊 post、控制命令 post 明确拒绝；回复通道 post 透传既有 text 硬门。

## 13. 观察项与残余（如实）

- Claude live 双图 NOT_RUN（§7）：待组长安排代测；离线帧路径已实证。
- journal message_type 补记：加性日志须组长批，本片不做（§9.2）。
- k31 设计复核意见（12-10T12:00Z）到后按意见调整；本交件为意见前实现。
- 负载敏感观察（具名，读数见 §10；均按组长裁定口径安静隔离复跑＋main 同环境对照，不以新红放行）：
  - O-IDENTITY-R31-LOAD-FLAKE（既有，r72 (a) 裁定在案）：同形复发，首轮/补跑各 1 例；count=3 双侧红率相同 5/9，安静隔离绿（§10.2）。r73 后续项 S-FIX-R31-ADMIN-DETIME 不归本片。
  - O-LITE-OAUTH-LOOPBACK-LOAD（既有）：闭合——RBT2 双 profile rc0（§10.1c）。
  - O-ADMISSION-WINDOW（既有）：同形复发——RBT3 claude 段 load 18～20 单红（§10.1g）；安静隔离 ×3 全绿（load 14.46）＋RBT4 完整 rc0⇒闭合（§10.1g）。
  - O-HISTORY-EVENT-OBJECT-FRAME-LOAD（新登记）：首轮唯一红，iframe frame 查找竞态；隔离 ×3 绿＋browser2 全量转绿（§10.1d）；view-service 零差。
  - O-HISTORY-CAPACITY-WEBKIT-LOAD（r72 已登记同套）：browser2 复发；隔离 6 轮 4 绿 2 红（红均 load≥18）＋main 隔离绿＋browser3 安静全量 9/9 绿、aggregate_rc0⇒闭合（§10.1f）。
  - O-RENDERER-OFFTURN-FOLD-LOAD（新登记）：browser2 尾段 10s 滚动等待超时（load 20.2）；隔离 3/3 绿＋main 隔离绿（§10.1f）；view-service 零差。

## 14. 交件清单

- 本报告＋evidence/**（b2/b3/knives/vision-probe-multi/content-v2-sources/gates/probes）＋SHA256SUMS（strict 自核）＋sums-verify.log。
- tasks.md T-01～T-08 勾选（证据坐标）。
- 推送后 ls-remote 核；send.py 直发组长（附 df 一行，㊿-补256）。


## 15. R2 返工（设计复核 FAIL 三项全部采纳；k31 af9b6766，组长全采纳）

设计复核 FAIL（k31t2075/review-feishu-image-slice2-design-20261206 tip af9b6766）三项 F-FIS2-01/02/03 全部采纳。设计 R2 已交（设计分支 tip d133c1027，DESIGN.md §18 权威口径）；本节为实现按 §18 的调整交件。认可部分（post 白名单、完整原始 content 证明、全角井号单点归一、0127 三列纯加性）零改动。**无新迁移**（仲裁用本仓既有 advisory 锁先例，0127 形状不动）；无新 SQLite；fileservice 零改动。

### 15.0 R2 锚

- R2 产品 SOURCE：77e0c2ed1（identity 仲裁＋MediaBindingByMessageID＋m8 零图生命周期/重放矩阵/单图回退/零 parts 不挂 descriptor）。其后提交仅测试（ae4a8efa3、d08e17c11）、刀 runner（f58ed14c3、d08e17c11）、openspec 更正（d8532781b、32c6951f6）与 docs/evidence；产品树（非 _test.go 的 Go＋SQL）对 77e0c2ed1 零差。
- openspec：FIS2-003/008 R2 文字＋场景 S015～S018（d8532781b）；零图 parts_json 措辞更正 parts=[]（32c6951f6，PostParts 封套保留 source/locale 供摘要）。openspec validate --all --strict 104/0。
- 迁移：0127 不动；仲裁不占 DDL 号。

### 15.1 F-FIS2-01 统一 (bot_channel_id,message_id) 原子首见仲裁

- 机制（internal/identity/feishu_inbound_media.go AcceptMediaBinding，既有 inTx、READ COMMITTED）：① pg_advisory_xact_lock(mediaMessageLockID(bot,message))，key＝sha256("dingwei:feishu-media-message:"+bot+":"+message) 前 8 字节 int64（与 questionLockID 同构、命名空间独立，先例 claims_pg.go:64／feishu_contacts.go:82／pilot_question.go:58）；② SELECT EXISTS(... WHERE bot_channel_id AND message_id)（不限 image_key）存在 ⇒ created=false；③ 不存在 ⇒ INSERT（原 ON CONFLICT(bot,message,image_key) DO NOTHING 保留作兜底）。锁/查询/插入任一失败 ⇒ 返回错误，fail-closed，零下载零发布零派发。
- 覆盖三形状：单图（kind=image,key=K）、含图 post（kind=post,key=''）、零图 post（kind=post,key='',parts=[]）。任何后续同 (bot,message) Accept 不论 kind/内容/既有状态均 created=false。仲裁先于任何下载、绑定发布与文字派发。
- 零图 post 生命周期（取代原「不建绑定直接重入」）：dispatchFeishuInboundTextPost → Accept（骨架 parts=[]）→ created=true ⇒ 同步 feishuPostTerminalAsset(parts=[],size=0)＋CompleteMediaBinding（一次不可变空 parts 清单）→ stored → 入队收口派发：feishuPostDispatch 零 descParts ⇒ **不挂 descriptor**（与纯文字派发同形，body=抽取文本，经既有 sticky/选择器/默认会话链）→ FindFeishuStickyDeliveryBySource → MarkMediaDispatched。created=false ⇒ 跨形状矩阵。bs/fc/tokens/notice 缺失 ⇒ unavailable 拒绝（TestFeishuPostTextOnlyUnavailable）。
- 重放查找升级：新增 MediaBindingByMessageID(bot,message)（ORDER BY created_at,id LIMIT 1，仲裁后每消息至多一行）；post/零图重放用之；单图重放原三键查找 miss 时回退用之（跨形状命中 post 行 → 矩阵；正常单图路径字节不变）。
- 跨形状重放矩阵（feishuPostReplayMatrix，统一）：dispatched 静默／failed 重发同一失败通知／expired 过期通知／pending 重新入队既有行续处理＋ack／stored 既有行只读收口＋ack。重放内容零下载零新绑定。
- 并发窗口：第一笔 Accept 已提交未派发（pending/stored）时第二笔异形状 Accept ⇒ created=false ⇒ 矩阵；第一笔内容唯一胜出。含图 pending 时纯文字重放不得先派发（反例 B，TestFeishuPostTextOnlyReplayFirstWins）；纯文字先、含图后同理。
- 残余（写明，不扩本片）：纯文字（message_type=text）不建媒体绑定、不在仲裁三形状内。text 先派发 → post 后到：post Accept 无媒体行可命中 ⇒ 受理，但派发时既有 sticky 去重保证零二次业务派发（首片既有残余窗，方向安全：至多一次无效下载、零双派发）。
- 既有 identity 测试期望随裁定更新（非放宽）：TestMediaBindingAcceptCompleteIdempotentAndConflict 末段原断言「同消息不同 image_key 为独立绑定」（pre-R2 语义），与 F-FIS2-01「按 (bot,message) 仲裁、不按 image_key」直接冲突；改为断言换 key 同消息 created=false（MEDIA_MSG_SWAPPED_KEY_ACCEPTED）且首绑定 stored／manifest 原样不受扰。首门该格红（accept created=false）原文保留 evidence/gates-r2/internal-identity.log，修后整包复跑见 §15.5。k15 双点撤修同样红在此格。
- 并发用例胜者判定修正（测试侧，非产品）：TestFeishuPostCrossShapeFirstWins 原以 pair.winner 之 ImageKey 等待收口，但首见仲裁胜者由抢锁顺序决定、非预设；image_x_post 为唯一两形状 key 不同之格（image=img_shape／post=空），post 胜出时按 img_shape 查找落空致等待超时。改为按 Accept 实际结果定胜者／败者、败者形状重放、按实际胜者 ImageKey 等待（提交 375cb846e）；业务断言（created=1／bindings=1／deliveries=1／completes=1／零败者下载）零改动。首门／复跑／隔离红原文均保留，修后隔离 count=3 与 m8 整包复跑见 §15.5。
- 具名判据：ONE_MESSAGE_ONE_FIRST_WIN（绑定数=1、manifest 发布=1、下载 spy 仅计第一笔内容、业务 delivery=1；红在绑定/清单计数，不只末次 delivery）。TestFeishuPostCrossShapeFirstWins（单图×post、post×零图、零图×post 各 goroutine 并发 Accept＋败者重放）。刀 k17。

### 15.2 F-FIS2-02 恢复语义（仅 pending 重取，stored 只读收口）

- pending：按 parts_json 骨架有界重取（中途进度不落库），最终恰一次 CompleteMediaBinding（UPDATE WHERE state='pending'；已 stored 同 SHA 幂等、异 SHA ErrMediaBindingConflict，既有守卫不改）。零图 pending（Accept 后同步 Complete 前崩溃）由 feishuPostDownloadAndStore 空骨架分支收口（零下载、Complete 一次、body 纯文本，TestFeishuPostTextOnlyPendingRecovery）。
- stored：终态 parts_json/manifest 只读，零重下载零再 Complete；先只读对账既有 delivery（feishuImageExistingDelivery）命中 ⇒ MarkMediaDispatched（CW2）；未命中 ⇒ 从终态组装占位派发一次（CW1）→ MarkMediaDispatched。
- 两崩溃窗具名用例（spy=0／Complete=1／delivery=1）：CW1 TestFeishuPostStoredRecoveryCW1、CW2 TestFeishuPostStoredRecoveryCW2（STORED_RECOVERY_DOWNLOAD_ZERO／COMPLETE_EXACTLY_ONCE／DELIVERY_EXACTLY_ONCE）。刀 k18（撤 stored 专用分支 ⇒ 红在 STORED_RECOVERY_DOWNLOAD_ZERO）。
- 实现现状：processFeishuImageBinding 已分 pending/stored 两支、feishuPostDispatch 已先只读对账再终态解析（与首片同构）；本项恢复语义本身不改（零图并入同一生命周期除外），补齐具名用例/刀。

### 15.3 F-FIS2-03 具名变异门全表（刀 16→26）

| # | 判据 | 具名断言（测试） | 刀 |
|---|---|---|---|
| 1 | raw/文本/段落/节点超限拒绝不截断、零下载 | RAW_OVERCAP_NOT_REFUSED／TEXT_OVERCAP_NOT_REFUSED／NODE_OVERCAP_NOT_REFUSED（TestFeishuPostParserLimitsRefuseNoTruncation） | k19（撤 6 处解析限额） |
| 2 | content_v2 存在则优先 | V2_NOT_PREFERRED（TestFeishuPostContentV2Preferred） | k20 |
| 3 | md/a 零派生下载 | MD_DERIVED_DOWNLOAD_NONZERO（TestFeishuPostMdNoDerivedDownload） | k21 |
| 4 | 未知/media 闭集占位、零下载零执行；全 unsupported 整条拒绝 | UNKNOWN_TAG_LEAKED／UNSUPPORTED_POST_DISPATCHED（TestFeishuPostUnknownTagClosedSet） | k22 |
| 5 | 群聊 post 零下载零派发 | GROUP_POST_DOWNLOADED／GROUP_POST_DISPATCHED（TestFeishuPostGroupZeroDownloadZeroDispatch） | k23（群聊拒绝＋证明 chat 门两点） |
| 6 | 控制命令 post 零下载零执行 | CONTROL_POST_DOWNLOADED／CONTROL_POST_EXECUTED（TestFeishuPostControlZeroDownloadZeroExec） | k24 |
| 7 | 0127 旧行默认 kind=image、旧列/旧索引不变 | OLD_ROW_DEFAULT_NOT_IMAGE（TestFeishuPost0127OldRowDefaults，migrate 包） | k25 |
| 8 | 首片单图 manifest/绑定/派发字节不变 | SINGLE_IMAGE_BYTES_CHANGED（TestSlice1SingleImageBytesUnchanged，对 v1 canonical 字面钉值） | k26 |
| 9 | post 开关关逐字保持现网拒绝 | FLAG_OFF_POST_REFUSE（TestFeishuPostFlagOffZeroChange 字面比对） | k12（既有） |
| 10 | 跨形状 first-wins | ONE_MESSAGE_ONE_FIRST_WIN | k17 |
| 11 | stored 不重取／Complete 恰一次 | STORED_RECOVERY_DOWNLOAD_ZERO／COMPLETE_EXACTLY_ONCE／DELIVERY_EXACTLY_ONCE | k18 |
| 12 | 零图 post 重放不得先派发（反例 B） | TEXT_POST_REPLAY_REDISPATCH（TestFeishuPostTextOnlyReplayFirstWins） | k16（重定义：撤零图仲裁受理） |

既有 k01～k15 目标测试与断言不变。两处变异点随 R2 重构适配（不改目标/断言）：k06 dispatched 静默 case 移入 feishuPostReplayMatrix（缩进适配）；k15 同形状换内容 first-wins 现由仲裁 EXISTS 预检＋ON CONFLICT 兜底双层保证，刀改为双点（撤 EXISTS 预检＋ON CONFLICT DO UPDATE）方能红在 SWAP_REPLAY_NOT_SILENT。k21 md 文本用纯键形（safePathSegment 拒特殊字符键于 HTTP 前，纯键形方使派生下载可达 spy）。

### 15.4 刀 26 红绿读数

全 26 刀 RED_OK（rc≠0＋具名断言命中＋sha 还原一致），见 evidence/knives/knives.meta（最终全量复跑）；k02/k14 非 PG 刀另 GREEN_RESTORED rc0。最终全量复跑于测试修正后之产品态（SOURCE 77e0c2ed1＋测试 375cb846e）；k17 于 CrossShape 胜者判定修正后复跑仍 RED_OK（红在 ONE_MESSAGE_ONE_FIRST_WIN created≠1，先于胜者等待）。迭代记录 knives-initial.meta／knives-fix-round1.meta／knives-fix.meta／knives-prefix.meta（修正前全量）原样保留。PG 刀绿由最终 m8 整包跑佐证（§15.5）。

### 15.5 全门复跑（串行、单 PG 链、GOMAXPROCS=2、-p 1、env -i；evidence/gates-r2/）

- 链锚：产品 SOURCE 77e0c2ed1；首门链 SOURCE d08e17c11；起 LOAD=13.77 16.41 18.05 7/35454 2978409；止 LOAD=16.75 15.20 14.67 8/35910 3039597；df 约 600G 空闲。原始日志 evidence/gates-r2/chain.meta。
- go build ./... rc0（build.log）。
- PG strict 10 包首门（HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0、-p 1、count=1、GOMAXPROCS=2、env -i、短 TMPDIR、pgtest 缓存 wrapper）：internal/m8 rc1；internal/identity rc1；internal/store rc0；internal/store/migrate rc0；internal/fileservice rc0；internal/feishu rc0；internal/worker rc0；internal/inboundimage rc0；internal/inboundpost rc0；cmd/workpulse rc1。三包红之处置见下。
- openspec validate --all --strict rc0：104 passed, 0 failed (104 items)（openspec.log）。
- run-build-tests.sh rc0：BUILD_TESTS_OK helper_profiles=2 python=27 shell=2；FAILED 行=0；helper 双 profile claude=1627／codex=1627（与 B5 同，rbt.log）。
- 浏览器双引擎全量 rc0：aggregate_rc=0，108/108 套 rc0（browser.log／browser.receipt）。
- 零暴露探针（probes-r2/probe.meta）：三跑 PROBE_RC 全 0；PATTERNS_OFF_EQ_MAIN=True、PATTERNS_ON_EQ_OFF=True、REQUESTS_OFF_EQ_MAIN=True、PATTERN_COUNT=234（post 开关默认关零新路由；开／关路由表同形，handler 层门）。
- PG 顺序升级探针 rc0：S2_PG_EMPTY applied=30 order=ledger-sorted；S2_PG_SHAPE main=29 candidate=30 applied=[0127_feishu_inbound_post.sql]（空库与 main 形状库各一次，delta 仅 0127）。
- main 单图字节交叉核 rc0：TestSlice1SingleImageBytesUnchanged 可移植字节断言子集（manifest 字面／manifest_sha／asset_sha／deliveries=1／占位文本）置入 main 84e918116 树跑绿（R2 新增字段 Kind/TextContent/PartsJSON 检查仅候选侧，main 0127 前无此三字段，交叉核剔除该三行）⇒ 单图路径字节对 main 与候选同真（gates-r2/main-pin.log／main-pin.meta）。
- identity 处置：首门红＝TestMediaBindingAcceptCompleteIdempotentAndConflict 末段 pre-R2「同消息不同 key 独立绑定」期望与 F-FIS2-01 仲裁冲突，按 §15.1 更新期望（88d40513d，非放宽）；修后整包复跑 rc1，唯一红格＝TestR31AdminAgentPGConcurrentRevokeListFirst（context deadline exceeded，属已登记观察 O-IDENTITY-R31-LOAD-FLAKE 同形，main 同现、B5 双侧 5/9 同率；修后之 media 测试绿）。安静隔离三用例 count=5 对照（admin_agents 产品与测试对 main 逐字相同，R2 仅媒体 schema 加性）：候选 rc1（LOAD_START=12.61 12.30 12.95 9/35735 3060412；PASS=13／15）vs main 84e918116 rc1（LOAD_START=12.90 12.68 12.96 5/35727 3061089；PASS=14／15），红均 context deadline exceeded 同形。两侧同形红（context deadline exceeded）、admin_agents 产品与测试对 main 逐字零差（R2 不触及该路径）⇒ 红非本片引入；双侧均负载敏感（候选 2/15 红、main 1/15 红，差 1 格属抽样噪声），按已登记观察 O-IDENTITY-R31-LOAD-FLAKE 同形复发处理（观察、不阻断；r72 双侧 count=5 对照 main 3/15≥候选 2/15 确立、B5 同口径冻结），非新红。r31-cand-c5.log／r31-main-c5.log／各 .meta；另存 count=3 首轮 r31-iso.log（LOAD 14～16，3/9）与安静 r31-iso-quiet.log（11.8，6/9）、main-r31.log（11.5，8/9）作负载敏感佐证。
- workpulse 处置：首门红＝TestExternalRealMCPHelperHubNativeQueryRoundTrip（external_send_roundtrip_test.go:32 需 DW_DESKTOP_INTEGRATION_PYTHON，链 PG env 缺该变量，环境类、与 B5 首跑同因）；补该 env 后整包复跑 rc0（LOAD_START=15.92 17.67 18.23 6/35946 3047136；cmd-workpulse-rerun.log／workpulse-rerun.meta）。
- m8 处置：首门两红＝① TestExternalSeatSenderReplyRoundTripPGAndHub PG deadlock 40P01（extseat_sender_e2e_test.go:209，无 PG DETAIL 详情，LOAD 20.38，已登记观察 O-EXTSEAT-PG-DEADLOCK-LOAD 同形）② TestFeishuPostCrossShapeFirstWins/image_x_post 等待超时。m8 复跑 rc1 唯一红＝TestFeishuPostCrossShapeFirstWins（extseat 该轮绿）；隔离 count=3 仍 3/3 红于 image_x_post ⇒ 定因测试侧胜者判定缺陷（首见仲裁胜者非预设 pair.winner，image_x_post 为唯一两形状 key 不同之格，post 胜出时按预设 img_shape 查找落空；非产品缺陷、非纯负载），修 375cb846e（业务断言零改动）。修后安静隔离 count=3 rc0（LOAD_START=15.70 19.88 19.60 6/36153 3051459；3／3 轮全绿，每轮 image_x_post／post_x_text／text_x_post 三格）；m8 整包终跑 rc0（LOAD_START=15.95 16.70 18.23 5/36082 3052313；红格=无）。xshape-fix-iso.log／internal-m8-final.log／m8-final.meta。k17 刀于修后复跑仍 RED_OK（§15.4）。

### 15.6 认可部分零改动

post 白名单（text/md/a/at/img/media/emotion/code_block/hr/未知）、完整原始 content 证明（feishuImageProof ContentSHA 对全文）、全角井号 parseSelector 单点归一、0127 三列纯加性——R2 零改动（k02/k08/k12/k14/k25 守护）。helper v2/inventory 119 不变。

### 15.7 残余与观察

- 纯文字 text 先派发 → post 后到的残余窗（§15.1）：既有 sticky 去重兜底，方向安全，不扩本片。
- O-IDENTITY-R31-LOAD-FLAKE：identity 整包负载敏感既有观察（main 同现），按登记口径具名附对照，不作新红。
- 真飞书端到端不在本交件内（组长安排业主验收，开关默认关）。

### 15.8 journal message_type 补记（组长批准纯加性日志，随 R2 返工；2026-12-07T04:0xZ 令）

组长 2026-12-07T04:0xZ 信批准「journal 补记 message_type（纯加性日志），随返工一起做」。本节为该加性项交件；§9.2／§13「本片不做、列可选后续项」之延期记载由本节取代。F-FIS2-01/02/03 实现（§15.1～15.6）零改动。

- 机制（仅日志输出变化，信封 meta／持久化字节／路由语义零改动）：
  - internal/m8/feishu_journal.go（新）：context 键 feishuJournalMessageTypeKey＋withFeishuJournalMessageType／feishuJournalMessageType（缺省记 -）。值只入日志，不入 env.Meta、不入任何持久化面。
  - hub.go Dispatch 入口：msg.FeishuReply 非 nil 时取 MessageType 入 ctx（活入站 text/post/image 等）。
  - hub.go routeToSession 路由决策日志（durable_queued／capability_pending_queued）追加 message_type=%s 字段。
  - feishuImageDispatch／feishuPostDispatch 收口派发：ctx 取绑定 kind（firstNonEmpty(cur.Kind, "image"／"post")；0127 前旧行 DB 默认 image）。重建 msg 无 FeishuReply，Dispatch 入口不覆盖，收口值直达日志。
- 产品差异（对 R2 SOURCE 77e0c2ed1，非测试 Go＋SQL）：feishu_journal.go 新增（context plumbing）；hub.go ＋3/−2（Dispatch 入口 3 行＋日志格式 1 行改写）；feishu_inbound_image.go ＋1；feishu_inbound_post.go ＋1。无迁移、无 SQLite、无 helper、无路由、无 manifest／字节面改动。
- 测试（internal/m8/feishu_journal_message_type_test.go，新）：
  - TestFeishuJournalRouteDecisionRecordsMessageType：text 入站 journal 含 decision=durable_queued＋message_type=text（JOURNAL_MESSAGE_TYPE_MISSING）；无 FeishuReply 信封记 -（JOURNAL_ABSENT_TYPE_NOT_DASH）。
  - TestFeishuJournalMediaDispatchRecordsKind（PG strict）：post 收口 journal message_type=post（JOURNAL_POST_MESSAGE_TYPE_MISSING）；单图收口 message_type=image（JOURNAL_IMAGE_MESSAGE_TYPE_MISSING）；均按 source_message_id 关联原消息。
- 撤修刀 k27～k30（runner 加性扩展，全 30 刀最终态复跑 RED_OK）：
  - k27 撤日志字段（恢复旧格式）→ JOURNAL_MESSAGE_TYPE_MISSING 红；
  - k28 撤 Dispatch 入口注入 → JOURNAL_MESSAGE_TYPE_MISSING 红；
  - k29 撤 post 收口注入 → JOURNAL_POST_MESSAGE_TYPE_MISSING 红；
  - k30 撤单图收口注入 → JOURNAL_IMAGE_MESSAGE_TYPE_MISSING 红。
- 测试侧修正（非产品、业务断言零改动）：journalRouteDecisionLine 初版按「source_message_id=<id>＋尾随空格」匹配日志行；k27 撤字段后该行以 id 结尾（无尾随空格）致匹配超时、未落在具名断言（k27 首轮 PROBLEM assertion_hit=False，读数保留于 knives-r2-26.meta 之后首轮）。改为按空格切词后精确匹配字段 source_message_id=<id>（新旧格式均可命中），k27 复跑 RED_OK 红在 JOURNAL_MESSAGE_TYPE_MISSING。两具名测试修后隔离复跑 rc0（journal-text-refix.log／journal-media-refix.log）。此与 R2 CrossShape 胜者判定修正同类（测试侧缺陷、非产品缺陷、非纯负载）。
- 门（evidence/gates-r2-journal/，串行单 PG 链、env -i、GOMAXPROCS=2、-p 1、短 TMPDIR、pgtest 缓存 wrapper）：
  - go build ./... rc0（build.log）；两新测隔离 rc0（journal-text.log／journal-media.log，PG strict）。
  - openspec validate --all --strict rc0：104 passed, 0 failed（openspec.log；design.md 加性节「R2 返工与组长批准加性项」）。
  - 全 30 刀 RED_OK（knives.meta；R2 26 刀读数原样保留于 knives-r2-26.meta）。
  - 零暴露探针复跑（probes-r2-journal/probe.meta）：PATTERNS_OFF_EQ_MAIN／ON_EQ_OFF／REQUESTS_OFF_EQ_MAIN 全 True、PATTERN_COUNT=234（日志加性不改路由表）。
  - m8 整包 PG strict：含全 post/image/单图字节钉值（TestSlice1SingleImageBytesUnchanged）与两新 journal 测试均绿；唯一红格＝TestExternalSeatSenderReplyRoundTripPGAndHub（既有负载敏感观察 O-EXTSEAT-PG-DEADLOCK-LOAD 同形，详见下）。终跑（第二次整包复跑）rc0：ok internal/m8 2199.903s（internal-m8-full2.log，M8FULL2_RC=0，起 LOAD 14.82／止 13.03）；首跑 rc1 唯一红 extseat 见下，复跑转绿。
- extseat 负载敏感观察（O-EXTSEAT-PG-DEADLOCK-LOAD 同形复发，非本片引入）：本加性项产品差异仅日志 plumbing，extseat 路径（外部席位回程）零触碰。读数：候选整包首跑该格红（internal-m8-full.log，40P01／context deadline）；候选隔离 count=3 安静复跑 3/3 绿（extseat-iso2.log，rc0）；main 84e918116 同环境 count=3 对照 2/3（1 格 context deadline 红，extseat-main.log，rc1）⇒ main 同负载同形红、候选隔离绿，判负载敏感既有观察，不阻断本加性项。首轮隔离 count=3 亦曾红（extseat-iso.log，40P01），安静后转绿，负载敏感佐证。
- §15.5 其余门（RBT 双 profile／浏览器双引擎 108 套／PG 顺序升级／main-pin）读数维持有效：本加性项产品差异仅上述 4 文件日志 plumbing，helper／浏览器面／迁移／manifest 字节零触碰；m8 整包（含单图字节钉值）与零暴露探针已按新 tip 复跑。如复核要求全量重跑，按令补。
- 负载与盘：起 LOAD=12.28 12.08 12.10；m8 终跑 LOAD=13.03 12.99 13.28；df / 约 580G 空闲（㊿-补256 ≥100GB 满足）。

## 16. R3／R4 冻结设计实现调整（togpt60 R4 三项 PASS b81a232c，设计冻结 f36ccd2b；组长设计冻结令）

### 16.0 锚与范围
- 设计冻结 f36ccd2b（DESIGN §18／§19 为权威口径）；togpt60 R4 复核 PASS b81a232c。实现分支 qwen38mvb4/feishu-image-slice2-20261206，基 main 84e9181168d7db92a21eca2fdf4b994210ba312d（已为祖先，无需再并 main）。
- 实现提交 fbbf69a78（测试＋openspec）；产品热路径**零改动**（§19.5）：本调整仅落具名测试、撤修刀、并发矩阵格、迁移 7a／7b 断言与 openspec 场景，不改任何产品 .go／SQL／helper／前端。git diff 核：internal/store/sqlite.go、internal/m8/feishu_inbound_image.go、internal/identity/feishu_inbound_media.go、0127 SQL 对产品基线零差（刀变异后已 sha 核恢复）。
- 残余窗口口径：text→post 跨形状零双派发由既有 **L1 入站首见门**（message 主键 INSERT OR IGNORE）＋**L2 派发门**（control_task 主键 INSERT OR IGNORE＋RowsAffected）按构造保证，与飞书契约无关（§19.1 选项 b）。sticky 仅用于 stored 恢复收口（§18.2 feishuImageExistingDelivery），**不**承担 text→post 残余去重；k31「撤 sticky」刀由 R3-TEXT-01（撤 L1）＋R3-TEXT-02（撤 L2）替代（§19.4 注／§19.8）。

### 16.1 具名测试（探针提升为永久实现交付测试）
- internal/m8/feishu_r3_l1l2_ingress_test.go（新，纯 SQLite，真实 bus.NewDBQueue）：
  - P1 TestR3ProbeTextFirstPostSecondWSOneshot：text-first／post-second 同 id，WS 前缀路由 ⇒ 行=1、claim=1、首形状内容胜出、forward=1（CROSS_SHAPE_INGRESS_ONESHOT／WS_FORWARD_ONESHOT）。
  - P3 TestR3ProbeConcurrentCrossShapeOneClaim：跨形状并发 ⇒ 恰一认领一行（CROSS_SHAPE_CONCURRENT_CLAIMS）。
  - P4 TestR3ProbeReclaimControlGateWS：**真实租约到期**（回拨 processed_at 过 messageProcessingLease=5min＋真实 q.Dequeue 重取同行）三次重取（原样／变文／选择器形）⇒ forward 恒 1、返回缓存（RECLAIM_CONTROL_GATE_ONESHOT）。
  - P5 TestR3ProbeDistinctIDsBothDispatch：异 id 两笔均派发（非空泛阻断对照，DISTINCT_IDS_BOTH_DISPATCH）。
- internal/m8/feishu_r3_l1l2_media_test.go（新，imgFixture 媒体 rig，真实 PG）：
  - P2 TestR3ProbePostFirstTextSecondDeliveryOnce：post-first／text-second ⇒ binding=1、download=1、delivery=1、claim=1（POST_FIRST_TEXT_SECOND_DELIVERY_ONCE）。**R3-TEXT-04 见证扩展**：终态后再驱动一次周期 reconcile（同包调 reconcileFeishuImageBindings＋等 inflight 排空），复断言三计数不变——恢复环只触 pending／stored 行，dispatched 行不得重入下载／派发。
  - P6 TestR3ProbeTextFirstPostSecondNoBindingNoDownload：text-first／post-second，WS 前缀 ⇒ post 从未受理，binding=0、download=0、session_delivery=0、forward=1（TEXT_FIRST_POST_SECOND_NO_ACCEPT）。
- internal/m8/feishu_inbound_post_r2_test.go TestFeishuPostCrossShapeFirstWins：并发全对集 6 格（三形状｛单图 image／含图 post／零图 post=text｝两两×双方先到顺序）：image_x_post、post_x_image、post_x_text、text_x_post、**image_x_text、text_x_image（CROSS_SHAPE_SINGLE_X_ZEROIMG_POST，k31 R2 项1）**，每格 ONE_MESSAGE_ONE_FIRST_WIN。隔离复跑 6/6 PASS（xshape6.log，rc0）。
- internal/store/migrate/feishu_post_additive_test.go：
  - 既有 TestFeishuPost0127OldRowDefaults（行7，k25 目标不变）保留。
  - 新 TestFeishuPost0127OldSchemaUnchanged（行7a／7b，k31 R2 项2）：r4OldColumnSnapshot（0125 的 20 旧列 information_schema.columns column_name／data_type／is_nullable／column_default／ordinal_position 迁移前后逐字一致，OLD_COLUMN_SCHEMA_CHANGED）＋r4OldIndexSnapshot（pkey／msg／expiry 三旧索引 pg_indexes.indexdef 逐字比对，OLD_INDEX_SCHEMA_CHANGED）＋行为（重复三键插入⇒23505、旧行字节不变，OLD_INDEX_BEHAVIOR_CHANGED）。

### 16.2 撤修刀（6 把独立编号，全 RED_OK 红在具名业务断言，sha 核恢复；k27～k30 留 journal）
runner：evidence/knives/knives-runner.py（加性扩展 SQLITE 常量＋6 条目）；读数 evidence/knives/knives-fix.meta＋{kid}-red.log／{kid}-green.log。PG 刀绿色读数由恢复树官方 go1.22.2 隔离复跑生成（R3-TEXT-03／04、R4-MIG-01／02-green.log，rc0）；SQLite 刀绿色由 runner 自动复跑（GREEN_RESTORED rc0）。

| 刀 | 变异目标（产品锚） | 红断言（实际 fatal 串） | 设计概念名 | 目标测试 | red rc | green rc |
|---|---|---|---|---|---|---|
| R3-TEXT-01 | sqlite.go EnqueueMessage：INSERT OR IGNORE→OR REPLACE（撤 L1） | CROSS_SHAPE_SECOND_CLAIM | CROSS_SHAPE_INGRESS_ONESHOT | P1 | 1 | 0 |
| R3-TEXT-02 | sqlite.go EnqueueControlTask：if affected==0→if false&&affected==0（撤 L2 RowsAffected 门） | RECLAIM_FORWARD_REDISPATCH | RECLAIM_CONTROL_GATE_ONESHOT | P4 | 1 | 0 |
| R3-TEXT-03 | sqlite.go EnqueueMessage：INSERT OR IGNORE→OR REPLACE（撤 L1，媒体侧见证） | CROSS_SHAPE_SECOND_CLAIM | TEXT_FIRST_POST_SECOND_NO_ACCEPT | P6 | 1 | 0 |
| R3-TEXT-04 | identity RecoverableMediaBindings state 过滤＋image processFeishuImageBinding switch：纳入 dispatched（撤恢复环只触 pending／stored 约束） | POST_FIRST_TEXT_SECOND_DOWNLOAD_CHANGED | POST_FIRST_TEXT_SECOND_DELIVERY_ONCE（download=1 合取项） | P2 | 1 | 0 |
| R4-MIG-01 | 0127 SQL 追加 ALTER COLUMN state SET DEFAULT 'stored'（改旧列） | OLD_COLUMN_SCHEMA_CHANGED | 行7a | TestFeishuPost0127OldSchemaUnchanged | 1 | 0 |
| R4-MIG-02 | 0127 SQL 追加 DROP INDEX np_feishu_media_binding_expiry（改旧索引） | OLD_INDEX_SCHEMA_CHANGED | 行7b | TestFeishuPost0127OldSchemaUnchanged | 1 | 0 |

- R3-TEXT-01／03 共用 L1 变异锚（设计 §19.4「模拟绕过 L1」）：P1 见证入站侧（二次认领／forward），P6 见证媒体侧（post-second 被重认领⇒将受理／下载）；P6 首 fatal 为 CROSS_SHAPE_SECOND_CLAIM（入站重认领先于 binding／download 断言），映射设计概念 TEXT_FIRST_POST_SECOND_NO_ACCEPT。
- R3-TEXT-04 语义说明：撤恢复环 state 约束后，dispatched 行重入下载路径⇒download=2，红在 POST_FIRST_TEXT_SECOND_DELIVERY_ONCE 的 download=1 合取项；**delivery 本身仍=1**（L2 control_task 门恒持——§19.1 核心论点），故独立可观测违例是 re-download。P2 终态后第二次 reconcile 见证此约束必要性。
- 刀号独立：R3-TEXT-01～04、R4-MIG-01／02 不沿用 journal 已占 k27～k30，不与既有 k01～k26 混用（§19.4／§19.8）。

### 16.3 openspec（Requirement 先行）
- FIS2-003 增 R3 短句（跨 text/post 首见由 L1/L2 保证）＋新场景 **FIS2-S019 跨 text/post 形状首见**（L1／L2 门、恢复环只触 pending／stored、与飞书契约无关；CROSS_SHAPE_INGRESS_ONESHOT／WS_FORWARD_ONESHOT／TEXT_FIRST_POST_SECOND_NO_ACCEPT／RECLAIM_CONTROL_GATE_ONESHOT）。
- openspec validate --all --strict：**104 passed, 0 failed**（quick-validate.log；FIS2-003 要求文本 496 字符≤500）。

### 16.4 产品零差与认可部分不回退
- 产品热路径零改动（§19.5）：L1／L2 为既有平台行为（P1／P3／P4／P5 在 main 84e918116 同绿，设计探针已证），二片 post 钩子在入站门之下（P2／P6 证）。白名单、完整原始 content 证明、全角井号单点归一、0127 纯加性、单图字节不变（TestSlice1SingleImageBytesUnchanged）等认可部分零触碰。

### 16.5 门读数（串行单 PG 链、官方钉定工具链；原始日志 evidence/gates-r3r4/）
- 工具链（chain.meta 原文）：/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin/go，go version go1.22.2 linux/amd64，SHA256 0c400948a291e457233182eb257d63ce42d2adc1f66f2c871a4c4f4032d744f4。
- 首门链（SOURCE fbbf69a78，chain.meta）：起 2026-12-07T19:50:11Z LOAD 11.67 11.82 11.55、df 568G 空闲；止 21:25:47Z LOAD 13.15 11.35 11.10、df 566G。
  - build rc0（build.log）。
  - PG strict 整包（HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0、GOMAXPROCS=2、短 TMPDIR、剥继承 env）：internal/inboundimage rc0、internal/inboundpost rc0、internal/feishu rc0、internal/worker rc0、internal/store/migrate rc0（ok 473.611s，含 0127 旧行／旧 schema 断言）；internal/fileservice rc1（唯一红 TestFeishuMediaSweeperReclaimsExpired，§16.6 观察3）；internal/m8 rc1（两红：extseat 40P01＋sessiondiag 1s，§16.6 观察1／2；FAIL 2317.146s，其余全绿）。
  - openspec validate --all --strict rc0：104 passed, 0 failed（openspec.log、quick-validate.log）。
  - run-build-tests rc1（13 秒即止，rbt.log）：repo-boundary-gate 判据一棘轮 5→6——r3ExpireLease 测试辅助用裸 sql.Open 建库。**修复 e7618fe0e**：改经 repo.OpenSQLite＋repo.NewAccessCtx("test-team","r3-lease") 回拨租约，P4 真实 lease 到期语义不变；修后判据一回到 5、SystemCtx 17 持平、允许清单零自加（rbt-refix.log 首段原文）。
  - 浏览器双引擎全量 108 套 aggregate_rc=0（browser.log／browser.receipt；Chromium＋WebKit 各套具名 rc0，WebKit 经 wk-libs wrapper，env 按 r72 门口径）。
- 零暴露探针（probes-r3r4/probe.meta）：main 84e918116 vs 候选默认关 vs 候选双开关开——PATTERNS_OFF_EQ_MAIN=True、PATTERNS_ON_EQ_OFF=True、REQUESTS_OFF_EQ_MAIN=True、PATTERN_COUNT=234。默认关零新路由、开关不改路由表（post 钩子在入站门之下，无新路由；§19.5）。
- PG 顺序升级探针 rc0（probes-r3r4/pg-upgrade.log／meta）：空库 S2_PG_EMPTY applied=30 order=ledger-sorted；main 现网形状 S2_PG_SHAPE main=29→candidate=30，唯一增量 0127_feishu_inbound_post.sql。
- refix 链（SOURCE e7618fe0e，refix.meta，起 21:30:30Z LOAD 13.13）：
  - P4_FIXED_ISO rc0（p4-fixed-iso.log，修复后 P4 隔离）。
  - fileservice sweeper 隔离 ×3＝0／1／0＋整包隔离 rc0（fs-sweeper-iso1..3.log、fs-full-iso.log）。
  - extseat 隔离 ×3 全 0（extseat-iso1..3.log）；sessiondiag 隔离 ×3 全 0（sessiondiag-iso1..3.log）。
  - RBT_REFIX rc1（rbt-refix.log）：快闸全过（判据一=5、SystemCtx=17、tenant-isolation ⑩✓、HELPER_INVENTORY_OK files=119）；helper 双 profile 各 Ran 1627、failures=1——claude profile 红 test_blocked_deliver_is_aborted_before_next_dispatch（AssertionError: 'admission_unknown' != 'processed'），codex profile 红 test_admission_committed_before_deadline_wins（['queued','admission_unknown'] != ['queued','injected','processed']）；均属 O-ADMISSION-WINDOW 负载窗同形（§16.6 观察4）；set -e 中止致 Go 子集未跑到。
  - M8FULL_REFIX rc0（internal-m8-refix.log「ok 2340.361s」，止 LOAD 9.19）：extseat／sessiondiag 两瞬态在安静整包均未复发。
- main 对照（main-sweeper.meta）：main 84e918116 同环境 sweeper 隔离 ×5＝0／1／0／0／0，同形 flake 在 main 复现 ⇒ 非本件引入。
- admission 安静隔离 ×5（admission-iso-r3r4/admission.meta，SOURCE e7618fe0e，LOAD 10.11～10.18）：两 admission 用例（blocked_deliver＋committed_before_deadline_wins）合跑 ×5 全 rc0（iso1..5.log「Ran 2 tests OK」）。
- RBT2 完整复跑（rbt-refix2.log，起 22:33:00Z LOAD 10.17）：**RBT_REFIX2_RC=0**（22:51:30Z，止 LOAD 12.52 11.98 11.68）——快闸全过（判据一=5、SystemCtx=17）；helper 双 profile 各 Ran 1627 OK＋Ran 12 OK（HELPER_GATE_RESULT claude／codex 均 actual=1639=expected、rc0）；python 27 文件＋shell 2 全过；末行 BUILD_TESTS_OK helper_profiles=2 python=27 shell=2。O-ADMISSION-WINDOW 安静复跑闭合（与 r72 §10.1g RBT4 同口径）。

### 16.6 观察与归属（均具名、附原文与对照；不作新红放行）
1. **O-EXTSEAT-PG-DEADLOCK-LOAD**（既有，r72 登记）：首门链 m8 红 TestExternalSeatSenderReplyRoundTripPGAndHub（extseat_sender_e2e_test.go:186「ERROR: deadlock detected (SQLSTATE 40P01)」，internal-m8.log:1158）；隔离 ×3 绿、refix 安静整包绿。按 r72 裁定为观察不阻断；最终 tip 串行整门再出 40P01 即按裁定停报。
2. **O-M8-SESSIONDIAG-1S-LOAD**（既有）：TestSessionDiagnosticsRevokeAndShutdownReasons/revoked（session_diag_test.go:237「condition not met before timeout (1s): lifecycle reason」，internal-m8.log:5318）；隔离 ×3 绿、refix 整包绿。
3. **O-FEISHU-SWEEPER-200MS-LOAD**（新具名；既有 SLICE1 测试、非本件引入）：TestFeishuMediaSweeperReclaimsExpired（feishu_media_test.go:195「sweeper: context deadline exceeded」，200ms 上下文窗）。归属证据：internal/fileservice 对 main 84e918116 逐字节相同（git diff 空）；候选隔离 ×3＝0／1／0、整包隔离 rc0；main 同环境隔离 ×5＝0／1／0／0／0 同形复现 ⇒ 负载瞬态，登记观察。
4. **O-ADMISSION-WINDOW**（既有，r72 canonical）：RBT_REFIX 双 profile 各 1 红（§16.5 原文）。归属证据：helper 对 main 差异仅媒体面（app.py、claudeDriver.py、driver_adapter.py〔仅 _prepare_media_v2／_fit_media_frame_prefix 媒体段〕、feishu_media.py、test_feishu_media_post_v2.py）；test_dispatch_lifecycle.py 与 inbox_lifecycle.py 对 main 逐字节相同；安静隔离 ×5 全绿（LOAD≈10）；RBT2 完整复跑 rc0（双 profile 1639／1639，§16.5）⇒ 负载瞬态定性成立，观察不阻断。
5. 仓储边界修复记录：e7618fe0e 仅改测试辅助建库路径（r3ExpireLease），产品零改动；判据一棘轮恢复 5、SystemCtx 17 持平、允许清单零自加（rbt-refix.log 首段）。
