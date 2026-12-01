# 设计

## 十五天与不重开
TokenTTL/GroupTTL=360小时，MessageTTL=168小时不动。现存expiry不后台回填，仍有效者在合法鉴权/发送发生时升级；到期值判断保持now<expires_at，到点即拒，不靠扫描器。撤销、代际、成员、目标与租户检查沿原路径。新组/新token采用新窗口，普通永久组无expiry不额外设置TTL。

## 成功鉴权与组
Gateway每个成功鉴权交互含Check/Wait均走Authenticate；其事务先load令牌/身份，RecheckGroup锁内核有效AG，再重采样时钟，调用Groups.RenewGroup并续token。失败整体回滚，不留下半续约。routing或普通组升级身份原本能在旧AG失效后继续认证，本单保留；其失效AG绝不续。RenewGroup复核code/generation、过期和dissolved，不接受客户端发起或自动重建。内部EnqueueFromHelper既有受理/去重路径仍调用TouchGroup，复用同一续期函数。

## 一小时写节流（EXTRENEW-001）
共享RenewalWriteInterval=1小时。若存储expiry>now+360小时-1小时，不执行续期值UPDATE；恰一小时允许刷新到now+360小时。令牌行/组行锁串行化同一对象的并发鉴权，因此16并发轮询也只产生一次token和group UPDATE。用expiry而非缓存或last_auth_at推断，重启不重置节流，旧14/7天有效存量立即升级。安全的最坏滑动窗口为14天23小时，节流损失不足1小时，只占十五天0.278%；每个对象常规续期UPDATE上限24次/日，远少于25秒Wait约3456次/日。

last_auth_at随实际续期UPDATE落盘，表示最近持久续期检查点，不再逐个认证请求写；load仍核持久last_auth_at/last_seen_at的回拨以及锁等待后的checkedAt、过期、撤销与代际。不是逐请求认证审计。

这是续约UPDATE节流，不声称消除既有FOR UPDATE行锁/WAL、presence、每条消息责任/幂等事件写。接受发送/首次ACK仍持久事件键，不因续期节流取消去重；轮询不新增事件键。不增schema，回退旧代码仍按存储expiry处理，不自动缩短新到期值。

## 过期恢复决策
已给组长R1～R3选项，优先既有重新认证加显式新建授权。Reauthenticate沿原策略抬auth_generation并换token，不改旧AG墓碑或expiry。自动重开原AG或外部先发触发重建涉及恢复通信授权，等待业主；本单不实现，不对旧消息/投递终态复活。

## 验证
固定钟15天边界前/点/后；真实PG触发器数UPDATE，小时内多次及整点16并发（19次总鉴权仅各1次续期UPDATE）；真实内部发送、7天消息不延长；实际MCP/REST Check/Wait各一格；已过期/解散/代际不符续期拒，旧存量重认证不重开。撤修分别打TTL、鉴权续组、token/group节流、内部受理触达、过期栅栏和消息独立性，必须业务断言红。

补充回归覆盖：legacy与routing-enabled配对均验鉴权续组，路由模式内部受理真PG；真实Gateway四格使用ExternalGroups开启路径。令牌UPDATE触发器故障时鉴权失败，先前组续约同事务回滚，避免半续期。两处原组边界夹具单独延长token以免同15天先被token拒绝，原组断言保留。
