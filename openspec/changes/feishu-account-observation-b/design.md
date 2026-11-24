## 冻结设计
6b233430 DESIGN.md §7、§10。仅B；A分支dad976f7为基。不修改认证归属或授权能力。
## 存储与隐私
观察只在身份PG0119；SQLite无需新迁移。机器人account proof由可信适配器构造，经容量和TTL有界的DBQueue内存旁路传至成功认证挂点，不把新增union_id／完整profile持久化到普通队列；崩溃允许漏采，下一次成功认证补齐，无后台补采。OAuth经extwire完整签发后按seat.OwnerLC与当前权威引用观察，不接收上游或本地token。
## 权限与期限
观察保留source_kind/source_issuer原域，当前权威重核owner/app/tenant/subject，冲突union不覆盖。不跨域合并；展示可保留分行。N3非渲染内核认当前active本人，拒Agent bearer／legacy旁路，GET无副作用，服务端掩码，no-store。观察30天、类型化最小审计7天，独立有界清理。
## 失败策略
成功认证后的附加写限200ms，只报类型化有限结果，不含PII／异常消息；错误不回滚认证，不重放原始profile。配置缺可信bot域时跳过该来源，不猜映射。

## 接口与有限结果（FR1-009／010）
内部ObserveVerifiedAccount只接owner、来源kind／issuer／authority_ref、app／tenant／subject／可空union／epoch；不接token或原始profile。成功observed与union冲突conflict记录最小审计；denied／unavailable／cleanup_unavailable仅作有限结果类型，失败不向认证调用方返回错误。
GET /api/console/me/feishu-accounts仅返回accounts（source、source_issuer、app_id、status、open_id_masked、union_id_masked、可空verified_at／last_seen_at）、固定notice、limit和observation_enabled。错误为401 unauthenticated、403 new_platform_required／must_change_password／inactive、405 method_not_allowed、503 account_observation_unavailable，不带原始错误。无效及已吊销会话沿N3内核归401；页面沿现有守卫跳转，API始终不重定向。新观察接口不改变原登录或令牌签发结果。
同号FR1-009／010在A历史变更里仅描述“Phase A自身不新增B”，本capability实现总设计的Phase B，不把A排除范围解释为全平台永久禁令。归档时须保留各Phase的范围，独立复核待qwen。
