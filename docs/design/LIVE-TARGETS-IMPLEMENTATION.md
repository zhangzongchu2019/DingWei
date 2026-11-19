# Live targets 实施合同（S-R63-LIVE-TARGETS-IMPL）

基线：`5248e813a11443f1f0a2948508337fd1e6ee5eec`；冻结设计：`89a8c15fc85569a332d9d0305f35f09fa4963d6c`。组长 2026-11-19T15:38:41Z 裁定：每租户固定 64 个稳定 Agent ID、不进 env；使用人类 cookie、拒 bearer、active platform_admin 与 PG 事务内角色重核；迁移 0117。0115 DCR、0116 dedup 分别保留给相邻片，本片不写对方表。

## 分段与边界

1. 检查点一（2026-11-20T18:00Z）：PG schema、策略/修订/审计/seed 与契约测试。此时不改已部署的 OAuth 或管理入口，不宣称每页已经读 PG。
2. 检查点二（2026-11-22T06:00Z）：平台管理页与 API、OAuth 修订绑定/重选、跨 Hub 可见性与故障。既有未初始化租户手工流程保留，空名单允许无目标路径。
3. 全件（2026-11-23T12:00Z）：产品与测试独立提交，固定 SOURCE_COMMIT 全门；build.sh、真 PG strict、m8 串行五轮三格 Z-3、race、浏览器、多 Hub/故障、删保护。作者门不替代 qwen 独立复核；不推 main、不部署、不出发布件。

业主已选 dedup 甲；冻结设计 D06 中“待业主决定”由该裁定替代。去重实现仍由 qwen 0116 负责，名单层不读写去重表、不改身份或消息绑定。未初始化手工入口移除不在本单。

## PG 合同与锁序

`internal/consenttargets.Store` 只持 repo.Pool/显式 AccessCtx，不泄露 SQL 句柄。新增 0117 三表：policy（tenant PK、revision/source）、member（tenant+稳定 Agent ID、64 个唯一槽）、append-only audit（actor/tenant/operation/稳定 target ID/前后 revision/时间/有界 reason）。成员无 Agent FK：同名替换/删除不能自动把旧名单授权转给新 ID，保留旧 ID 后显示为不可用。所有目标显示/授权仍要核当前 Agent 与属主 active、非 external。

策略缺失为 revision=0/initialized=false；管理员显式保存空集合为 initialized=true/revision>=1。禁止以查询失败表示前者。完整集合 Replace 做 expected revision CAS，每次受理保存增一，包括相同集合的显式保存；64 以上固定 consent_targets_full＋中文提示，重复 ID 明确拒绝，不截断。

Replace 在同一 PG 事务重读并共享锁定当前管理员用户行，先锁定目标身份，再取得租户专用排他事务咨询锁；多租户 seed 先锁定待初始化目标身份、再按 tenant 字典序拿锁并重新检查已初始化状态。Read 拿对应共享咨询锁，所以 missing-row 初始化也不会与页面读发生半套交错。目标验证持 Agent/owner 共享行锁，策略与增删审计全提交或全回滚；角色拒绝/CAS/容量等拒绝不改名单，使用 CommitErr 只提交有界拒绝审计。数据库故障导致审计不能写时返回失败，不宣称拒绝审计已落盘。失败审计只记固定错误类别，不复制原始 OAuth、凭据或任意失败正文。

审计表 UPDATE/DELETE/TRUNCATE 由 trigger 拒绝；这是正常应用写入面的约束，不声称能约束拥有 DDL/超级用户权的运维。审计长期保留，本片不加删除任务。

seed 仅可信启动装配调用：ParseSeed 明确区分无配置与 tenant:[]，拒重复 tenant、null、尾随 JSON、超限；Seed 在同一事务检查所有待初始化租户和现存内部目标。任一待初始化项失败，整批不落盘；已有策略（包括空名单）不被 seed 覆盖或增加修订/审计。运行时读取与变更不读取 env。

## 管理与 OAuth 接口

现有平台管理页 tab：`internal/m8/console_auth.go`。参考人类管理员门：`identity/httpapi/admin_agents.go:13-32`；不能拿 `m8.newPlatformRole` 的 management 代替，后者允许 manager。实现 GET/PUT `/api/console/platform/consent-targets/{tenant}`，HTTP 层拒任何 Authorization 头并要求人类 cookie；编辑在 Store.Replace 再查当前角色。API 的 tenant 路径必须与服务端可信配置的 tenant 相等；路径不是允许调用者创造可信 tenant 的来源。无 tenant 新注册或 scope 扩张。

OAuth 状态须携带 policy initialized/revision 与稳定 target ID；每次 page open 实读 PG；选择与签发分别重读并核修订及身份。修订变化必须刷新选项并要求重新选，不自动接受旧页。无 AG 与恢复既有身份分支不隐式创建 target 或借组授权；显式空名单不能回到手工目标。签发期与管理员修改的并发边界在检查点二加确定性夹具钉住，不用“刚读过”作为免检。

旧二进制回退不删 0117/审计；必须先把当前批准名单经审计导出并同步旧配置，或关闭自动授权。不能把 PG-only 修改说成旧件也实时生效。具体可执行 runbook 与旧件对照在后续段交付。


## 签发事务末端与并发顺序（组长 2026-11-19T15:56:44Z）

已有签发事务先完成去重/复用与旧令牌淘汰的决策和暂存写入，最后且仅调用一次 `extseat.Service.finishConsent`。该函数调用名单 `GuardTx`，只读 0117 policy/member 表，核可信 tenant、initialized/revision、稳定 Agent ID 与名单成员；共享咨询锁保持至外层事务提交。任何先行操作或末端检查失败均回滚业务行，不允许新令牌落盘，也不得让既有令牌被撤销。PG sequence 的既有取号空洞不在此事务回滚保证内。

本基线尚未包含 qwen 的 0116 去重实现，不改写其表。测试使用同一真实事务内的前置夹具暂改 generation 与 revoke，再制造名单失败，验证旧 bearer 仍有效；这不是宣称已跑 0116 实现。集成冲突解决必须保留“去重/淘汰先、只读名单最后”的顺序，并在含 0116 的合后源重跑。恢复令牌的现有事务也在末端调用同一检查，不嵌套事务。

目标身份有效性仍由既有临时配对/身份服务锁定重核；GuardTx 不读取身份、去重、token 表。独立 PG 限权格只授予 0117 两表 SELECT 即可完成检查。名单写者按身份行→policy 咨询锁排序，避免与签发事务已有身份行锁反转；replace 与 seed 各有实际 pg_locks 等待观测格，不靠睡眠猜测重叠。

HTTP 管理接口在人类会话与当前 active platform_admin 门后、PG 事务内再次核角色，拒所有 Authorization 头（包括 cookie 与 bearer 同带）。管理页只从服务器元数据取得可信 tenant，不接受页面自行创建 scope；名单 CAS 冲突要求刷新，不覆盖新修订。失败审计在数据库不可用时不能保证落盘，但请求始终拒绝，不暴露原 SQL/凭据。

生产接线只把旧 env 当幂等 seed：已存在的任何策略，包括明确空集合，均不覆盖。页面、选择和签发实时读 PG，错误返回暂不可用，不回退静态 env 或旧缓存。OAuth 重新选择沿用原始五分钟到期点，不能靠反复刷新延长授权。

双 Hub 格使用同进程内两套独立 HTTP 服务、PG 连接与加密状态库，真实 PG/真实席位服务，飞书上游为桩；不宣称两台部署主机或真实飞书/客户端已验收。覆盖跨 Hub 更新、旧页修订、空名单无 AG、PG 故障无静态回退和异租户管理拒绝。

PG ledger 按迁移文件名与 digest 核对，不要求编号连续；相邻 0115/0116 后并入时可正常应用。最终集成仍须核 0115→0116→0117 槽位及旧迁移 digest 不变。

检查点二增量：两个新名单运行时仓储使用可信 tenant 的普通 AccessCtx，不继承原链路系统上下文；它不替代 WHERE、主体绑定或角色校验。名单 PG 读与最终事务检查的存储故障保留临时错误类别，OAuth callback 对此使用503 temporarily_unavailable，原鉴权拒绝仍按既有分支处理。前置边界闸曾检出一次测试夹具系统上下文增长，已改为测试访问上下文；闸基线未动，原失败与修正后三闸读数均归档于检查点二 SUPPLEMENT。
