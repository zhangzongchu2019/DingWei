# 源码勘验与改动面

以下行号均相对基5c64fdb5；逐文件blob/SHA见raw/SOURCE-ANCHORS.json。只读结论，尚未修改。库内已读主规格 helper-outbound-recovery、feishu-reply-route、feishu-return-address 的 context/spec；本件把 SL-009“始终unknown”扩为显式协商后的可查结果，原无协商路径保留。

| 位置 | 实际现状 | B计划触点 |
|---|---|---|
| outbound_queue.py:63–65,108–171,228–236 | 五列外部fence；ou_/oc_两/三段形状；本地digest；固定unknown；固定五值INSERT | 旁表、结果事务/单调性；旧表不改；满额不淘汰未知 |
| outbound_recovery.py:39–87 | external先分流；frame.id=source_id；ws.send一次，5秒后仍unknown | 注册pending、协商分支、查询；不能加入Agent重投step |
| outbound_recovery.py:89–214 | writer flock、generation撤权、CAS与发送前守卫 | 保持已有PY310生命周期；测试锁/退出/三轮取消仍过 |
| outbound_receipt.py:36–49,93–183 | capnonce、WS与owner核；Agentqueued回执、delivery查询；finally清理 | 独立B能力/nonce/pending/查询；不扩大Agentqueued成功语义 |
| app.py:377–395,843–864,932–975,1018 | IPC共用recovery；cap请求；先broker.receive再inbox | 新cap字段、断线abort与control分派；不改CLI driver |
| send_dingwei.py:215–228,252–259 | checked_outcome仅两种accepted；unknown rc2 | external_sent受限白名单+msg_id，IPC/MCP透传；非成功不改成sent |
| hub.go:280–315,1445–1471 | metricsAgentID专属凭据设置；认证From重写；ready门非强身份 | 只用c稳定认证域，重认证/撤权现核 |
| internal/m8/outbound_receipt.go:29–110 | 现confirmedOutbound禁止外部地址；cap Agent目录域 | B独立handler/cap，不给外部套Agent回执标记 |
| hub.go:5276–5330 | resolvebot/render→prepareFeishuReply→Outbound.Enqueue；尚无API结果 | B受信准入ctx、job_id、窄原子journal+message提交 |
| internal/m8/feishu_reply_route.go:21–83 | FR1 PG prepare发生在Enqueue前；失败即返 | 保留全部门；跨库失败只补账不物理重投 |
| cmd/workpulse/main.go:1134–1177 | FR1.Send受管分支；普通Gateway.Send失败Fail，Ack错误当前忽略 | B持久CAS；回调API返回立即结果提交；Ack失败只收敛 |
| internal/store/sqlite.go:2045–2095,2121–2168,2622–2639 | INSERT OR IGNORE；processing租约回收；Fail最多3次；RecoverProcessing重排 | 新原子接口/旁表；不把旧status当B单次发送许可 |
| internal/bus/dbqueue.go:25–55；async_dbqueue.go:118–143 | Enqueue可能仅内存批次；Ack/Fail委托仓储 | B入队必须真同库提交，不用内存接受冒充持久 |
| internal/feishureply/controller.go:80–168 | FR1 Begin先落PG；物理Send一次；Complete只重试落盘 | 复用guard与单次回调；B API证据先落盘，不把B覆盖成FR1映射确认 |
| internal/feishu/feishu.go:31–42,277–314 | Gateway.Send返回msg_id；普通Send不设置uuid | 新B只原生确认，不依赖未证明的飞书幂等uuid |
| internal/feishu/proxygateway.go:29–64,sendCustody | RequestID分支返回outbound_id，是托管凭证 | 不将其计external_sent，不在B启用域 |
| internal/version/helper_0233_test.go:16–104 | Hub-only helper原字节门、固定.46/.45版本例外与lock hash | D-B01先核再改，不能悄悄跳门；当前零改 |

SDK为go.mod锁定larksuite/oapi-sdk-go/v3 v3.9.7；本机modulecache core/httptransport.go:191–214、260–341只在dial失败或明确token-invalid应答时内部最多两轮，非dial网络错即返回。实现正式fake HTTP测试须分别注入dial、401/token-invalid、成功但回包丢失，记录物理HTTP次数；不据函数调用数假装一次HTTP。正文/密钥/token不入日志。本件未做真实飞书网络验证，未证明API支持本业务的全局幂等。

tools/sessionhelper/sessionhelper/mcp_shim.py:175,311,753共用checked_outcome并按unknown/definitive_failure设置isError，需保留真实MCP透传测试，不能仅CLI打印绿。caller日志/清理仍在send_dingwei.py:100–214，--status直接IPC不新建caller意图。

cmd/workpulse/feishu_reply_route.go:19–103与internal/feishureply/types.go:29–103给出已有可信app/tenant/epoch配置及native校验，B不能以客户端tenant替代；复用时须与FR1 Enabled/粘滞开关解耦。

## 并发锁顺序

Hub认证/会话快照只短持h.mu，释放后再取K准入串行器；SQLite事务不持h.mu也不跨PG/Gateway/WS。worker先B CAS短事务，释放后FR1 PG Begin与domain核验，再API，再SQLite结果短事务，最后FR1 Complete/Ack/WS；本地DB事务不得await网络或broker锁。并发同K、反向两个sender、连接换代/撤权、清理与结果提交各加屏障用例；超时均有限，死锁列复核必查。
