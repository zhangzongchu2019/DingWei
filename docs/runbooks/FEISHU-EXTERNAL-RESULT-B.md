# 飞书外发持久结果 B：上线与回退口径

本件是候选实现，不授权部署、真实飞书发送或升级任何席位。组长分配带 helper 的正式版本时恢复 root、Go、helper 同号；本次实现不占号。r64c 的 Hub-only helper 不可变承诺仍审计固定锚，不限制经批准的 B helper 修改。R64C-O1 只在正式同号发布且完成包装检查后解除；当前开发树仍禁止打 helper 发布包。

## 启用与兼容

Hub 缺省 `DW_EXTERNAL_SEND_RECEIPT_V1_ENABLED=0`。启用前核 dedicated Agent 认证、新平台身份库、原生 Gateway、可信 bot/app/tenant/epoch、WP_SECRET_KEY 与 SQLite 0085。沿用 `DW_FEISHU_REPLY_CHANNEL_DOMAINS_JSON`，不能把代理 custody ID 当飞书 msg_id。身份或 PG 不可达、域变更、签名不符时不回退为旧的不带栅栏外发。保留 FR1 的 PG fail-closed、HMAC 和物理发送守卫。

只有新 helper 请求能力才返回 B 能力。旧 helper 连新 Hub 保持旧一次性 unknown；新 helper 连旧 Hub 在握手超时后仍只发送一次，不重放已有 fence。协商成功后的目录/存储/权限失败不会通用降级。0.2.3.41 helper 的本地拒绝不可能被 Hub 修复；升级仍另待授权。

成功仅指飞书原生 API 返回非空 msg_id 且结果已 FULL 提交。`external_sent / feishu_api / api_accepted` 不等于真人已读；Agent 的 queued/delivery_id 与此无关。超时 unknown 用原 request_id 查 `send.py --status ID` 或 `dw_send_status`；查询不带正文，不做 Route/Enqueue/Send。过期、缺失、旧 unknown、Hub 不支持均不能自动重发、换新 ID 或靠同名席位猜身份。AMR 仍是旧业务语义，飞书出口 unknown 不表示正文提及的其它投递已撤销。

## 上限与保留

配置均有启动边界检查：MAX_RESULTS=65536（最多1000000）、MAX_PER_SENDER=4096、MAX_PENDING=256；变量前缀均为 `DW_EXTERNAL_SEND_`。另 QUERY_PER_SECOND=2（单连接，最多100）、MAX_WAITERS=32（最多128）。总上限包含永久 tombstone，满额失败关闭，不淘汰旧 unknown 以接新件。提高上限先核磁盘预算；不是自动扩容。

详细 B 结果保留30日。永久 tombstone 只有 SHA256键摘要与终态两列；没有正文、sender、owner、msg_id 或时间。只清理已退出旧物理队列的终态；原 message、history 和 SQLite 空闲页/WAL 的保留另按原策略，本件不声称法证擦除或整库立即缩小。helper 保留原五列 fence，结果旁表30日，删除旁表不授权重发旧 fence。

## 旧 Hub 回退：先隔离，后切旧进程

以下是后续获准维护窗口的步骤，本交件未执行现网操作：

1. 停止新增 B 准入，通知业务暂停发送。由有权 ops 停 Hub/worker，确认没有另一进程使用应用库，保留 stopped 状态及授权证据。单独关开关不足以证明旧 worker 安全；不得边运行边做隔离。
2. 对应用库及其 WAL、history、PG 与配置/密钥管理位置作配套受控备份，保留原 receipt；先在恢复副本演练。本件不复制凭据或上传快照。API 已接受的外部动作不能由数据库回滚撤销。
3. 保留 B schema、全部结果与永久 fence，不删除0085账目。以受审新树的 SQLite 离线脚本在指定应用库执行：`sqlite3 -bail "$APP_DB" < docs/runbooks/sql/feishu-external-result-b-offline-rollback.sql`。该脚本不调用 Migrate、不联网，FULL同步短事务内把 preparing/queued/sending 置 unknown，并将全部 B 旧队列行置 dead 或已确认者 done；最后查询必须为0。
4. 保存运行 rc、非敏感前后状态计数、脚本 SHA256、备份坐标；复核未决 B job 均不在旧 worker 可 Claim 集合。再按另行获准的流程启动旧 Hub。不要仅删 helper 的新旁表、不要使用 FailMessage 复活 B 行。旧 Hub 不解释 B 结果，故该阶段保持 unknown；重新上 B 后可查询保留的事实。
5. helper 回退保留原五列外发 fence 与新旁表；旧 helper 固定五列 INSERT 仍可运行，已有 fence 不被 step/run 重投。恢复整份旧数据库快照会丢失新 fence，可能再次执行外部动作；不得把此残余风险称为 exactly-once。需回滚双库到启用前快照时仍须保留外部动作账本并经组长另裁，不能靠数据库时间点推定飞书未收到。

Go 离线方法 `PrepareExternalSendRollback` 与 SQL 路径各有隔离测试；另用冻结 r64c 引擎真实 Migrate/RecoverProcessing/Claim 实跑，旧引擎只取得旧队列 canary。它们不构成自动停机或回退授权。

## 告警与统计

记录固定原因码/异常类型，不记录 token、正文、完整 open_id/union_id。新增 external API unknown 应告警并暂停人工自动补发思路。SLO 分母是独立事实证明 API 成功的 K，不能把只收到 msg_id 的幸存者当真实分母；响应丢失与成功返回后落盘前 unknown 分列。正常样本和强制故障样本分开，任意故障频率下≤1‰不能由此协议保证。现网滚动统计和三席真实发送/升级均需另获窗口；本件本地假 API 统计不是生产承诺。
