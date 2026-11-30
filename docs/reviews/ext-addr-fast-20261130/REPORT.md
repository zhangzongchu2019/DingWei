# S-EXT-ADDR-FAST-20261130 候选交件

## 坐标与范围

基线 main `edb83a8345e4599caf938b65c36b38e453fdd9fd`；被完整门检验的 SOURCE `3aaea08e2b7042a08c5c4ff715c08808fe3249fb`，tree `ce561e8a7f18996ac205631ca4d06f701bf5fd44`。分支 `coder56solzzc/ext-addr-fast-20261130`。最终证据提交只追加报告、原始读数和 OpenSpec 状态；产品、测试、构建清单与 SOURCE 字节相同。本报告不自验收、不部署、不推 main，不安装或重启 helper。原完整版候选 f2ed4478 保持冻结。

产品只改 helper 三处：新增 external_target_fast.py；outbound_recovery.py 接入；outbound_queue.py 允许已解析的稳定绑定进入原有事务。另增加一份测试文件，以及两个测试清单计数文件。Hub、协议、VERSION 不改。

## 行为与授权边界

旧精确目标/内部目标/已有 request_id 重放先走原队列路径；旧路径未找到时，新函数只扫描该 helper 当前经过 nonce、连接、来源校验的 outbound_capabilities.targets，且仅接纳外部公开全名语法。它不查在线清单、全局目录或网络，不写 alias 表，不改变 update_peer、aliases 前两项和 INSERT OR REPLACE。正文入队前绑定稳定 agent_id 和实际完整全名，回执 to 回显实际全名；同 request_id 仍按原输入摘要幂等，断线后的旧请求不重新选人。

精确四形态：`lbla_AG13.ex1823fae7c81648`、点号前完整短名 `lbla_AG13`、编组号 `AG13`、目录的 display_name。ASCII 地址大小写沿用不敏感比较；显示名 NFC 后精确比较。`lbla` 不是短名，不做前缀、子串或模糊匹配。相同 ID/全名重复行合并，多个绑定一律 target_ambiguous，只列有权全名候选（最多32条并报告总数/截断标记）；新别名零命中 target_not_found。已有完整全名路径及其失败码保持原状，例如不存在的旧完整全名仍是 target_identity_unavailable，未改成新别名错误码。

当前基线 Hub 的目录不含 display_name，因此现网只升级 helper 时，显示名输入会 target_not_found；不能用不存在的字段宣称已解决显示名。测试的显示名来自合成的已认证目录。另交可选 `ext-addr-fast-display-20261130` 分支，只在已有授权外部目录行增加 display_name；由组长决定是否同轮换 Hub，不阻塞本分支。

内部目标仍由旧路径决定，已存在的内部精确别名优先；本切片不新增内部短名/前缀解析。显式飞书 #/@ 地址保持原分类。Hub 最终路由/ConsentGuard 未改，helper 目录不是新授权来源，撤权后仍由原 Hub 判定，不新增离线永久授权。

## 真测试与撤修

新文件13个根测试，覆盖四形态唯一命中；同短名、同显示名、同 AG 歧义；目录外同名不命中；内部条目不进入新解析；字段缺失和前缀拒绝；未配对 EX 名称；真实 SQLite 绑定/回显与 alias 表逐行不变；全名离线和内部旧路径；断线重放不换人；已知内部别名不变；真实 Unix IPC 经 send_dingwei.ipc_send 各四形态。旧 outbound 测试73例恢复为绿。

固定 SOURCE 撤修驱动11次全部 rc1 且命中业务 AssertionError：去全名、去短名、去 AG、去显示名、绕过唯一性、向授权目录投影注入无权见证行、接纳内部条目、放开前缀、绕过旧全名路径、绕过内部路径、写入别名表。旧全名/内部两次使用同一个删旧路径变更，分别验证两个业务断言，不算两个独立保护实现。目录外刀是故意替换输入源的越界见证，不宣称实现存在全局查询 API。原始 mutant 文本、rc、断言输出均在 evidence 中；没有把编译失败或依赖失败算红。

开发过程的真实失败也原样保留：初版夹具 request_id 含非法字符；初版接线改变了旧完整全名失败码，旧测试检出后恢复兼容；没有删除或放松原断言。

## 门与证据

|门|SOURCE/结果|读数|
|---|---|---|
|run-build-tests|3aaea08e，rc0，2026-11-30T17:24:58.246745+00:00～2026-11-30T17:35:44.809957+00:00|helper Claude/Codex 各1381，101文件；python27入口、shell2；Python执行合计3078（重复配置执行数，非独立用例数）|
|固定SOURCE撤修|3aaea08e，驱动rc0|11/11业务断言红|
|OpenSpec all strict|3aaea08e，rc0|74 passed / 0 failed|
|新增专项|开发态末轮rc0；同源码由固定SOURCE整门复验|13根测试，含真实Unix IPC|
|原outbound专项|开发态修后rc0；同源码由固定SOURCE整门复验|73例|

构建结束 BUILD_TESTS_OK，固定SOURCE门前后工作区均为空，df原文在同目录。原始输出未出现 unittest 跳过汇总或 Go 的 --- SKIP；bridge resubscribe skipped 是事件去重计数，不是测试跳过。本单四形态/授权/撤修验收均执行。主分支不改Hub，按本切片要求无需额外Hub整包门。

所有门用环境白名单，显式隔离 HOME、WP_DB_PATH、WP_ADDR、WP_INTERNAL_ADDR、短 TMPDIR，剥继承 SH_/DINGWEI_；本机临时 PG/SQLite/IPC，无生产访问、无真实 LLM。每门 START/RUN 元数据记录 SOURCE、起止、dirty、rc，开门前 df 原文留存。SHA256SUMS 覆盖 evidence 全部文件；没有凭据或环境值转储。

## 版本位与升级包建议

本改动不改变 A/B 协议兼容位，建议按 D 修订位发布；相对基线0.2.3.50，可建议0.2.3.51，但该槽位是否已被 r69 预留必须由发布负责人核定，不能自行占用。源码 VERSION 本单保持0.2.3.50；正式包由发布单统一同步版本位置，并从获准的不可变提交生成。

沿用 tools/sessionhelper/package_release.py 的 Git 对象白名单打包：sessionhelper/*.py（包含新 external_target_fast.py 和 queue/recovery）、requirements-runtime.lock、bootstrap.py、package_release.py、update_launcher/guard.py、launcher_main.py、mcp_forwarder.py，包内带 MANIFEST.json 与 SHA256SUMS。沿用其凭据/私态排除与扫描测试；不打包任何席位 key、token、.env、私有配置、HOME、SQLite/ledger/outbox/inbox、调用日志、历史、socket、锁、缓存或虚拟环境。席位原私态由既有升级器原地保留，不复制进包。本单只给 Git 坐标和包内容建议，没有制作、上传或安装升级包；发布与逐席启用另排。
