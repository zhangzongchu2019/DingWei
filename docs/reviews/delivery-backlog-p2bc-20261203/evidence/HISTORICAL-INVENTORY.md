# 已失败存量只读盘点方案

本单没有执行现网查询、复活或重发。仅以下只读方案交由运维使用获批的一致封存件；在线库若无零写读取通道就报告 UNKNOWN。不得因只读目的绕过既定通道限制。

使用只读、immutable 的一致 SQLite 封存件；需要完整配套 WAL 时先由运维封存，不能把正在变化的在线库直接 immutable 打开。设 `PRAGMA query_only=ON`，只聚合以下 SQL。不取正文、凭据、URL、投递或消息 ID。

```sql
SELECT state, COALESCE(last_error,''), COALESCE(ack_protocol,0),
       COUNT(*) AS rows,
       MIN(created_at) AS earliest, MAX(created_at) AS latest
FROM session_delivery
WHERE state='dead'
GROUP BY state, COALESCE(last_error,''), COALESCE(ack_protocol,0);
```

分别列出 delivery_expired、retry_exhausted、delivery_capability_unconfirmed_expired、queue_full 与其他原因；区分历史未知/旧协议与 ACKv2。未知状态不能推断模型未执行，历史 dead 不转 queued、不 bump generation、不发送新的失败通知。发送方明确选择重发时走既有新请求流程，提示可能已有执行结果，需要发送方先核对；P2d 撤回与新的批量重发界面均不在本单。

现有已提交通知 outbox 保持原 ID 与正常传输重试，不能把它解释成原业务自动重新入场。新 Hub 的 sweep 只保留原有真实 unsupported 的有限回补，不为三类已退休计时/次数原因制造新通知。

无 schema 变化。若回退到旧 Hub，旧进程可能重新按旧时间/次数规则终止仍在等待的行；因此数据可读不等于新等待承诺在旧版继续成立。回退由发布负责人裁定，本单不部署。
