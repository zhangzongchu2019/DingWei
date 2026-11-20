# 设计：同人重复授权自动去重（方案甲）

基线 5248e813（r62 集成第一段）。本文行号均对该基线。需求编号见 specs/extseat-dedup/spec.md；决策点 PM01～PM05 见 proposal.md，本文已按裁定撰写：PM01 甲、PM02 会审有条件接受（组长 15:37:46Z 并入）、PM03 关闭／PM05 暂裁丙；**2026-11-20 已切甲**（业主㊿-补143 7bf57f7b「同一个飞书账号，至多4个mcp-Agent，但，同一个IDE只能有一个」、组长 01:2xZ 切甲令）：ESD-003 与 §3／§4／§9／§11.4／§11.5 已按甲改写，丙条文仅作历史存档，详见 §12。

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
- 同事务抬 auth_generation＋1（甲，D3，ESD-003，2026-11-20 切甲）；applyReuseTokenPolicy 按新代际插新枚，旧枚经 load() 代际比对即 ErrTokenRevoked，不物理删除、不改写 revoked_at（§4）；
- INSERT np_extseat_token 新 tid、新 generation、expires_at＝now＋TokenTTL（14d 滑动，extshared.go:64）；整个复用事务原子——失败代际与新枚一并回滚、不物理删除任何既有令牌行、不留下可用新令牌（会审条件②，ESD-S017）；
- 不改已受理 send_key 绑定（route_ref／generation／target）、不续消息期限、不创建默认目标（会审必补格3／5）；
- 不 TouchGroup、不改 ag_code／ag_generation／组期限、不改组成员、不改 np_agent.display_name（与 Reauthenticate 一致；主体级 display_name 更新在既有 upsert 已做）；
- routing_enabled 保留原值，不翻转（手选恢复置 true 是 GROUPS 冻结语义，不动；自动复用不改变装配门控 HasRoutingSeats 的现状）；
- 审计 action＝extseat.dedup_reused（新动作，旧二进制不读审计动作做行为，回退安全）。

返回 Seat 沿用候选的 ID／Name／FullName／Group／Generation／AuthGeneration（丙不抬代际）；extwire/issuer.go:30 的配对返回校验（group 非空等）自然满足。

## 4 复用令牌策略：丙案多活＋上限（D3，ESD-003，PM03 已关闭／PM05 暂裁丙）

裁定状态：组长 2026-11-19T14:49:11Z 核收 R1（60f12d40）并暂裁丙——复用不抬代际、同席位多枚有效令牌、上限 N＝4、超限吊销最旧一枚、签发／淘汰入审计（client_id 入 detail，不作安全边界、不进键）；PM03 随之关闭。组长将「丙＋单收件箱附注」告知业主；业主若改选「再授权立即作废旧凭证」则回甲。本节按可小改切换撰写（cap 逻辑与代际抬升同一处判断）。

会审令牌面条件（coder56 b1f285db REPORT PM03 节，按丙改写后照收——组长 15:37:46Z）：① 三个入口（配对自动／无配对自动／手选恢复）都走同一代际＋1 判断（下方单一决策点，2026-11-20 已切甲）；② 事务失败不得误吊销任何既有令牌、不得留代际残留（代际抬升与新令牌 INSERT 同事务、失败整体回滚，ESD-S017／G21）；③ 并发与锁等待下代际串行、最终单有效（G18／G22／ESD-S018）；认证后等待锁期间发生淘汰／Revoke 的，旧令牌提交新业务前须被 load()／fresh 复核拒绝（load() 逐枚 revoked_at＋代际校验不变，不得绕过）；④ 交接与授权页明写「同席位多客户端共享收件箱、谁先取谁处理」的接管行为（下方文案＋tasks 交接记录／REPORT／发版说明）。coder56 原「三路统一 auth_generation+1」前提在甲下恢复为现行契约（2026-11-20 切甲）；其独立核实的 GROUPS 两冻结格（group_routing_pg_test.go:189-217 只用 raw2、:372-419 旧令牌恢复前已过期）不依赖旧令牌存活，丙零触碰；「不是所有历史重复席位统一吊销、既有已受理投递不因复用删除／重建／换组」已并入 §8／§3。

与 LIVE-TARGETS 的签发事务交点（组长 15:56:56Z 约定）：coder56 LIVE-TARGETS 检查点一（dc96a820）已落 0117 与 store；按其契约将在既有 extseat PG 签发事务内加只读策略复核钩子（读 0117、不写 dedup 表、与管理更新串行，检查点二实现）。顺序约定：先 dedup 判复用与代际抬升，后策略复核，任一失败整体回滚——不发新令牌、不物理删除任何既有令牌行、不留代际残留。本席调用点：applyReuseTokenPolicy 在复用事务内、主体 advisory 锁（service.go:134）之后、新令牌 INSERT 之前；策略钩子位于 applyReuseTokenPolicy 之后（复用与新建两路皆然）、事务提交之前。代际抬升与新令牌 INSERT 同事务（ESD-S017 原子性）⇒ 策略复核失败的回滚天然覆盖代际，无独立提交步骤；钩子只读、不改本片写集。G24／ESD-S021 钉「策略复核失败时代际也回滚」；LIVE-TARGETS 合入前 G24 用模拟策略钩子（事务内 fail-closed 桩），合入后按真 0117 读与钩子位置复核（集成门项）。

单一决策点（甲／丙切换枢纽）：三路复用（配对自动 issueToken 复用分支、无配对自动 service.go:164 起、手选 Reauthenticate reauthenticate.go:37）共用一个复用令牌策略 helper（拟名 applyReuseTokenPolicy，置于 service.go 复用事务内、主体 advisory 锁 :134 之后、新令牌 INSERT 之前）：
- 甲（现行裁定，2026-11-20 切甲）：同事务 UPDATE np_extseat.auth_generation＝generation＋1，按新代际插新枚，审计 detail 含 auth_generation；返回新代际供三路调用方同步 Seat.AuthGeneration。无数活／淘汰步骤。
- 丙（退役存档）：不抬 auth_generation；数该席活令牌（revoked_at IS NULL ∧ expires_at＞now）；≥N 则置最旧一枚 revoked_at（created_at ASC 取首，同事务）；按现 generation 插新枚。随切甲退役。
- 切换历史：2026-11-19T14:49:11Z 暂裁丙 → 2026-11-20 业主㊿-补143 定甲（组长 01:2xZ 令）。切换只动该 helper 策略分支＋授权页文案版＋G1／G12／G15／G16／G18／G21／G22／G24／S006／S015／S017／S018／S021 断言版；候选查询、复用判定、审计动作名、0116 迁移均不动。每人（ph）4 席配额与 client_family 键归 PM05A 另片，不在本 helper。

N＝4 常量（已退役）：MaxLiveTokensPerSeat＝4 与 extshared/dedup_cap_test.go 钉值格随切甲移除（丙的每席活令牌上限不再成立）；每人（ph）4 席配额归 PM05A 另片（新常量＋测试钉值、不进 env）。

代际与 load()：复用抬代际 ⇒ 旧代际令牌全数经 load()（切甲后 service.go:298）代际比对（a.AuthGeneration != a.tokenGeneration ⇒ ErrTokenRevoked）失效，不物理删除、不改写 revoked_at；时钟／audience／scopes／逐枚 revoked_at 校验不变；Authenticate／Send／Wait 热路径零改动、无新鉴权机制。新开户代际 1 不变。

Revoke 不变：service.go:354-363 已置全部令牌 revoked_at＋席位代际＋1＋席位／Agent 撤销 ⇒ 一键全吊销逃生门在甲下原样成立（G17／S016；夹具直插同代际多枚验证全吊销）。

审计：签发 extseat.token_issued（actor＝属主或系统、target＝席位 ID、detail 含 token_id、client_id、auth_generation，不记 bearer）；淘汰 extseat.token_evicted 随切甲退役（甲无淘汰步骤，G16／G18／G24 断言零淘汰审计）；audit() 现固定 after_json='{}'（service.go:380／382）需小扩或专用插入（约 15 行）。client_id 传参链：mcpgw（oauth.go:26／137 已持 ClientID）→feishulogin IssueRequest→extwire→extseat（types.go 扩字段），中等改动量；不作安全边界、不进键（与 DCR「client_id 不进身份」一致）。粒度限制：静态 Codex／Claude 共用产品级 client_id（两台 Codex 不可区分），标签只作 UX／审计。dedup_reused 动作照旧（ESD-007）。

GROUPS 冻结格：TestExternalGroupsExpiredTokenReauthPreservesIdentityAndPairDeadlinePG（group_routing_pg_test.go:373）旧令牌在恢复前已过期；TestExternalGroupsReauthenticationAndLegacySelectionPG（:189）只用新令牌断言。两者均不断言旧令牌存活；丙下旧令牌仍活、代际不变 ⇒ 对冻结语义零触碰（实现期全门复核）。PM02 会审已结论（b1f285db，组长 15:37:46Z 并入，见 §5）；其令牌面条件按丙改写后照收（本节）。

授权页文案（丙版，含单收件箱附注——组长 14:49:11Z 要求写进）：复用命中前于 selection.go／connect.go 模板复用提示区显示——「再次授权将复用原席位 {fullName}（保留编组与配对期限）。现有连接保持在线；同一席位最多 4 个并发连接，超出时最旧连接将被自动替换。同一席位的多个客户端共享一个收件箱、谁先取谁处理：消息由先响应的客户端租得，处理期间（最长约 5 秒）其他客户端暂看不到该条。」甲版切换文案备于 §11.4（明说踢掉旧客户端）。最终文案以业主／组长裁定为准。

安全面与残余（承 §11.3）：每席至多 4 枚活令牌、各枚滑动 14d（TokenTTL，成功鉴权续期，extshared.go:64）；被盗旧令牌在 TTL 内、cap 淘汰或 Revoke 前仍可用（盗窃窗口大于甲）；被弃用（不再鉴权）令牌可活满 14d 除非 cap 淘汰。缓解＝cap 有界＋最旧淘汰 bounded 寿命＋签发／淘汰审计＋Revoke 逃生门。业主要求「再授权立即作废旧凭证」（如设备丢失）⇒ 切甲。

回退：旧二进制（GROUPS 语义）本就容忍同代际多活令牌 ⇒ 丙回退天然兼容（cap 强制消失，不崩、不误投）；0116 仅索引不变（§7）。

改动量（承 §11.3）：helper 约 40～60 行三路共用＋audit 小扩约 15 行＋文案 5～10 行＋client_id 跨包传参（中等）＋G15～G18／K8～K10；0116 保持仅索引（label 列与 Console「哪个客户端在线」显示留后续片）。

## 5 无配对键（D2，ESD-004，PM02）

复用查询键由（ph，short）改为 ph（ag_code IS NULL ∧ revoked_at IS NULL ∧ active），排序同 §2，保留原席位名（UnpairedAgentName 含稳定随机 ID，地址不变）。0113 唯一索引（principal_id,short_name）WHERE ag_code IS NULL 不删：它仍防同短名并发重复，且旧二进制回退后按旧键工作。多候选（历史不同短名所建）确定性取首，余者不动。此改触 GROUPS 冻结开户语义，coder56 会审已结论（见下）。

PM02 会审结论并入（coder56 review/coder56solzzc/dedup-a-pm02-20261119 tip b1f285dba421c62149326fe44d3fe26f16056863 REPORT；组长 2026-11-19T15:37:46Z 裁定有条件接受）：
- 改的是开户键、不改授权：同一已验证主体不能再靠不同短名自动创建多个无配对身份——这是业主「同人再授权复用原席位」的技术落实，不得冒称 GROUPS 原合同未变；dedup 通过后由组长登记对开户键合同的覆盖。主体必须仍含 provider／tenant／issuer／subject 四元组，不按显示名、client_id 或仅 subject 合并。
- 去重是选既有身份、不是合并授权：只复用未撤销、Agent 与属主 active 的原无配对席位；保留原 ID／地址／已有普通组成员／抄送偏好与既有消息绑定，不把新短名写回旧地址；候选集不得混入有 AG 的席位（ag_code IS NULL）、不得创建配对；历史多候选稳定排序只选一个，落选席位、令牌与成员不合并、不迁移（ESD-S014）。
- 原无配对席位已入普通组也应复用：ESD-S008「未编组席位」改为「无临时配对席位（可已有普通组）」，避免验收错误清空成员（G19）。
- 授权独立校验：GROUPS 授权仍在 group_routing.go:58,113-145 按稳定 Agent 与实际组重核，幂等重放先读原绑定再 Recheck；显式失效组不借他组授权（并存设计 eb194143 §46-77）；dedup 命中不直接放行，复用前后当前授权仍须独立校验；已受理 send_key 的 route_ref／generation／target 不变（G20／ESD-S019）。
- PM01 配对键保留目标稳定 ID；配对与无配对两候选集合不可互相吞并（K11）。

## 6 邻片接口（ESD-005）

- GROUPS 显式绑定：去重只读组成员、绝不写；复用不授予新目标（键含目标 ID），显式组不借授权语义不变。选择页与 __seat__ 恢复项原样保留（恢复项仍用于目标不在名单、或无配对席位的显式恢复）。
- COPY（0114）：偏好按 np_agent.feishu_copy_enabled，复用保留 agent_id ⇒ 显式偏好随席保留；收件人解析 owner_lc→np_user→唯一已验证飞书 np_identity 不变（属主不变）。组失效后新建席位 ⇒ 新 agent_id ⇒ 偏好回缺省（外部开），属预期，写入 REPORT。
- DCR（冻结 5bc0280d，未入基线）：client_id 不进身份与去重键；公共 client 多主体按 ph 隔离；DCR 每主体 16 绑定淘汰与席位无关。假设 A1：兑换仍走 feishulogin／extwire 签发路径，r62 集成 DCR 合入后须复跑去重格（集成门项）。
- LIVE-TARGETS（设计 89a8c15f；实现检查点一 coder56solzzc/live-targets-impl dc96a82032ac02ce00f61a1a16257425a0ebd9f1：0117 policy／member／audit 三表＋consenttargets store 已落，extseat 签发事务钩子为其下段契约、尚未入基线）：名单与签发前复核在选择层，并按契约在既有 extseat PG 签发事务内加只读策略复核钩子（读 0117、不写 dedup 表、与管理更新串行）。与本片区交点约定（组长 15:56:56Z）：先 dedup 判复用／cap 淘汰，后策略复核，任一失败整体回滚、不发新令牌也不吊销任何既有令牌（淘汰也回滚）；调用点见 §4，格 G24／ESD-S021。显式空名单不阻无目标（无配对）路径、未初始化保留手工路径（检查点一 REPORT 契约）；配对签发被钩子拒 ⇒ 复用不发生、无淘汰残留。补139① 已解除其实现前置。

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

格（真 PG，extseat／tempgroup 夹具复用；2026-11-20 已切甲，G1／G12／G15／G16／G18／G21／G22／G24 按甲改写）：G1 同人同目标再授权同席同 AG 新 bearer＋旧 bearer ErrTokenRevoked、代际＋1（甲，ESD-S001／S006）；G2 不同目标新建（S002）；G3 不同主体不合并（S002）；G4 已撤销新建（S003）；G5 解散无普通组新建（S004）；G6 到期无普通组新建（S004）；G7 失效有普通组复用且期限不变（S005）；G8 自动时间戳短名不同仍复用（S001）；G9 多候选确定性取首、落选不动（S014）；G10 并发同主体同目标单席（advisory 锁，配对与无配对两路；会审必补格2：旧不同短名历史席位不批量迁移授权）；G11 目标同名新 ID 新建（ID 绑定）；G12 手选恢复与无配对复用代际＋1、旧令牌 ErrTokenRevoked＋GROUPS 冻结格全绿（S006／S007）；G13 抄送显式关随复用保留（S009）；G14 迁移幂等＋账本＋旧二进制兼容（S011／S012）；G15 单收件箱租约机制格：甲下再授权抬代际即失效旧枚，本格以夹具直插同代际第二枚构造两客户端 ⇒ 两令牌均认证成功、收件竞争租约（一条消息只被一个客户端租得，租约 5 秒，inbox.go:265）；G16 甲再授权单有效（TestDedupG16AlphaReauthSingleValidCredentialPG：5 次连续授权代际＝5、前 4 枚 ErrTokenRevoked、仅最新有效、零淘汰审计、签发审计 5 行代际唯一、detail 含 client_id／auth_generation、不泄 bearer）（S015）；G17 席位 Revoke ⇒ 全部令牌失效（S016）；G18 advisory 锁下并发复用 ⇒ 代际按提交顺序串行递增（TestDedupG18ConcurrentAlphaGenerationsSerialPG：7 次并发＝代际 7、签发审计 7 行代际唯一）、最终仅 1 枚有效、零淘汰审计；G19 无配对同主体不同自动短名复用 ⇒ 同 ID／地址、不增席、已入普通组成员与显式抄送偏好保留、不强制「未编组」、新短名不写回旧地址（S008 新口径，会审必补格1）；G20 复用后普通组直发仍可用、非共享组仍拒、显式失效 AG／普通组请求不借另一合法组、已受理 send_key 绑定（route_ref／generation／target）不变（S019，会审必补格3）；G21 三条复用入口事务失败 ⇒ 代际不变、无新枚残留、既有令牌行不物理删除、失败前最新有效枚仍可用（S017，会审条件②／必补格4 甲改写）；G22 策略复核等待期新枚被吊销 ⇒ load() fresh 拒绝、旧枚按甲代际失效（TestDedupG22RecheckRevocationFreshRejectsPG，S018 甲改写；真实锁等待覆盖见常驻格 P1／F2-a／F2-b，§12）；G23 复用不续 AG／消息期限、不创建默认目标、无任何有效组通信仍 403／1003／not_permitted 不泄露正文、跨 client_id 同主体仍复用且不跨主体（S020，会审必补格5；DCR／LIVE-TARGETS 集成重核名单与签发前检查为集成门项）；G24 策略复核失败代际也回滚（TestDedupG24PolicyFailureRollsBackGenerationPG）：复用命中且事务内已抬代际，签发事务只读策略复核（LIVE-TARGETS 0117 钩子，合入前用模拟 fail-closed 桩）失败 ⇒ 整体回滚、代际还原、无新枚、失败前最新有效枚仍可用、零淘汰审计；复核通过 ⇒ 新令牌正常签发、代际生效（S021，组长 15:56:56Z 约定；合入后按真钩子复核，集成门项）；G25 手选恢复按 LT 无目标契约传空 target（TestDedupG25ManualRestoreTargetlessPolicyContractPG）：带非空组目标的席位恢复，LT 契约桩（非空 target 必拒）下恢复须过、复核恰一次且 target 为空、代际＋1、旧枚 ErrTokenRevoked、新枚有效（ESD-S023，r63 试合决议一，组长 2026-11-20T03:41Z 令）。

刀（每把编译 0、业务红、还原绿）：K1 删去重查询直走新建 ⇒ G1／G8／G9 红；K2 删代际＋1（UPDATE np_extseat.auth_generation）⇒ G1／G12／G16 红（甲语义；原丙「删 cap 计数」退役）；K3 目标按名字匹配 ⇒ G11 红；K4 删撤销／active 过滤 ⇒ G4 红；K5 删组存活／普通组判定一律复用 ⇒ G5／G6 红；K6 删 advisory 锁 ⇒ G10 并发红（-race）；K7 删 0116 ⇒ 账本格红；K8 返回代际不同步 Seat（调用方仍用旧代际）⇒ G1／G12 代际断言红（原丙「删 cap 淘汰」退役）；K9 三路绕统一决策点（任一路不经 applyReuseTokenPolicy 直插令牌）⇒ 甲三路格红（原丙「淘汰改最新」退役）；K10 删 load() 逐枚 revoked_at 校验（tr.Valid）＋续期 UPDATE revoked_at 守卫（两处冗余同删）⇒ 常驻 P1 revoked 子格红（G17 受席位撤销／代际多重保护不红，如实记录；原 G16 最旧断言随丙退役）；K11 删无配对查询主体／无 AG（ag_code IS NULL）条件 ⇒ G19／G3 红（配对／无配对串用，会审必补格1 刀）；K12 代际 UPDATE／新令牌移出复用事务（独立提交）⇒ G21／G24 红（会审条件②刀；代际独立提交 ⇒ 策略复核失败留代际残留）；K13 删锁等待后 load()／fresh 复核 ⇒ G22 红、常驻 P1 红（会审必补格4 刀）；K14 删显式组重核（group_routing.go:58,113-145）⇒ G20 红（会审必补格3 刀）；K15 手选恢复改传组码（非空 target）⇒ G25 红（LT 无目标契约刀，决议一）。

coder56 会审必补格1～5（review/coder56solzzc/dedup-a-pm02-20261119 tip b1f285db REPORT）映射：格1→G19／G3／G9／G13（K11／K1）；格2→G10（K6）；格3→G20（K14）；格4→G21／G22（K12／K13；已切甲：K2＝删代际＋1、K8＝返回代际不同步、K9＝三路绕决策点）；格5→G23／G7（K5）。

门（实现期，按集成令口径）：canonical 双 profile；extseat／tempgroup／feishulogin／mcpgw 真 PG strict 三遍；迁移三遍；focused race；openspec strict；m8 整包串行五轮按 Z-3 三格白名单；浏览器全量 runner（本片无 View 改动，照跑）。性能：签发低频，增一次候选索引 SELECT＋一次代际 UPDATE＋一次 INSERT（甲无数活／淘汰）；Authenticate／Send／Wait 热路径零改动，flood 判据不受影响。

## 10 披露

- 自动流短名带时间戳为本片新核实事实（08:27Z 勘察假设短名用户自选，仅对旧版手填流成立），PM01／PM02 由此产生。
- PM03／PM05 暂裁丙（14:49:11Z）后复用不抬代际，对 GROUPS 冻结语义零触碰（两格不断言旧令牌存活，实现期全门复核）；PM02 会审已结论有条件接受（b1f285db，组长 15:37:46Z 并入，§5）。甲切换预案保留于 §4 单一决策点。
- DCR 签发路径为假设 A1，本基线不可实读，集成期验证。
- 存量落选席位令牌在 TTL 内仍活，属设计内残余，清理另片。
- R1 已核收、PM05 暂裁丙、PM03 关闭（组长 14:49:11Z）；ESD-003／§4／G1／G12 曾按丙改写，授权页丙版文案曾并入单收件箱附注、N＝4 常量＋测试钉值不进 env。**2026-11-20 更新**：业主㊿-补143 定「再授权立即作废旧凭证」（甲），已按 §4 单一决策点切甲完成（§12）；丙文案与 N＝4 常量退役。
- 丙安全残余：被盗／被弃用旧令牌在滑动 14d TTL 内、cap 淘汰或席位 Revoke 前仍可用（盗窃窗口大于甲）；缓解与逃生门见 §4，如实告知业主。
- 无配对去重键改变 GROUPS 冻结开户语义（同一主体不能再靠不同短名自动创建多个无配对身份），系业主 ㊿-补139① 的技术落实，不冒称 GROUPS 原合同未变；dedup 通过后由组长登记对开户键合同的覆盖（会审 REPORT）。
- 会审条件④：交接（tasks 交接记录）、REPORT 与发版说明明写「同席位多客户端共享收件箱、谁先取谁处理」接管行为；不是所有历史重复席位统一吊销、既有已受理投递不因复用删除／重建／换组（§3／§8）。
- LIVE-TARGETS 签发事务钩子为检查点一（dc96a820）下段契约、尚未入基线；G24 合入前用模拟策略钩子，合入后按真 0117 读与钩子位置（applyReuseTokenPolicy 之后、提交之前）复核（集成门项）。顺序约定组长 15:56:56Z。

## 11 R1 补充：多客户端并发场景（初审必补，2026-11-19T14:40:32Z）

状态：R1 已核收、PM05 暂裁丙（组长 2026-11-19T14:49:11Z）。本节为裁定依据存档；冻结文本见 §4／ESD-003／§9。业主若改甲，按 §4 单一决策点小改切换。

### 11.1 场景与旧行为

同一主体 P 对同一目标 T 同时用两个客户端 C1／C2（Codex＋Claude，或两台电脑各一个 IDE）。

- 旧行为（基线 5248e813，无去重）：每次授权各建席位＋AG ⇒ S1＝short_AGx、S2＝short_AGy，令牌、收件箱、outbox、AG 地址彼此独立，两客户端可同时可用。代价：发送方须分别 addressing 两个 AG 地址（发给 S1 的消息不会到 S2），Console 显示两个 Agent——即业主补139① 要消除的重复。
- 结构性事实（与令牌方案无关，复用后必然成立）：席位＝单收件队列。np_extseat_inbox 按 seat_id 键控，Wait 每次 FOR UPDATE 取一条并租约（inbox.go:249／266），租约仅 5 秒（inbox.go:265）。复用后 C1／C2 共享同一收件箱与同一 Agent 身份：消息由先轮询的客户端竞争租得，租约窗内（≤5 秒或至 ACK）另一客户端看不到该条；任一客户端的回复／ACK 都归属同一 Agent。「两个 IDE 各自收到全部消息」在单席位模型下不成立；真要按客户端隔离须各建席位（旧行为）或按客户端子寻址（大改，不在本片）。此点须与令牌方案一并上提业主。

### 11.2 甲／乙两案在本场景的实际行为

- 甲（统一抬代际，原稿 ESD-003、切换预案）：C2 配对授权复用 S1 并代际＋1 ⇒ C1 令牌下次 Authenticate／业务调用即 ErrTokenRevoked（load() service.go:254），C1 掉线须重新授权；C1 再授权又踢 C2。单活语义下两客户端不能同时在线、互踢。手选恢复／无配对复用同样踢掉全部旧令牌。
- 乙（只配对自动抬升）：本场景 C1／C2 都走配对自动路径 ⇒ 行为与甲完全相同，C2 仍踢 C1。乙与甲的差异仅在无配对自动复用与手选 __seat__ 恢复两路（那两路保留多活令牌至 TTL）。⇒ 乙不解决「同目标两 IDE」的多客户端问题；若初审预期乙能保住配对路径多客户端，该预期不成立，如实写明。
- 甲／乙共同点：被踢客户端已租得的消息不丢——inbox 行不删，租约（≤5 秒）到期自然回队列由新客户端接管；但其后无法再轮询／ACK，须重新授权。

### 11.3 丙案：同席位多枚有效令牌＋上限＋最旧淘汰（不抬代际）

- 【退役存档——2026-11-20 已切甲，现行契约见 §4／§12】机制（丙）：复用不抬 auth_generation，按现 generation 插新令牌（现 Reauthenticate 即此行为，load() 天然支持同代际多活令牌，零新增鉴权机制）。加上限：插入前数该席位活令牌（revoked_at IS NULL ∧ expires_at＞now），≥N（建议 N＝4）则先吊销最旧一枚（last_auth_at ASC NULLS FIRST、created_at ASC、id ASC；UPDATE 该行 revoked_at——逐枚吊销在 load() 已生效，tr.Valid 即 ErrTokenRevoked），再插新令牌。全程在既有 ph advisory 锁事务内，并发安全；三路复用共用同一 cap helper。
- 逐枚可吊销：自动淘汰即逐枚；席位级 Revoke 仍全吊销＋撤席（不变）。人工「吊销指定一枚」入口（Console 按钮／Hub 端点）是新表面，中等改动量，建议后续片；本片给自动淘汰＋席位级吊销＋审计。
- 客户端区分（可选增强）：签发审计记 client_id。mcpgw authorization 已持 ClientID（oauth.go:26／137），但未传入 feishulogin IssueRequest／extseat（types.go 无该字段）⇒ 需跨包传参（mcpgw→feishulogin→extwire→extseat 签名或 IssueRequest 扩字段），中等改动量。粒度限制：DCR 动态注册每实例一个 client_id（可区分）；静态 Codex／Claude 客户端共用产品级 client_id（两台 Codex 不可区分）⇒ 标签只作 UX／审计，不作安全边界、不进授权键（与 DCR「client_id 不进身份」一致）。若给 np_extseat_token 加可空 label 列（0116 扩一列，旧二进制忽略，回退安全）可支持 Console 显示「哪个客户端在线」；不加则零 schema 变更。建议：本片做 cap＋淘汰＋审计（client_id 入审计 detail），label 列与 Console 显示留后续。
- 改动量估计（相对现稿）：复用路径去代际抬升、加 cap 计数＋淘汰 helper（约 40～60 行，三路共用）；audit() 现固定 after_json='{}'（service.go:380／382），携带签发／淘汰 detail 需小扩 audit 或专用插入（约 15 行）；授权页提示文案（selection.go／connect.go 模板，约 5～10 行）；新增格 G15～G18＋刀 K8～K10（§11.5）；0116 保持仅索引（不加 label 列时）。合计小到中等；无新鉴权机制、Authenticate／Send／Wait 热路径零改动。
- 安全面：每席位至多 N 枚活令牌并存（有界），各枚滑动 14d（TokenTTL，成功鉴权续期，extshared.go:64）；被盗旧令牌在 TTL 内、被 cap 淘汰或席位 Revoke 前仍可用——盗窃窗口大于甲的「再授权即全吊销」。缓解：cap 限定数量；最旧淘汰 bounded 寿命（持续使用下最旧终被淘汰）；审计记签发／淘汰（actor、席位、令牌 ID、client_id detail，不记 bearer）；load() 时钟／audience／scopes／代际校验全不变；席位 Revoke 仍是一键全吊销逃生门。残余：被弃用（不再鉴权）的令牌可活满 14d 除非被 cap 淘汰——若业主要求「再授权必须立即作废旧凭证」（如设备丢失场景），只有甲满足。
- 回退：旧二进制（GROUPS 语义）本就容忍同代际多活令牌 ⇒ 丙回退天然兼容（cap 强制消失，不崩、不误投）；甲回退亦安全（代际校验旧已有），两者均回退安全。

### 11.4 建议与用户可见提示文案

- 建议：丙（N＝4，不抬代际，最旧淘汰，审计可见）。理由：业主选甲去重是为消除「重复 Agent」，不是禁止多客户端；丙保单席位单 AG（去重目标达成）又让同人多 IDE 同时在线，可用性对齐旧行为；安全代价有界、可审计；改动量小到中等、回退安全。甲安全性最强（单活令牌系）但牺牲多客户端，两 IDE 互踢体验差于旧行为；乙不解决本场景且三路语义不一致，不建议。若业主优先「再授权立即作废旧凭证」，选甲并在授权页明说踢掉。
- 提示文案（授权／选择页，复用命中前显示；实现期在 selection.go／connect.go 模板加复用提示区，最终文案以业主／组长裁定为准）：
  * 丙（已采纳，单收件箱附注并入正文——组长 14:49:11Z 要求；冻结文本见 §4）：「再次授权将复用原席位 {fullName}（保留编组与配对期限）。现有连接保持在线；同一席位最多 4 个并发连接，超出时最旧连接将被自动替换。同一席位的多个客户端共享一个收件箱、谁先取谁处理：消息由先响应的客户端租得，处理期间（最长约 5 秒）其他客户端暂看不到该条。」
  * 甲：「再次授权将复用原席位 {fullName}。授权成功后，该席位其他客户端的令牌将立即失效——另一个 IDE 会掉线，需要重新授权。」
  * 通用附注（单收件箱事实）：已并入丙版正文（上条）；甲版切换时同样附注（单收件箱为结构性事实，与令牌方案无关）。
- 裁定历史：暂裁丙（组长 14:49:11Z）→ 业主㊿-补143（7bf57f7b）定甲、组长 2026-11-20T01:2xZ 切甲令。**现行文案＝甲版**（含单收件箱附注），冻结文本已落 feishulogin/connect.go 与 mcpgw/selection.go：「再次授权将复用原席位（保留编组与配对期限）。授权成功后，该席位其他客户端的令牌将立即失效——另一个 IDE 会掉线，需要重新授权。同一席位的多个客户端共享一个收件箱、谁先取谁处理：消息由先响应的客户端租得，处理期间（最长约 5 秒）其他客户端暂看不到该条。」丙版文案退役。

### 11.5 甲案附加格与刀（2026-11-20 切甲完成；原丙案映射退役存档见 git 历史）

- G15 单收件箱租约（夹具直插同代际第二枚构造两客户端）；G16 甲再授权单有效（5 次授权代际 5、前 4 枚失效、零淘汰审计、签发审计代际唯一）；G17 席位 Revoke 全吊销（不变）；G18 并发代际串行最终单有效；G19～G23 保留（成员、授权、期限、绑定、无目标不泄露、跨 client_id 同主体复用——甲下旧客户端令牌按 ESD-003 失效）；G21 事务失败代际回滚零误杀；G22 策略复核等待期吊销 fresh 拒（真实锁等待由常驻格 P1 覆盖）；G24 策略复核失败代际也回滚（fail-closed 桩，合入后真钩子复核）。
- 常驻评审格（移植 coder56 复核 17e71384 探针，internal/extseat/dedup_alpha_review_pg_test.go）：TestReviewAlphaReuseInvalidatesSixLegacyCredentials（paired／unpaired／manual 三路，六枚旧凭证全失效仅新有效，ALPHA_REAUTH_NOT_EXCLUSIVE）；TestReviewDedupLegacyAboveCapConvergesOnReauthorization（F1 存量六枚收敛，甲版）；TestReviewDedupGroupExpiryWhileWaitingForPrincipalLock（F2-a 真实主体 advisory 锁等待跨 AG 到期）；TestReviewDedupGroupExpiryWhileWaitingForSeatRow（F2-b 真实候选行锁等待恰跨到期整点）；TestReviewDedupFreshTokenAfterActualRowLock（P1 revoked／expired 两子格，真实 token 行锁＋pg_stat_activity Lock 观测）；TestReviewDedupDistinctAuthenticatedClientsShareSingleLease（P2 甲版，两个分别认证客户端单收件箱租约）。
- 刀：K2 删代际＋1；K8 返回代际不同步 Seat；K9 三路绕统一决策点；K12 代际 UPDATE 移出事务；K10／K13 fresh／revoked_at 防护（同机制两处冗余同删；K10 靶常驻 P1 revoked、K13 靶 G22；G17 多重保护不红）；K1／K3／K4／K5／K6／K7／K11／K14 保留原语义。K2／K8／K9 原丙语义（cap 计数／淘汰／最旧）退役。
- 会审条件①～④甲改写：①三路同代际＋1 决策点；②事务失败零误杀零代际残留；③并发代际串行、锁等待 fresh 拒旧；④授权页甲版文案明写「另一个 IDE 会掉线」＋单收件箱附注（谁先取谁处理）。

## 12 切甲修订记录（2026-11-20，S-EXTSEAT-DEDUP-A rework）

依据：业主㊿-补143（rulings tip 7bf57f7b）「同一个飞书账号，至多4个mcp-Agent，但，同一个IDE只能有一个」；组长 2026-11-20T01:2xZ 派 S-EXTSEAT-DEDUP-PM05A 并令 DEDUP-A 本源按丙照常交终审、另片切甲。coder56 独立复核 17e71384（review/coder56solzzc/dedup-a-review-20261120）判 REWORK：F1（旧存量六枚不收敛）／F2（真实锁等待跨 AG 到期仍复用）两项阻断；组长 01:17Z 认阻断、令切甲处理 F1、F2 仍必修。本节记录修订契约，取代 §3／§4／§9／§11.4／§11.5 中丙条文。

- F1 切甲：applyReuseTokenPolicy 三路（配对自动／无配对自动／手选恢复）统一同事务 auth_generation＋1＋按新代际插新枚＋审计（detail 增 auth_generation）；返回新代际，三路调用方同步 Seat.AuthGeneration。旧枚经 load() 代际比对即 ErrTokenRevoked，不物理删除、不改写 revoked_at；失败整体回滚（含代际与新枚）。丙的每席四枚 cap／最旧淘汰退役，MaxLiveTokensPerSeat 常量与 extshared/dedup_cap_test.go 钉值格移除。F1 存量六枚（基线公开 API 可达：先 IssueToken 再连续五次 Reauthenticate）经任一路再授权全数失效、仅新枚有效。
- F2 锁后重采样：issueToken 在主体 advisory 锁取得后重采样 now；pairedReuseCandidate 在候选 seat 行锁（FOR UPDATE，rows.Close()）后重采样 now。真实锁等待跨 AG 到期不再复用过期候选（常驻格 F2-a／F2-b 以 pg_stat_activity Lock 等待观测证明，非 sleep 猜测）。手选恢复路径 now 本就在行锁后采样，不变。
- 不变项：去重键（ph，目标 ID）／无配对键（ph）、候选查询与确定性排序、复用判定（ESD-002）、0116 索引迁移、审计动作名、GROUPS／COPY／DCR／LIVE-TARGETS 接口、单收件箱租约机制。每人 4 席配额与 client_family 键归 PM05A 另片（qwen38mvb4/extseat-dedup-pm05a，基 69d7e626，设计先行）。
- 格改写：G1／G12（代际＋1 旧枚失效）、G15（夹具直插同代际第二枚）、G16→AlphaReauthSingleValidCredential、G18→ConcurrentAlphaGenerationsSerial、G21（代际回滚零误杀）、G22→RecheckRevocationFreshRejects、G24→PolicyFailureRollsBackGeneration；G2～G11／G13／G14／G17／G19／G20／G23 静态核与甲兼容、不改。常驻评审格六枚见 §11.5。
- 刀改写：K2＝删代际＋1、K8＝返回代际不同步、K9＝三路绕决策点、K12＝代际 UPDATE 移出事务；K10／K13 靶格改 G17／G22／常驻 P1；K1／K3／K4／K5／K6／K7／K11／K14 保留。原丙 K2／K8／K9 退役。
- 文案：授权／选择页甲版（§11.4 冻结文本），明写「另一个 IDE 会掉线，需要重新授权」＋单收件箱附注。
- 已知限制（发版说明草稿沿用）：同产品两台电脑的两个 IDE 合并为一席且互踢（client_id 产品级粒度）；client_id 可伪造 ⇒ 审计标签不作安全边界；每人 4 席软上限待 PM05A。
- 门：聚焦 extseat PG strict（TestDedup｜TestReview）count3＋逐刀编译0／业务红／还原绿；长门（canonical、m8 配对、浏览器、03 试合）由 coder56 终审按新冻结源一次跑，不拼旧读数。
- 发现一决议（r63 LIVE-TARGETS 试合，组长 2026-11-20T03:41Z 令并入）：reauthenticate 手选恢复删组目标回查块、按 LT 无目标恢复契约向 policyRecheck 传空 target（LT 冻结源 reauthenticate 本传 ""；DD 丙版曾回查 np_temp_group.target_agent_id 传钩子，合后 GuardTx 以非空 target 拒恢复）。常驻格 G25（ESD-S023）以 LT 契约桩证带组目标席位恢复可过；刀 K15 恢复传组码必红。G22／G24 fail-closed 桩不依赖 target，不受影响。

## 13 F3 修订记录（2026-11-20，coder56 CHECKPOINT-F3＋组长 07:5xZ 两点补充）

- 缺陷（复核方真实锁探针证实）：pairedReuseCandidate 候选 SELECT 以 FOR UPDATE OF s,a,u 锁席位／Agent／属主行，JOIN 的 np_temp_group 快照不在 EPQ 重取范围；席位锁等待期间另一事务提交解散后，READ COMMITTED 下旧 g.dissolved_at 仍为 NULL ⇒ 已解散配对被复用，违 ESD-002／S004。F2 的锁后重采样钟只挡到期、不挡解散。
- 修复：取得席位行锁并重采样钟后，对候选 AG 以新语句 `SELECT dissolved_at,expires_at,generation FROM np_temp_group WHERE code=$1 FOR UPDATE` 重读并锁定，用新鲜值重判配对谓词；AG 行不存在则配对分支不成立、普通组分支另判。锁序 seat→AG：解散（tempgroup/console.go:127）、延期（tempgroup/service.go:136）、清扫（worker.go:14）均只锁 AG 不触 np_extseat，无环。
- 固定锁序（组长补点一）：候选 AG 去重后按主键 code 升序逐一加锁，再按候选优先级（last_seen_at DESC／created_at DESC／agent_id DESC）重判；候选集合交叉的两个复用事务加锁次序全局一致，不成环。常驻格 TestDedupCrossingReuseLocksAGsInCanonicalOrder（count3）：夹具直接构造跨 ph 共享 AG 的交叉候选集（生产形状 AG 按主体建、同 ph 签发另有 advisory 锁串行，此格为防御性钉值），函数级直调 pairedReuseCandidate；持锁者锁较小 AG，pg_stat_activity 实观测两条 Lock 等待＋FOR UPDATE NOWAIT 探针证较大 AG 未被先持；刀 K17（sort.Strings 换恒假比较器＝候选优先级序）必红在探针断言。
- FOR UPDATE vs FOR SHARE（组长补点二，选 FOR UPDATE）：复用路径现不写 AG 行（applyReuseTokenPolicy 只写 np_extseat／np_extseat_token／audit_log，policyRecheck 为只读钩子），FOR SHARE 亦挡解散且允许同 AG 并发复用。但全部 AG 写方均 FOR UPDATE，统一锁型消除同事务后续若写 AG 时的 SHARE→UPDATE 升级死锁面；同 ph 签发已被 pg_advisory_xact_lock(ph) 串行、跨 ph 不共享 AG，FOR SHARE 的并发收益在生产形状下为零。取更强且可单序陈述的 FOR UPDATE，理由留档备查。
- 判别力：修前（bd83e726 原 service.go）TestDedupDissolvedGroupNotReusedAfterSeatRowLockWait 业务断言红（DEDUP_DISSOLVED_GROUP_REUSED_AFTER_SEAT_ROW_WAIT）；锁序格修前为等待超时红（原代码根本不锁 AG，无等待可观测），其判别力由 K17 业务红证明。刀 K16（谓词改用陈旧 JOIN 快照值）编译0／业务红／还原 SHA 同／还原绿。
- 门：聚焦 extseat PG strict count3（TestDedup｜TestReview｜GROUPS 两冻结格，含两新格）＋extshared count1＋focused race；长门沿 rework 口径由 coder56 终审一次跑。

## 14 F4 修订记录（2026-11-20，coder56 CHECKPOINT-F4 8316c407＋组长 08:4xZ REWORK 令）

- 缺陷：F3 在候选席位锁后采样 now（service.go 约 496），其后才对全部候选 AG 加 FOR UPDATE（约 552）；AG 锁等待期间组到期，仍用等待前的 now 判 now.Before(st.expires) 为真而复用过期配对，违 ESD-002 未到期总契约（ESD-S022 只枚举主体／席位两类等待，枚举遗漏不放宽总契约）。F3 新锁把 F2 的采样窗口拉大。复核方真实 PG 探针 count3 三次均红 DEDUP_EXPIRED_GROUP_REUSED_AFTER_FRESH_AG_LOCK_WAIT；因果对照（仅把采样挪到全部 AG 锁后）count3 三次绿。
- 修复（最小改，锁／固定升序／新鲜 AG 值／谓词全不变）：pairedReuseCandidate 在 states 映射建全（全部候选 AG 锁取得）后、重判循环前补一次 now=s.now()。
- 其余采样点审计（组长令逐处一行）：144／151 已合规（advisory 锁后重采样，F2）；294 已合规（load 行锁后）；346／367 已合规（Authenticate：load 锁后／组分支经 RecheckGroup AG 锁后 current() 重采样，else 分支 token 行已为本事务持有无新等待）；393 已合规（Recheck→authTx→current 锁后）；400 已合规（Revoke 纯时间戳无到期判定）；583 current() 已合规（契约即锁后重取）；hasOrdinaryTx 只读无锁、seen() 纯时间戳。另查得两处先采样后等锁，按令改齐：232 create() 属主行 FOR UPDATE 后重采样并重算 seat.ExpiresAt；复用两分支候选返回 found 后（applyReuseTokenPolicy 前）重采样——两处只影响新枚有效期起点，原方向保守（只会缩短新枚有效期、无复活面），统一为最后一把锁后采样。
- 常驻格：TestReviewDedupGroupExpiresWhileWaitingForFreshAGLock（复核探针原样移植，断言逐字不变，仅更正其遗留 F3 注释头；真实持锁只锁 AG 不写＋正常 IssueToken＋新 AG SELECT 真实 Lock 观测＋等待中跨 expiry）。修前（b5a276e2 原 service.go）业务红、修后绿 count3。刀 K18＝删 AG 锁后重采样（采样回到锁前）⇒ 编译0／业务红 token 命中／还原 SHA 同／还原绿。
- 门：与 F3 同口径聚焦 extseat count3＋extshared count1＋focused race＋openspec strict＋全新克隆 VERIFY rc0；长门由复核方在新锚一次跑。
