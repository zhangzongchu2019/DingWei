# 设计引用与实现决策

完整设计：qwen38mvb4/feishu-image-slice2-design-20261206 tip 1a5cff770（docs/design/feishu-image-slice2-20261206/DESIGN.md），组长核收、D-1～D-13 全部按推荐裁定。本变更不重复设计正文，只记录实现决策。

## 实现决策（按裁定）

- D-1 甲：parseSelector 入口把首个非空白字符的全角井号归一为半角；sessionName 内全角井号同拒。纯文字行为增量写进本 change 与发布说明。
- D-2：选择器只在抽取全文（含 title 首行）开头识别；中段井号不识别。
- D-3/D-4：超限/失败位置记 failed 占位；有文字即派发（文字＋成功图＋失败占位）；纯图全失败 terminal failed＋合并通知。
- D-5：post 统一要求 feishu_image_input_v2（含单图 post）；单图消息仍 v1。
- D-6：纯文字 post 同步改写 msg.Content 重入 Dispatch，无绑定；重放由 text 路径 msg.ID 去重兜住。
- D-7：DW_FEISHU_INBOUND_POST_ENABLED 默认关，须首片开关同开。
- D-8：0127 加性三列 kind/text_content/parts_json，默认值保持既有行语义；不改旧列旧索引。
- D-9：私有链路（无公共 URL）；「共享文件→链接」为业主心智模型映射。
- D-10：raw≤128KiB、抽取文本≤32KiB、4 位置、10MiB 总；单图沿首片校验。
- D-11：群聊 post 明确拒绝。
- D-12：渲染表（text/md/a/at/img/media/emotion/code_block/hr/未知）。
- D-13：控制命令 post 整条安全拒绝；探针复用既有纯解析函数＋roster 精确词＋系统路由关键词＋L1 命令规则，零执行；会话选择器不属命令。聚合周报类上下文关键词不入探针（来源校验与纯文字同链同身份，不构成绕过）。

## 关键结构

- manifest v2 canonical：{v:2,bot_channel_id,app_id,tenant,sender_open_id,message_id,event_id:"",content_sha,text_sha,source,locale,parts:[…]}；序列化沿首片（SetEscapeHTML(false)、声明序、去尾换行）；text_sha 对不含图片占位的纯抽取文本。
- parts_json 两阶段：受理骨架（position/image_key/status:pending）→Complete 一次性不可变终态；中途进度不落库，崩溃恢复整条重取。
- 分块授权：kind=post 时 manifest_sha==binding.ManifestSHA(v2)、asset_id∈stored parts、按 part file_id 取字节；其余核同首片。
- helper descriptor v2：env.Meta.feishu_media={"v":2,"manifest_sha":…,"parts":[…]}；logical_body_hash 已 v2 零改动；_resolved_media 已列表。

## B4 实现决策（helper v2 与合并上报）

- 取流：FeishuMediaClient.fetch_parts 逐 stored part 复用 v1 分块核（_fetch_asset），整条消息一次 tombstone（记录 asset_ids 列表）；v1 fetch 与 tombstone 字节语义不变。part 失败不中断其余 part；失败原因闭集映射 integrity（摘要/绑定不符）与 fetch_failed（其余）。
- 占位：_SUCCESS_PLACEHOLDER 正则泛化任意位置序号；failure_placeholder_at 只改写指定位次的成功占位，其余位次不动、无成功占位则正文不动。v1 failure_placeholder 字节不变。
- 闭集新增 frame_budget（前缀拟合装不下的 part）：helper MEDIA_FAILURE_REASONS 与 Hub handleFeishuMediaFailed 开关同步加性扩展；占位文案「超出单轮输入预算，请发送方分条发送」。
- resolver v2 返回（有序 records, [(position, reason)]）；逐 part cache.resolve＋sha/manifest_sha 核＋临期守卫；record 附 position/size。driver_adapter._prepare_media_v2 逐 part 租约、按位改写占位、合并上报（envelope feishu_media_failed 增 parts 明细，闭集 reason，不含 image_key/file_id/字节）。
- 帧预算前缀拟合在 adapter（_fit_media_frame_prefix）：保守估算＝64＋6×正文 UTF-8 字节＋每块 128＋4×ceil(size/3)；按位置顺序装入前缀，首个装不下者及其后全部记 frame_budget；驱动提交时仍做精确预算核（防御纵深，绝不拆轮）。claudeDriver 增类属性 feishu_frame_budget=CLAUDE_FRAME_BUDGET（8MiB，实测常量入证据）；codex localImage 走文件路径无此约束。
- Hub 合并通知：handleFeishuMediaFailed 对 kind=post 且 parts 明细合法（位次∈stored parts、reason 闭集、无重复）时发 feishuPostConsolidatedNotice（第N张＋原因）；明细非法回落通用通知；通知身份仍绑定派生、重复不重发。feishuPostReasonText 加性补 expired/unsupported/integrity/frame_budget 四个派发期原因文案，下载期映射不动。
- 逐 part 下载用绑定副本携带该 part 的 image_key（post 绑定行 ImageKey 为空串，复用 v1 下载重试/预算/token 逻辑）；同 key 共用下载与字节缓存不变。

## R2 返工与组长批准加性项（2026-12-07）

- F-FIS2-01/02/03 实现调整见交件 REPORT §15（设计 R2：设计分支 tip d133c1027，DESIGN.md §18 权威口径）；认可部分（白名单、完整原始 content 证明、全角井号单点归一、0127 纯加性）零改动。
- journal message_type 补记（组长 2026-12-07T04:0xZ 批准，纯加性日志，随返工一起做）：session route decision 日志追加 message_type 字段——活入站取 FeishuReply.MessageType，媒体收口派发取绑定 kind（image/post，旧行默认 image），非飞书信封记 -。仅日志输出变化：信封 meta、持久化字节、路由语义零改动。测试 TestFeishuJournalRouteDecisionRecordsMessageType／TestFeishuJournalMediaDispatchRecordsKind；撤修刀 k27～k30。
