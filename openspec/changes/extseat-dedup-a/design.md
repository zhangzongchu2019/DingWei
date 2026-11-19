# 设计：同人重复授权自动去重（方案甲）

基线 5248e813（r62 集成第一段）。本文行号均对该基线。需求编号见 specs/extseat-dedup/spec.md；决策点 PM01～PM04 见 proposal.md，本文按各项建议案（甲）展开，冻结时以组长裁定为准。

## 1 现状与成因

- 配对签发 issueToken（extseat/service.go:86）在主体 upsert 后无条件走 create()＋CreateTempGroup（tempgroup/service.go:39），每次新席位 ID、新 AG 序号。08:27Z 勘察已证实 wzj_AG7／8、ww_AG9／10 即此路径两次执行。
- GROUPS 的恢复是手选：选择页（mcpgw/selection.go:9）把 __seat__ 恢复项与新目标并列，Preferred 只是最近目标（feishulogin/defaults.go:71 prepareSelection），用户再选目标即再建席。
- 关键发现：r62 基线 connect 页在任一功能门开启时即自动流（feishulogin/connect.go:169），短名＝AutomaticShortName（defaults.go:33）＝首字母＋UTC 时间戳，handler.go:162 每次回调重新生成。故任何含短名的去重键在自动流永不命中。08:27Z 建议的（四元组，短名，目标）键须修正为不含短名（PM01）。现网 wzj／ww 短名无时间戳，系旧版手填短名流所建。
- 无配对复用分支（service.go:164 起）键为（ph，short），0113 唯一索引同键；自动流下同样永不命中（PM02）。
- Reauthenticate（reauthenticate.go:37）与无配对复用均只插新令牌、沿用 auth_generation，旧令牌到 TTL 前仍活（双活令牌残余）。load()（service.go:254）已有代际不等即 ErrTokenRevoked 的校验，Revoke（service.go:354）已用代际＋1，故吊销机制零新增。

## 2 去重键与候选选择（D1，ESD-001）

键＝（ph＝digest(provider,tenant_key,issuer,subject)，目标 Agent ID）。ph 即现有 np_external_principal 主键（service.go:131），四元组含 tenant＋app（issuer）＋open_id（subject），与派单口径一致；跨租户由 SameTenantAdmission 前置拒绝，ph 含 tenant_key 天然隔离。目标 ID 用签发前 ResolveFullName 已解析的 ag.ID（service.go:107 起），不按名字匹配（N-3 教训：同名重建不得错绑）。

候选查询（在既有 pg_advisory_xact_lock(ph)（service.go:134）与主体 upsert 之后、create() 之前）：

    SELECT s.agent_id, a.name, u.short_name, s.auth_generation,
           COALESCE(s.ag_code,''), COALESCE(s.ag_generation,0), s.routing_enabled,
           g.dissolved_at, g.expires_at, g.generation
    FROM np_extseat s
    JOIN np_agent a ON a.id=s.agent_id
    JOIN np_user u ON u.user_id_lc=a.owner_lc
    JOIN np_temp_group g ON g.code=s.ag_code
    WHERE s.principal_id=$1 AND s.ag_code IS NOT NULL
      AND g.target_agent_id=$2
      AND s.revoked_at IS NULL AND a.state='active' AND u.state='active'
    ORDER BY s.last_seen_at DESC NULLS LAST, s.created_at DESC, s.agent_id DESC
    FOR UPDATE OF s,a,u

确定性排序取首个「可复用」候选（§3）；全不可复用则走既有新建路径。advisory 锁串行同主体签发，并发两次同目标授权第二次必见第一次的席位（ESD-S001／G10）。不新增唯一约束：组失效后合法新建会与旧死组席位并存，唯一约束会误挡（§3）。

## 3 复用判定（D4，ESD-002）

Reusable(候选, now)＝查询已过滤（未撤销、Agent active、属主 active）且满足其一：
- 活配对：g.dissolved_at IS NULL ∧ now < g.expires_at ∧ s.ag_generation = g.generation；
- 普通组路由：s.routing_enabled ∧ hasOrdinaryTx(s.agent_id)（group_routing.go:320）。

否则跳过该候选。语义依据：解散是属主／管理员显式动作，到期是权威期限，自动复活两者都违背 GROUPS 语义（recheckGroup tempgroup/service.go:90 同口径）；已入普通组的席位通信不依赖原配对组，复用保留成员即可（ESG-006／007 同口径）。组行永不物理删除（tempgroup/console.go:153 只标 dissolved_at），目标映射经 ag_code 永久可查（假设 A2）。

复用时的行 effects（与手选恢复对齐、最小化）：
- UPDATE np_extseat SET auth_generation=auth_generation+1（D3，ESD-003）；
- INSERT np_extseat_token 新 tid、新代际、expires_at＝now＋TokenTTL（14d 滑动，extshared.go:64）；
- 不 TouchGroup、不改 ag_code／ag_generation／组期限、不改组成员、不改 np_agent.display_name（与 Reauthenticate 一致；主体级 display_name 更新在既有 upsert 已做）；
- routing_enabled 保留原值，不翻转（手选恢复置 true 是 GROUPS 冻结语义，不动；自动复用不改变装配门控 HasRoutingSeats 的现状）；
- 审计 action＝extseat.dedup_reused（新动作，旧二进制不读审计动作做行为，回退安全）。

返回 Seat 沿用候选的 ID／Name／FullName／Group／Generation，AuthGeneration 取＋1 后值；extwire/issuer.go:30 的配对返回校验（group 非空等）自然满足。

## 4 令牌代际统一（D3，ESD-003，PM03）

三路复用（配对自动、无配对自动、手选 Reauthenticate）统一代际＋1。效果：每席位单活令牌系，再授权即接管，旧客户端下次调用得 ErrTokenRevoked，须用新 bearer。已核 GROUPS 冻结格：TestExternalGroupsExpiredTokenReauthPreservesIdentityAndPairDeadlinePG（group_routing_pg_test.go:373）旧令牌在恢复前已过期；TestExternalGroupsReauthenticationAndLegacySelectionPG（:189）只用新令牌断言。两者均不断言旧令牌存活，代际抬升不破坏冻结断言（实现期全门复核）。新开户代际 1、Revoke 语义、load() 校验均不变。

## 5 无配对键（D2，ESD-004，PM02）

复用查询键由（ph，short）改为 ph（ag_code IS NULL ∧ revoked_at IS NULL ∧ active），排序同 §2，保留原席位名（UnpairedAgentName 含稳定随机 ID，地址不变）。0113 唯一索引（principal_id,short_name）WHERE ag_code IS NULL 不删：它仍防同短名并发重复，且旧二进制回退后按旧键工作。多候选（历史不同短名所建）确定性取首，余者不动。此改触 GROUPS 冻结语义，需 coder56 会审（PM02）。

## 6 邻片接口（ESD-005）

- GROUPS 显式绑定：去重只读组成员、绝不写；复用不授予新目标（键含目标 ID），显式组不借授权语义不变。选择页与 __seat__ 恢复项原样保留（恢复项仍用于目标不在名单、或无配对席位的显式恢复）。
- COPY（0114）：偏好按 np_agent.feishu_copy_enabled，复用保留 agent_id ⇒ 显式偏好随席保留；收件人解析 owner_lc→np_user→唯一已验证飞书 np_identity 不变（属主不变）。组失效后新建席位 ⇒ 新 agent_id ⇒ 偏好回缺省（外部开），属预期，写入 REPORT。
- DCR（冻结 5bc0280d，未入基线）：client_id 不进身份与去重键；公共 client 多主体按 ph 隔离；DCR 每主体 16 绑定淘汰与席位无关。假设 A1：兑换仍走 feishulogin／extwire 签发路径，r62 集成 DCR 合入后须复跑去重格（集成门项）。
- LIVE-TARGETS（设计 89a8c15f 待实现）：名单与签发前复核在选择层，去重在签发层，正交；空名单不产生配对签发即不触发去重，恢复项不受影响。补139① 已解除其实现前置。

## 7 迁移与回退（D5，ESD-006，PM04）

0116_extseat_dedup.sql（仅索引，无回填）：

    CREATE INDEX IF NOT EXISTS np_extseat_paired_principal
      ON np_extseat(principal_id)
      WHERE ag_code IS NOT NULL AND revoked_at IS NULL;

候选查询经此索引到 ph，再经 np_temp_group 主键 code 与 0106 既有 target_agent_id 索引过滤；无配对查询用 0113 既有索引前缀。账本断言同步：domains_test.go:118/224/306、migrate_test.go:151/249 追加 0116，consent_test.go:33 计数 17→18 并补 digest。基线实读迁移止于 0114，0115 由 DCR 占用（未入第一段），本片取 0116，交件前与组长对号（PM04）。

回退：无新列／新状态／新表，旧二进制（含 5248e813 及更早 main）忽略索引即可运行；复用席位是普通行，代际校验旧 load() 已有。回退后再授权恢复旧「无条件新建」行为，重复可能再现——如实写入 REPORT，不声称回退保留去重。

## 8 存量重复席位处置（只方案，不动现网数据，ESD-007）

- 本片上线后：再授权按 §2 确定性复用，不再新增重复；落选席位（如 AG8／AG10）行与令牌不动，其持有者仍可用至 TTL 或被显式 Revoke——不自动吊销，避免误伤在用连接。
- 清理另片（须业主批准＋生产授权，不在本单）：运维按（principal_id，目标 ID）枚举存活配对席＞1 的主体；keeper 用同一定序规则；经飞书告知属主后对落选席调用既有 Revoke（留审计），行保留可查。现网 wzj_AG7／8、ww_AG9／10 即首批对象。
- 本片交付不含任何现网数据变更；设计期只读。

## 9 回归与刀（实现期）

格（真 PG，extseat／tempgroup 夹具复用）：G1 同人同目标再授权同席同 AG 新 bearer（ESD-S001）；G2 不同目标新建（S002）；G3 不同主体不合并（S002）；G4 已撤销新建（S003）；G5 解散无普通组新建（S004）；G6 到期无普通组新建（S004）；G7 失效有普通组复用且期限不变（S005）；G8 自动时间戳短名不同仍复用（S001）；G9 多候选确定性取首、落选不动（S014）；G10 并发同主体同目标单席（advisory 锁）；G11 目标同名新 ID 新建（ID 绑定）；G12 手选恢复与无配对复用旧令牌吊销＋GROUPS 冻结格全绿（S006／S007）；G13 抄送显式关随复用保留（S009）；G14 迁移幂等＋账本＋旧二进制兼容（S011／S012）。

刀（每把编译 0、业务红、还原绿）：K1 删去重查询直走新建 ⇒ G1／G8／G9 红；K2 删代际抬升 ⇒ G1 旧令牌吊销断言／G12 红；K3 目标按名字匹配 ⇒ G11 红；K4 删撤销／active 过滤 ⇒ G4 红；K5 删组存活／普通组判定一律复用 ⇒ G5／G6 红；K6 删 advisory 锁 ⇒ G10 并发红（-race）；K7 删 0116 ⇒ 账本格红。

门（实现期，按集成令口径）：canonical 双 profile；extseat／tempgroup／feishulogin／mcpgw 真 PG strict 三遍；迁移三遍；focused race；openspec strict；m8 整包串行五轮按 Z-3 三格白名单；浏览器全量 runner（本片无 View 改动，照跑）。性能：签发低频，增一次索引 SELECT＋一次 UPDATE；Authenticate／Send／Wait 热路径零改动，flood 判据不受影响。

## 10 披露

- 自动流短名带时间戳为本片新核实事实（08:27Z 勘察假设短名用户自选，仅对旧版手填流成立），PM01／PM02 由此产生。
- 手选恢复与无配对复用的代际抬升（PM03 甲）改 GROUPS 冻结行为，虽已核两格不断言旧令牌存活，仍须 coder56 会审与全门复核。
- DCR 签发路径为假设 A1，本基线不可实读，集成期验证。
- 存量落选席位令牌在 TTL 内仍活，属设计内残余，清理另片。
