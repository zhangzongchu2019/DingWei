# cutoff 读法只读勘察记录（S-C5-ARCHIVE，组长 14:44:07Z 口径）

时刻：2026-11-19T15:22:23Z；工作树 /tmp/wt-c5-archive＝基线 5248e813＋设计提交 ca5a37fa（本次修订前）。只读，未改产品、未碰现网库。

## 结论速览

1. 资格门可纯 Hub 精确读：session_endpoint.version（0028 加列）＝末次活跃连接自报版本，断线保留。
2. Hub 驱动升级（helper-update/v1）有持久版本绑定时刻：audit_log helper_update_confirmed（ts＋target 列 detail.agent_id/release_id→catalog.Version）。
3. 手工升级的「首次 .41 连接时刻」Hub 库无持久记录⇒取宿主 launcher 捕获的 helper 连接日志首条 .41 行；PM05 待组长裁。

## 关键命令与命中（基线树）

- rg -ln "helper_version|HelperVersion|helperVersion" --type go ⇒ 仅 internal/version/version_test.go（无关）；rg -n "helper_version" internal/ ⇒ 0 命中（Hub 不消费 capabilities.helper_version）。
- session_endpoint 列：0003 建表（key_id,session_name,last_seen_at,active,mirror_*）；0005 client_ip；0009 tool/model；0010 full_session_name；0011 owner_key；0014 producer/target_group；0016/0017 no_directory*；0026 conn_seq；0028 version；0032 delivery_ack_v1。无连接历史表（0001～0077 全列核对）。
- 写路径：hub.go:1052／agent_ws.go:102 取 version 查询参数；hub.go:1167 注册（Active:true,Version:clientVersion,LastSeenAt:now）→hub.go:1599 registerSessionEndpoint→sqlite.go:3789 UpsertSessionEndpoint；:3807 version=CASE WHEN excluded.active=0 THEN 旧值 ELSE excluded.version END。
- touch：hub.go:1192-1206 ping/pong→scheduleTouch；runSessionTouch→sqlite.go:3838 TouchSessionEndpoint（last_seen_at 持续刷新，非连接时刻）。conn_seq：sqlite.go:3822 只＋1 无时刻（hub.go:1224 每连接调）。
- 升级账本：helper_update.go:28-36 catalog（Version 字段）；:144-159 writeHelperUpdateAudit（detail＝job_id/agent_id/release_id/revision，无 version）；:320 ExpiresAt＝offer＋30min；:473 confirmHelperUpdateHealth、:487-505 守卫（stage installed/restarted、c.connSeq＞ActivationConnSeq、c.version＝job.Version）、:518 confirmed 审计；:633-636 receipt 冻结 ActivationConnSeq＋审计。WriteAudit sqlite.go:3646-3651：INSERT audit_log(id,actor,action,target,ts)，detail JSON 在 target 列，ts RFC3339 UTC。
- PG 侧：0103 np_agent.last_source_ip/last_source_at（identity/agent_connection.go:26 UPDATE 仅 selfhost 活跃、单调末次；agent_ws.go:106-114 onRegistered 回调）；np_session＝Console 登录态（0100/0104、identity/pgstore.go:492 token_hash/user_id_lc/expires_at）；g4_seat_event/g4_lifecycle_job 为 hosted 席路径（internal/hosted/store.go:434/458/483），本轮 selfhost 手工升级不适用。
- helper 自报（现网 0.2.3.39 包 /opt/dingwei/sessionhelper-src，只读；包不在本仓）：config.py:110 旧账号 query 含 version=__version__；enroll.py:498 凭据路径 q={"version":__version__}（WS_QUERY_ALLOWED :35）；app.py:827 每连接打「[sessionHelper] connected self=… version=…」；app.py:783 capabilities 带 helper_version（Hub 零消费）。

## 判别

- confirmed ts≥首次重启后连接建立时刻（差＝健康检查耗时，正常秒级；外沿 offer＋30min）；方向＝cutoff 略晚⇒归档窗略大，披露于 design §4.1。
- last_seen_at／last_source_at／conn_seq／capabilities.helper_version／最早 processed 投递均不满足「首次 .41 连接时刻」语义，拒绝理由列 design §4.1。
- 丙（版本切换观测表）若并入 0078：只惠及后续轮次——本片随 r62 部署晚于本轮 .41 升级（r61），本轮切换观测不到，仍须源一／源二回填。
