# 加性迁移草案（未占号、未执行）

## 号段核对

基5c64fdb5与其产品源21952da1：SQLite文件末号0084，history原两件不变；identity PG末0119（全PG目录另有分域0200/0300/0400，不能把全目录max误作identity下号）。r64b现网账本为application83/history2/PG23，文件号不等于已应用数量。0083是FR1引用/guard，0084是未知条目；PG0118为FR1、0119为账号观察。raw/MIGRATION-INVENTORY.json逐文件可复核。

SQLite候选 `0085_external_send_result.sql`，只在实施前再次fetch当时main/各集成树、重核占用后取号，不在本件创建实际migrations文件。PG不加迁移，复用现有身份与FR1接口；不混进PG0120。新表在应用SQLite，不在history库；helper本地是自有DB旁表，与Hub0085无关。

## Hub草案

以下是设计SQL，未执行；时间统一UTC毫秒整数，来源身份由认证赋值。

```sql
CREATE TABLE external_send_result (
  sender_agent_id TEXT NOT NULL,
  owner_domain TEXT NOT NULL,
  sender_credential_hash TEXT NOT NULL,
  source_message_id TEXT NOT NULL CHECK(length(source_message_id)=32),
  job_id TEXT NOT NULL UNIQUE,
  request_digest TEXT NOT NULL CHECK(length(request_digest)=64),
  semantic_digest TEXT NOT NULL CHECK(length(semantic_digest)=64),
  key_version INTEGER NOT NULL,
  payload_hmac TEXT NOT NULL DEFAULT '',
  bot_channel TEXT NOT NULL DEFAULT '',
  app_id TEXT NOT NULL DEFAULT '',
  tenant_domain TEXT NOT NULL DEFAULT '',
  domain_epoch TEXT NOT NULL DEFAULT '',
  recipient TEXT NOT NULL DEFAULT '',
  chat_type TEXT NOT NULL DEFAULT '',
  fr1_intent_id TEXT NOT NULL DEFAULT '',
  state TEXT NOT NULL CHECK(state IN
    ('preparing','queued','sending','external_sent','rejected','unknown')),
  attempt_token TEXT NOT NULL DEFAULT '',
  external_message_id TEXT NOT NULL DEFAULT '',
  reason TEXT NOT NULL DEFAULT '',
  created_ms INTEGER NOT NULL,
  updated_ms INTEGER NOT NULL,
  send_started_ms INTEGER,
  api_returned_ms INTEGER,
  result_committed_ms INTEGER,
  result_expired INTEGER NOT NULL DEFAULT 0 CHECK(result_expired IN (0,1)),
  PRIMARY KEY(sender_agent_id,owner_domain,source_message_id),
  CHECK(state<>'sending' OR length(attempt_token)>0),
  CHECK(state<>'external_sent' OR length(external_message_id)>0 OR result_expired=1)
);
CREATE INDEX external_send_result_state_time
  ON external_send_result(state,updated_ms);
CREATE INDEX external_send_result_owner_time
  ON external_send_result(sender_agent_id,owner_domain,created_ms);
```

K、request_digest、semantic_digest、job_id创建后不可改；queued时scope/payload_HMAC必须完整，由仓储条件更新与测试保障。sending CAS必须where state=queued且attempt_token空，提交成功之后才准API。Complete必须比K/job/token/HMAC，terminal sent不可降级；错误分类限固定枚举，不保存原异常消息。加性表不删除或重写原message/session_delivery；不新增原表列（老INSERT明列字段也保持）。journal与message(job_id)入队同事务；现有Repository/AsyncDBQueue接口不足，新增窄事务方法，不能两次独立commit。保留FR1IntentID对照原列，PG和SQLite间只读补证不调用API。

Hub原生正常API响应落盘后，如FR1.Complete失败，B external_sent仍是API事实；FR1映射未知另记现有审计。若B结果落盘最终失败但API返回msg_id，允许将该同一次API事实交给FR1.Complete持久保存（不能再Send）；以后仅以确切job/intent/scope从PG补B。两者都没存成则unknown。未知不能由“message.status=done”或日志推定成功。

到期删除msg_id等详细结果前置同事务result_expired=1并保留K/request_digest/终态/attempt，永久禁止K复用；不删tombstone换容量。若保留期/隐私要求将来必须彻底删除身份索引，必须另做跨epoch拒旧ID方案并审，不在本单默删。磁盘/容量不足时拒新意图，不丢已接管的结果。实际迁移测试需覆盖约束、索引、事务失败与兼容老二进制读取。

## Helper旁表草案

```sql
CREATE TABLE IF NOT EXISTS outbound_external_result_v1 (
  request_id TEXT PRIMARY KEY,
  source_id TEXT NOT NULL UNIQUE,
  authenticated_sender_id TEXT NOT NULL,
  owner_domain TEXT NOT NULL,
  request_digest TEXT NOT NULL,
  state TEXT NOT NULL CHECK(state IN ('unknown','external_sent','rejected')),
  external_message_id TEXT NOT NULL DEFAULT '',
  reason TEXT NOT NULL DEFAULT '',
  observed_at REAL NOT NULL,
  result_version INTEGER NOT NULL DEFAULT 1 CHECK(result_version=1),
  CHECK(state<>'external_sent' OR length(external_message_id)>0)
);
```

旧outbound_external_request保持五列原结构，未知fence不作批量绑定/清理。读写结果必须同时核旁表source_id/request_digest与原fence、当前稳定sender/owner，不能只凭request_id。从旧fence写旁表不改变原fence，事务中冲突回滚。现有outbound_peer只反映最后认证Agent，不能用它为所有历史fence补身份。3.10/3.12sqlite的幂等建表必须实测；不用额外依赖。

## 新库／升级／回退验收

- 新临时Hub库迁移到含新表，旧表数据/账本一致；从r64b83/2/23及r64c同账本副本升级，应用预期84/history2/PG23（仅当0085最终获号且只有本迁移），重复启动零新增。
- 本地旧五列表装入sent/unknown/满额/跨actor合成样本，升级后旧表sha逻辑内容不变，原ID仍防重；旧helper连接同DB可继续固定5值INSERT，升级回来可查旁表结果。
- 回退Hub二进制前必须停出口、保留Bjournal、隔离B的queued/processing。以旧Claim/RecoverProcessing实测取不到B job，不能直接drop新表“回退”。此步骤需随正式运维方案独立复核，不在设计阶段执行。
- 迁移失败/磁盘满/只读库/COMMIT不明分别测，不能先写WS/API再建表；恢复后查询不重发。所有只在临时合成库，无现网SQL。
