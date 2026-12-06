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
