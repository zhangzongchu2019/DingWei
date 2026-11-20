# a2 锁序读码清单（S-EXTSEAT-DEDUP-A 名单外死锁定因，组长 21:16:35Z 令）

对象：TestExternalSeatSenderReplyRoundTripPGAndHub，r2 红在 extseat_sender_e2e_test.go:209
「MCP_LEN_EXACT_UTF8 automatic count=0 err=ERROR: deadlock detected (SQLSTATE 40P01)」，落点 seats.Wait。
锚：cand eebc1ffef（产品 ebea05157）；基线 5248e813。本清单为读码静态分析，DETAIL 原文以复现抓取为准（a1）。

## 一 夹具事实（排除项）
- 该格自建 DDL：0105＋0110＋0111＋0106＋0113＋0114＋identity schema（extseat_sender_e2e_test.go:34-60）。**不含 0116** ⇒ 本片新索引不在该格 PG 实例里，「索引改查询计划→锁序漂移」假设排除。
- IssueToken 仅在 setup 调一次（:84）；MCP_LEN 循环（:153-215）内无再签发/再认证 ⇒ 本片新代码（复用判定/cap 淘汰/审计）在死锁窗口内不执行。
- ph advisory 锁 pg_advisory_xact_lock(hashtextextended(ph,0))：基线 service.go:134 已有，HEAD :146 同句移位，非新增。
- 基线已有复用候选查询 FOR UPDATE OF s,a,u（旧键 ph＋short_name）；本片改键为 ph＋ORDER BY/LIMIT，锁类与 join 序（s,a,u）未变。
- create 路径 diff 无 routing_enabled/ag_code/np_extseat INSERT/UPDATE 改动（git diff 核）⇒ 席位状态与基线同形。
- inbox.go／send 路径／group_routing.go／identity/communication.go／tempgroup 相对基线零改动（git diff --name-only 核：extseat 仅 service.go/reauthenticate.go/dedup_pg_test.go）。

## 二 并发双方（该格内）
- T_test：测试主 goroutine 顺序调 seats.Send／ProjectOne／p.process(amrRouteJob)／seats.Wait／seats.Ack。
- T_bridge：sendLengthCLI（:348 起）起 unix socket 监听 **goroutine**（:366 go func），send.py CLI 进程经 IPC 桥调 v.hub.RouteEnvelope ⇒ 与主 goroutine 并发；CLI 进程退出后桥 goroutine 的路由事务可能仍在途，与下一轮 seats.Wait 重叠。
- 自动回程 replyToOrigin（reply_to_origin.go:44）在 p.process 内同步调路由；RouteEnvelope 对外部目标走 routedEnqueue。

## 三 各路径锁序（PG 行锁）
1. seats.Wait → presence → authTx（service.go:312）：
   load()：np_extseat_token 行 UPDATE（续期）→ np_extseat s JOIN np_agent a JOIN np_user u **FOR UPDATE OF s,a,u**（外部席＋其 agent＋owner user）
   → RecheckGroup：np_temp_group **FOR UPDATE OF g**（tempgroup/service.go:93/136）
   → checkLegacyGrant（group_routing.go:341）→ identity.AuthorizeCommunicationTx（communication.go:25）：
     np_agent a JOIN np_user u WHERE a.id IN (ext,int) **ORDER BY a.id FOR UPDATE OF a,u**（两端 agent 按 id 定序）
     → 外部席 np_extseat s JOIN np_external_principal p **FOR SHARE OF s,p**
     → 普通组 np_group g JOIN np_group_member s,t **FOR SHARE OF g,s,t**（AG 分支另核 np_temp_group）。
2. routedEnqueue（group_routing.go:234，hub→外部席）：np_extseat_inbox 读（无锁）→ RecheckCommunicationTx（communication.go:136）→ AuthorizeCommunicationTx（同上锁序：agent id 序→席 SHARE→组 SHARE）→ np_extseat 读（无锁）→ INSERT np_extseat_inbox。
3. 旧式 ext→int Send（inbox.go:20 起）：authTx（同 1）→ 内部目标 np_agent a JOIN np_user u FOR UPDATE OF a,u（:41）→ send_key 读 → INSERT inbox。
4. 旧式 int→ext Send（inbox.go:133 起）：外部席 s,a,u FOR UPDATE → RecheckGroup g FOR UPDATE → 源内部 agent a,u FOR UPDATE（:150）→ INSERT inbox。
5. claim/ack：np_extseat_inbox 单行 FOR UPDATE（inbox.go:249/350）；seen：UPDATE np_extseat last_seen_at（service.go:388）。

## 四 可能的环（全部由基线路径构成）
T_test（Wait/authTx）：先持 token 行＋s_ext,a_ext,u_zzc（join 序 s,a,u）＋g_ag UPDATE，后经 checkLegacyGrant 要 a_kimi（AuthorizeCommunicationTx 按 a.id 序）。
T_bridge（RouteEnvelope→routedEnqueue→AuthorizeCommunicationTx）：按 a.id 序先锁 a_kimi（若 a_kimi 排序在 a_ext 前），再要 a_ext/u_zzc（被 T_test 持）。
⇒ T_test 等 a_kimi（T_bridge 持）；T_bridge 等 u_zzc/a_ext（T_test 持）＝环。
communication.go:35 注释「两端的锁序固定，外部互发时不因相反的发送方向反转锁序」只固定了 AuthorizeCommunicationTx 内部两端顺序，未覆盖 authTx「先席后内部 agent」与它交叉的情形。
u_zzc 为外部席与内部 agent 共同 owner（夹具同主），是环的公共边。

## 五 本片关联评估（待 a1 DETAIL 证实/证伪）
- 死锁窗口内执行的路径（1/2/3/4/5）全部基线未改；本片新代码只在 setup 执行一次。
- 剩余可能影响：setup 期审计 INSERT/cap 计数使循环起步时序微移，暴露既有并发窗；属时序暴露而非新锁序。
- 结论倾向：既有并发窗（基线路径环），但按组长令以「本片引入」排查直到证伪——以 a1 DETAIL 原文与 a3 两锚读数为准；若 DETAIL 双方语句均落在上述基线路径且基线可复现 ⇒ 既有。

## 六 a1 复现证实（run-13，21:43:51Z，DETAIL-verbatim.txt）
环与第四节假设一致，DETAIL 双方语句逐字：
- T1＝load() FOR UPDATE OF t,s,a,u（持 token＋seat，要 np_agent tuple (0,2)）；
- T2＝AuthorizeCommunicationTx 外部席主体核 FOR SHARE OF s,p（前步已持两端 agent UPDATE，要 seat SHARE）。
失败点 Ack（:212 干净行号）；r2 为 Wait（:209）——同走 authTx/load。两语句均与基线逐字节同／零改动。
cand 复现率（合并）：×20 的 cand-15＋诊断循环 run-13＝2/33；base ×20 0/20，base 诊断循环进行中（求基线复现以证伪「本片引入」）。

## 七 T2 调用链定位（读码）
DETAIL 中 T2 停在 AuthorizeCommunicationTx 的席 SHARE 步、且已持两端 agent UPDATE ⇒ T2 事务在此之前无席 UPDATE 锁 ⇒ 排除 ProjectOne（outbox.go:44 先 FOR UPDATE OF s,a,u）；符合 routedEnqueue（group_routing.go:234：inbox 读无锁→RecheckCommunicationTx→AuthorizeCommunicationTx）。
routedEnqueue 由旧式 int→ext Send 分支（inbox.go:117 ExternalGroups/routed/useOrdinary）进入；hub 经 ExternalSeats 适配（m8/extseat.go）在会话投递 worker goroutine 异步送达外部席 ⇒ 与测试主 goroutine 的 Wait/Ack（authTx/load）并发。全链基线。

## 八 结论（a 收口）
base 诊断循环 base-run-24 复现（21:55:13Z）：T1＝ProjectOne 席锁（outbox.go:44），T2＝AuthorizeCommunicationTx 席 SHARE（与 cand 三例逐字同），同 np_agent tuple (0,2)。
合并：base 1/44（×20 0＋诊断 24 中 1）、cand 2/33（×20 1＋诊断 13 中 1）。两锚均复现 ⇒ 按组长三选一＝既有。
环双方语句全基线；本片代码不在窗口；夹具无 0116；格级唯一差异＝setup 审计 INSERT＋cap count SELECT。
诊断插桩两树均已 git checkout 还原（internal/ clean）。修法建议另立小单（统一锁序／readOnly），不在本片冻语义内改。
