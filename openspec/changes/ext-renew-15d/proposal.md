## Why
外部Agent即使持续成功鉴权并轮询，既有实现也只续令牌而不续临时编组，因而组七天后过期会阻断内部主动发信。业主已批准令牌与有效编组同为十五天并随成功鉴权交互自动续约。本变更解决该可复现机制，同时控制高频轮询的续期写放大，保留过期、解散、撤销与消息七天绝对到期边界，避免以修复为由自动重开既有授权。

## What Changes
- TokenTTL、GroupTTL改360小时；MessageTTL保持168小时。
- 成功Authenticate与内部成功受理发送续有效AG；令牌/组续期值最多每小时UPDATE一次，仍有效的短窗口存量可立即升级。
- 新增真实PG边界、SQL UPDATE触发器计数、真实MCP/REST轮询、过期不重开与撤修测试。
- 不迁移/批量改已有expiry、不重开过期存量、不部署、不推main、不改VERSION。

## Capabilities
### Modified Capabilities
- extseat-lifetime: 十五天令牌/临时组及鉴权续组、写节流。

## Impact
extshared、extseat、tempgroup及相关PG测试；Gateway沿已有逐请求Authenticate路径，无协议变化。

## 需求来源
[业主㊿-补228](https://git.code.tencent.com/wego-ai/dingwei/blob/e93d45db1/docs/rulings/S-TEAM-MIGRATE-HOSTED-20261017.md)，派单S-EXT-RENEW-15D-20261201；基r69 SOURCE03884457bd78c862f9bb0d32c87cee37f43338bf。

## 待确认假设
cyl现场是否属于“只轮询导致组过期而token仍有效”，须由prodops查证；代码机制不能替代现场事实。

## 待 PM 决策
- R1 存量恢复：建议保留既有可信重新认证/新建配对授权流程；可能新地址须确认。重认证仅换token，不重开旧AG。
- R2 同主体重认证自动重开旧AG：相当于恢复失效通信授权，需另定仅超时可恢复、内部目标同意、代际与审计；本单不实现。
- R3 外部先发触发恢复：当前过期AG发送也拒，先发不是既有绕行；自动重建同样需新授权裁定，本单不实现。
