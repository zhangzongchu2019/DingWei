# 飞书图片入站第二片

## Purpose

本变更把业主飞书私聊发来的 post 富文本（文字＋多图）按原身份与路由鉴权拆解、取图、私有保存并绑定一次投递，交给已验证可看图的席位；文字段中的 Agent 选择器（半角与全角井号）与纯文字路径同一授权与补全规则。目的是让 post 不再以原始 JSON 送达、选择器不再失效，同时不减弱任何原鉴权、内容摘要与通道边界。涉及 Hub 入站、绑定存储与 helper/驱动；不改变既有单图与 text 通道授权。

## ADDED Requirements

### Requirement: FIS2-001 post 解析与顺序保真
post MUST 按 content_v2 优先、无则 content 解析；locale 包装选 zh_cn 否则配置 locale 否则受支持排序首个，选定项进摘要。标签白名单（text/md/a/at/img/media/emotion/code_block/hr）按原顺序渲染，未知节点占位不下载不执行；md 只当文字不派生下载，链接不拉取。raw≤128KiB、抽取文本≤32KiB、节点有界，超限拒绝不截断。

#### Scenario: FIS2-S001 混合段顺序
- WHEN 文字与图片交替的 post 到达
- THEN 抽取文本保持原段落顺序，图片位置按出现编号

#### Scenario: FIS2-S002 超限拒绝
- WHEN raw 或抽取文本超限
- THEN 整条拒绝并提示，不截断不派发

### Requirement: FIS2-002 选择器全角归一与同一授权
parseSelector MUST 在入口把首个非空白字符的全角井号归一为半角，纯文字与 post 同规；sessionName 内全角井号同拒。选择器只在抽取全文（含 title）开头识别，中段不识别。授权与补全走既有 dispatchSelector/dispatchDefaultPersonalSession，不新增授权推导。行为增量：纯文字全角井号开头由默认会话改显式选择。

#### Scenario: FIS2-S003 全角选择器
- WHEN post 文字段以全角井号 Agent 开头
- THEN 命中显式目标，与半角同授权

#### Scenario: FIS2-S004 中段不识别
- WHEN 井号出现在正文中段
- THEN 不作选择器，走默认会话

### Requirement: FIS2-003 消息级绑定与 manifest v2
绑定表 SHALL 加性扩展 kind/text_content/parts_json（PG 0127）；单图行字节语义不变。manifest v2 canonical 绑定原身份与有序 parts；parts_json 受理骨架→Complete 一次不可变终态。重放 first-wins：同 message_id 换内容被忽略，不产生第二份清单或派发。

R2（F-FIS2-01）：每消息一行 SHALL 由统一 (bot_channel_id,message_id) 原子首见仲裁保证，覆盖单图、含图 post、零图 post 三形状，先于任何下载、绑定发布与文字派发；仲裁在绑定受理事务内原子完成，失败 fail-closed。零图 post SHALL 建终态仲裁行（parts=[]，同步 Complete 后收口派发，不挂 descriptor），不得绕过仲裁直接派发。重放查找 SHALL 按 (bot_channel_id,message_id)（不限 image_key）；单图正常路径字节不变。
R3：跨 text/post 首见由 L1/L2 门保证（S019）。

#### Scenario: FIS2-S005 换内容重放
- WHEN 同 message_id 以不同 content 重放
- THEN 忽略新内容，不二次派发

#### Scenario: FIS2-S006 单图不变
- WHEN 单图消息走首片路径
- THEN 绑定行与 manifest v1 字节不变

#### Scenario: FIS2-S015 跨形状并发首见仲裁
- WHEN 同 (bot,message) 以不同形状（单图×post、post×零图、零图×post）并发或先后受理，含第一笔尚未派发窗
- THEN 恰一绑定、一次不可变清单发布、下载仅计第一笔内容、恰一次业务派发（ONE_MESSAGE_ONE_FIRST_WIN）

#### Scenario: FIS2-S016 含图 pending 时纯文字重放不得先派发
- WHEN 含图 post 已受理仍在下载（pending），同 message_id 以零图 post 重放
- THEN 重放命中仲裁按既有行矩阵处理，重放文字零派发、零下载（TEXT_POST_REPLAY_REDISPATCH 负测）

#### Scenario: FIS2-S019 跨 text/post 形状首见
- WHEN 同 message_id 纯文字与 post（含图或零图）以任意先后顺序、并发或串行到达，或租约到期重取／变文／选择器形重投（冻结设计 f36ccd2b §19）
- THEN 由既有入站首见门（message 主键 INSERT OR IGNORE，L1）与派发门（control_task 主键 INSERT OR IGNORE＋RowsAffected，L2）保证：入站恰一行一认领、首形状内容胜出，业务派发恰一次（WS 前缀 forward 恒 1）；post 钩子位于入站门之下，text-first 时 post 零受理、零下载、零绑定、零 session_delivery；恢复环只触 pending/stored 媒体绑定行，不派发 text 形状/无绑定行。此保证与飞书事件契约无关（契约幂等仅为第二层佐证）。（CROSS_SHAPE_INGRESS_ONESHOT／WS_FORWARD_ONESHOT／TEXT_FIRST_POST_SECOND_NO_ACCEPT／RECLAIM_CONTROL_GATE_ONESHOT）

### Requirement: FIS2-004 多图取图与部分失败
每条 post MUST 位置≤4、累计≤10MiB；同 image_key 共用一次下载但位置与字节计数不去重。逐 part 有界取图（3 次/30s，整条硬顶 120s），超限/失败位置记闭集 reason。全部 part 定终态后一次不可变发布、一次派发；有文字即派发（文字＋成功图＋失败占位），纯图全失败 terminal failed＋合并通知。不自动补图。

#### Scenario: FIS2-S007 一图失败文字仍投
- WHEN 某图下载失败其余成功且有文字
- THEN 文字＋成功图＋该位置失败占位一次派发，合并通知列明

#### Scenario: FIS2-S008 超位置
- WHEN 图片位置超过 4
- THEN 第 5 起记 over_cap 不下载，占位明示

### Requirement: FIS2-005 v2 能力协商与驱动输入
post SHALL 统一要求 feishu_image_input_v2（含单图 post）；单图消息仍 v1。v1/无能力席位收 post 时不挂 meta，body＝文字＋各图不支持占位（文字保留）。helper resolver 逐 stored part 取流校验租约，驱动原生多图输入；帧预算按位置前缀拟合，装不下的 part 按失败占位改写并合并上报，绝不拆轮。

#### Scenario: FIS2-S009 v1 席位文字保留
- WHEN post 派往仅 v1 席位
- THEN 文字保留＋不支持占位，不送二进制

### Requirement: FIS2-006 分块逐片授权
kind=post 分块 MUST 核 manifest_sha==绑定 v2 摘要、asset_id∈stored parts、按该 part file_id 取字节；状态/有效期/席位绑定/active 核同首片。跨 part/跨消息/跨租户/跨代际一律拒，不存在拿一个 asset_id 读整条其它资源的推导。

#### Scenario: FIS2-S010 越权 asset 拒读
- WHEN 请求的 asset_id 不属该绑定 stored parts
- THEN 拒读，不回字节

### Requirement: FIS2-007 安全拒绝矩阵与零暴露
群聊 post、控制命令 post（D-13 探针，零下载零执行）、回复通道 post（透传四 text 硬门）MUST 按矩阵处理。开关 DW_FEISHU_INBOUND_POST_ENABLED 默认关且须首片开关同开；关时零新路由零行为变化（post 收首片拒绝）。任何 post MUST 要么派发（含占位）要么明确拒绝，不静默丢弃；证明门对完整原始 content，租户四标记适配负测。

#### Scenario: FIS2-S011 开关关零暴露
- WHEN post 开关未开
- THEN 注册表与 main 逐项相同，post 行为同首片拒绝

#### Scenario: FIS2-S012 控制命令拒绝
- WHEN post 文字为控制命令
- THEN 整条拒绝提示，零下载零执行

### Requirement: FIS2-008 幂等与恢复
同 message_id 重放 MUST 按矩阵：dispatched 静默、failed/expired 重发同一通知、pending/stored 续处理＋ack；永不重发。矩阵对既有行按 (bot_channel_id,message_id) 查（跨形状统一）。

R2（F-FIS2-02）：崩溃恢复 SHALL 仅对 pending 按骨架有界重取（中途进度不落库），最终恰一次 Complete；stored 终态 parts/manifest MUST 只读——零重下载、零再 Complete，先只读对账既有 delivery 再收口派发；dispatched/terminal 不重投。旧 Hub 回退扫到 post 行因 image_key 空得资源无效→failed 墓碑＋通知（方向安全，不重派不泄字节）。

#### Scenario: FIS2-S013 dispatched 重放静默
- WHEN 已派发 post 的同事件重放
- THEN 静默，不重下不重派不重通知

#### Scenario: FIS2-S017 崩溃窗 CW1（Complete 后／Dispatch 前）
- WHEN stored 行恢复（Complete 已提交、派发未发生）
- THEN 下载 spy=0、Complete 总数=1、业务 delivery=1（STORED_RECOVERY_DOWNLOAD_ZERO／COMPLETE_EXACTLY_ONCE／DELIVERY_EXACTLY_ONCE）

#### Scenario: FIS2-S018 崩溃窗 CW2（Dispatch 提交后／MarkMediaDispatched 前）
- WHEN stored 行恢复且既有 delivery 已存在
- THEN 只读对账命中、零再派发，delivery=1、下载 spy=0、Complete=1
