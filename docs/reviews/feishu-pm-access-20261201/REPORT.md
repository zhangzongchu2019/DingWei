# 飞书 PM 联系人实现候选

任务 S-FEISHU-PM-ACCESS-IMPL-20261201，承办 coder56solzzc.zzc。基 r69 SOURCE 03884457bd78c862f9bb0d32c87cee37f43338bf；依据业主补233及设计669325d6。本件不部署、不推main，结论由独立复核给出。

## 行为与边界

- 默认开放，指定Agent的owner在 Console「Agent飞书联系人」选择自己的active Agent和已经核验的机器人域，生成确认码。随机128bit、32位hex，15分钟单次；15分钟兼顾人工转交操作时间与短期泄露窗口。每owner至多20个未到期码；每已验证PM每分钟20次绑定尝试。
- PM私聊该机器人发送 `#联系绑定 码`（支持全角＃）；成功即指定Agent的双向许可，不要求平台账号或Agent。owner不再二次确认、主动通知不另设试点，覆盖设计稿旧建议。确认码只存哈希；原生SDK/验签webhook生成独立内容与应用/租户/主体绑定证明，普通HTTP JSON不能自报为可信。FCS未核验身份域不支持新路径，不放宽旧原生守卫。
- 普通PM消息只在有效授权候选中选择：唯一默认、`#完整全名 内容`、持久粘滞。未授权者沿原「你的账号未绑定或已停用」提示；既有owner不因别人生成码或新grant而改变默认会话。主动认领/显式选择才进入联系人模式。PM引用回复本段明确提示另发新消息，不猜目标。
- Agent主动发送地址在本人联系人页面显示，形式 `ou_...#u_owner#机器人名`；reply-to-origin使用原持久delivery的精确PM及原grant，不借“最近PM”猜测。授权即双向；所有Agent原始飞书地址、来源覆盖和AMR渠道目标在最终收件人处统一守卫，保留owner和原合法同编组来源。
- 每次实际Hub-to-helper投递重核当前grant与目标稳定ID。撤销提交后不再新增准入；已准入/在网络中的请求或helper已经接受的内容不能承诺召回。重认领为新grant，旧排队内容不借新许可复活，也不能借后来取得的owner/编组权绕过原grant；新发起的独立合法操作仍沿旧权限。Agent/owner/已链接平台成员停用均拒绝新联系人业务。

## 持久化与回退

PG加性迁移 `0122_feishu_contacts.sql` 新增六张联系人表：邀请、授权、选择、入站冻结、专用outbox、元数据审计。无存量隐式授权。迁移号避开其他候选已用0120。旧冻结迁移未改。schema helper与冻结DDL形状由整包测试核对。

与设计稿PG+SQLite payload桥相比，本实现将联系人出站payload与权限/审计置于同一PG事务，单独worker消费；旧普通writer看不到它。物理调用前先提交单次准入，再调用一次API；超时、崩溃或提交未知不另开物理重试。准入时清除PG正文，仅本次worker持有；未处理排队上限7天，过期拒绝。原helper协商收据沿原request/source ID，联系人结果从专用PG记录投影；SQLite保留原结果栅栏，不创建普通发送payload。

入站在PG冻结原授权和内容摘要；SQLite delivery ID由原grant和消息ID确定，重启/重试不改投或覆盖新的粘滞。普通可信证明复用内部 `feishu_reply_json` 载体中的新字段，保留原FR1缺省nil语义，客户端JSON不携带证明。绑定码按解码后的JSON叶子识别与脱敏，Unicode转义/全角命令同样覆盖；只有完整绑定命令在既有内存敏感副本中供当次消费，普通引用不恢复原码。SQLite及持久输出脱敏；临时副本丢失后拒绝绑定。

应急：`WP_FEISHU_CONTACTS_ENABLED=0`（亦支持false/off）关闭新绑定、联系人入站与出站准入，默认未设置为开启；不关闭原owner/原合法编组路由。不明值按关闭处理。使用已有原生机器人应用/租户/域配置与每次CheckDomain；不依赖FR1捕获开关，也无逐席试点名单。

回退先关闭联系人准入并按常规排空/停止worker，再换旧二进制；保留六张表、专用队列与准入/unknown墓碑，不drop或重发。旧普通writer不消费专用PG队列；旧版本不能提供联系人功能。无helper代码或既有握手/VERSION改动；投递Meta新增Hub使用的fpm_grant状态绑定标识，helper沿用现有透传，不把它视为授权凭据。

审计仅存动作、操作者/主体不可逆摘要、内部grant/invite ID、方向和准入/结果时刻，不存码、正文或完整open_id；审计以摘要加 grant 关联可追溯 open_id，不以明文列存放。Console自己的授权管理可查看精确发送地址；这不授予全站目录、Console/View/MCP账号或其他Agent权限。

## 验证

产品及常驻测试 SOURCE：`8501d6a8743b06c0877c5f7ba0b90b9e2e6e8e17`，tree `0d5c37732c540cd04998aad888f5e5ecb1f0f7b4`。所有最终整门在该提交的独立工作树运行，启动时无已跟踪改动；显式 SOURCE/SOURCE_COMMIT，官方 Go 1.22.2，隔离 HOME/短 TMPDIR/本地 PG，剥掉继承 SH_/DINGWEI_ 环境。每门先留 df。相关浏览器运行中暂生 `.esc.err`，不属于源码修改，保留原 status_after 不改写为干净。

撤修驱动另在 `57802ecca45cbf1afba4728a898d0111030d688a`，脚本 SHA256 `94ecd74e64d161335281faca5ac8f5dd3aec17ea21e5828d06bb2acb54e3a841`；通过 `--source 8501d6a8743b06c0877c5f7ba0b90b9e2e6e8e17` 锁定被测源码，与 driver_source 分开记录。8501d6a8 之后非文档变更仅此驱动：让专用 outbox 刀同时撤掉回程与主动两入口，修正驱动寻找的业务断言，并记录驱动与被测版本。没有改变被测产品或常驻测试来借用旧门。

以下是本机候选读数，不作自行验收。实际 PG、Hub、持久队列、WebSocket/ACK/收据查询、异步入站流水线及 Console HTML 均在本机隔离运行；飞书发送为可观察替身，未连接真实机器人/租户，不能据此宣称真实飞书交互已验收。

## 失败记录与证据口径

原始完成日志按 `evidence/{phase}/{label}/` 保存 START/RUN/df/raw（无损 gzip，mtime=0），每轮起止、源码、返回码、工作树状态见 RUN-INDEX.json；SHA256SUMS 覆盖证据文件。旧轮次不替代最终 SOURCE 的门。

- 初期诊断存在夹具命名冲突、枚举/上下文键错误、AMR 大小写席位夹具未归一化、假映射未初始化、状态查询消息类型拼错。修正后重跑；原失败不删。
- 初期产品持锁期间同步投递重入同一 PG 锁，已改为准入和审计提交后再执行回调，实际写 WS 前重核。长等诊断只终止本席拥有的测试进程并留栈，未接触现网进程。
- 最早整门分别红在 m8 claim-client 与 cmd 空库入口的迁移号硬编码列表：新增0122后旧列表漏项。只补准确迁移列表、计数及具名校验，旧冻结迁移原文不改。历史 260→d21 的源码等价清单明确只是该两提交间证据，不用于最终850的证明。
- 审计首刀只吞 SQL 错误时，PG事务仍处于 aborted 并回滚，未能撤掉保护，故没有业务红，不计有效刀。后改为真的撤掉审计 INSERT，断言识别授权未按审计失败关闭。
- 补出原授权撤销后不得借后来新增编组权限回程的常驻回归；修复冻结 grant 在 owner/group 例外之前检查。新独立操作仍可用既有合法权限。
- JSON Unicode转义形式的绑定码，旧字符串脱敏确实漏存；普通消息引用绑定码还可能恢复明文。新增断言先红，850改为解码叶子后脱敏，并只对完整绑定命令保留当次内存副本。原红绿日志都留。
- 旧撤修驱动在新增冻结回程分支后只切到第一处专用 outbox：红在 `FPM_RTO_NOT_SENT`，却寻找 `FPM_AGENT_TO_PM_NOT_QUEUED`。属于驱动定位错误，不计最终有效刀；旧失败保留，修驱动后对同一850源码重跑完整矩阵及正向控制。

最终逐名 SKIP 及前邻原因见 `m8-pg-strict-850-SKIPS.txt`、`workpulse-pg-strict-850-SKIPS.txt`。这些是旧测试要求独立旧二进制、真实 CLI/外部环境或专用进程矩阵等的显式跳过，不伪记通过；本单 FPM 测试不跳过。没有真实飞书租户端验收，也未执行旧二进制回退演练；这里只提供加性迁移与停止准入、保留专用队列的回退方案，待复核/发布席执行。

## 最终 SOURCE 验证读数

| 门 | 实际读数 | 日志 |
| --- | --- | --- |
| run-build-tests | rc0；Claude/Codex 各1382＝1370＋12，inventory101；helper_profiles=2、python=27、shell=2 | evidence/pmverified/canonical-build/raw.log.gz |
| cmd/workpulse 整包 PG strict | rc0；顶层199 PASS；含子项326 PASS、8 SKIP、0 FAIL（1包） | evidence/pmverified/workpulse-pg-strict/raw.log.gz |
| 联系人浏览器 | rc0；Chromium141与WebKit26.6，生成码、使用说明、自有目标、撤销、旧码清空、XSS格通过 | evidence/pmverified/contacts-browser/raw.log.gz |
| 相关浏览器 | 4套件全部rc0：Console、mobile、Feishu account（双引擎）、R14 sticky | evidence/pmverified/related-browser/raw.log.gz |
| redact/bus/feishu 整包 | rc0，含JSON转义绑定码、引用内容不恢复的新增常驻格 | evidence/pmverified/transport/raw.log.gz |
| OpenSpec --all --strict | rc0，79 passed／0 failed | evidence/pmverified/strict/raw.log.gz |

m8 PG整包与最终17刀也已完成，见下表。PG strict显式设置 HUB_TEST_PG_STRICT=1、HUB_TEST_PG_SKIP_OK=0；未将环境缺失绕过为绿。浏览器 API 使用本机夹具，后端授权另用真PG/Hub/WS测试验证。

| 补充门 | 实际读数 | 日志 |
| --- | --- | --- |
| internal/m8 整包 PG strict | rc0；顶层1095 PASS；含子项1882 PASS、29 SKIP、0 FAIL（1包）；09:04:50～09:15:42Z | evidence/pmverified/m8-pg-strict/raw.log.gz |
| 最终撤修矩阵 | 17/17红在具名业务断言；先跑真PG/Hub正向控制和双引擎UI正向控制均rc0，再逐刀；无编译或依赖红冒充 | evidence/final850-mutations/MATRIX.json.gz 及每刀.log.gz |

上述两PG包合计2208 PASS、37 SKIP、0 FAIL（含子项），顶层1294 PASS；包数是2，不把子项数说成包数。transport为55 PASS、1 SKIP、0 FAIL（含子项，42个顶层PASS），该SKIP是TestReceiverPinnedSDKProcess专用进程回收夹具，须单跑并设HLC_PINNED_SDK_PROCESS=1，见原日志；本单不接真实租户。

17刀依次撤掉：过期、单次使用、租户绑定、目标active、owner范围、撤销、审计原子性、物理单次准入、当前来源证明、最终收件人覆盖守卫、内容摘要、码持久脱敏、专用outbox、入站来源冻结、原grant不能借后来编组权、绑定尝试节流、Console使用指令。每刀的命令、断言、起止、rc、source与driver_hash均在MATRIX。旧驱动失败与早期16刀仅为历史记录，不计这17刀。

## 交付与使用

仓库 `ssh://git@git.code.tencent.com/wego-ai/dingwei.git`，分支 `coder56solzzc/feishu-pm-access-20261201`。产品/常驻测试 SOURCE 与 tree 见上文；最终交件tip包含驱动及文档/证据尾提交，精确tip、tree、ls-remote原行在交件信中提供，避免文档自引用提交号。基03884457仅追加，不合入main、不更改VERSION或helper、不部署。

owner进入Console的「Agent飞书联系人」页面，选择自己的active Agent与已验证机器人，生成并私下转交确认码和命令。PM在同租户同一机器人私聊使用命令，成功后可直接发消息；多个授权时用 `#Agent完整全名 内容` 选择目标，选择后粘滞。Agent要主动发送时使用该owner管理页列出的精确地址，不在客户端模糊补全open_id。owner撤销后，新入站/出站及未准入队列立即拒；已经执行中的外部请求不保证召回。PM不因此获得平台账号、Console或其他Agent访问权。

无现网操作、制包或二进制上传。本候选由独立复核决定，不以本机门替代最终验收。

## 2026-12-01新基线交件入口

本文件以上是旧038基的850源码历史；最新r69.1基34e85549的候选见[R691-REBASE.md](R691-REBASE.md)。产品/常驻测试SOURCE acc84f98，所选新门已重跑，不把旧基交件当成新基交件。原分支仅追加，无部署/main。
