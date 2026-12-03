# extseat-lifetime Specification

## Purpose
本变更把有效外部令牌十四天与临时编组七天的窗口改为十五天，并让成功鉴权在事务中按一小时阈值节流续期，目的是保持活跃外部协作而避免轮询写放大。涉及 extseat 与 tempgroup，不影响消息七天独立绝对到期、撤销和过期对象不自动复活的边界。

## Requirements

### Requirement: R62TTL-001 临时组七天
场景标题沿已归档编号保留旧称，实际输入与判据按本次十五天裁定更新。临时AG MUST 从创建或合法续期使用360小时窗口（本次㊿-补228将原168小时改为360小时，保留原需求编号与标题以便归档）；now达到存储expires_at时 MUST 拒绝，不依赖扫描及时性，不自动重开。

#### Scenario: R62TTL-S001 七天组边界
- **WHEN** 固定钟位于组360小时前一微秒、恰360小时和后一微秒，令牌有效期单独保持有效
- **THEN** 前者可用且扫描不解散，后两者拒绝且扫描解散；消息TTL仍168小时

### Requirement: R62TTL-002 消息独立绝对到期
新外部inbox/outbox消息及send_key MUST 在受理时持久化七天expiry；令牌和组续期MUST NOT延长该消息。已持久expiry MUST NOT批量回改，无新增迁移。

#### Scenario: R62TTL-S002 两方向七天边界
- **WHEN** 消息已受理且令牌/组随后合法续期，再到达消息七天前一微秒、恰七天或后一微秒
- **THEN** 前者可领取/投影，后两者按message_expired终结且不再交付，原expiry不变。

#### Scenario: R62TTL-S003 存量旧expiry
- **WHEN** 服务重建读取已有三天AG和二十四小时消息
- **THEN** 不回填为七天；消息仍按原时刻到期，新受理消息才用七天。

### Requirement: R62TTL-003 续期事件与令牌边界保留
TokenTTL MUST 为360小时；成功鉴权交互含Check/Wait MUST 在同一事务续令牌及本席仍有效AG。内部发外部的新受理发送和首次有效received ACK MUST 保留既有原子触达；重复业务事件不再触达，但每次独立成功鉴权仍可合法续期。过期/解散/撤销或代际不符的对应授权 MUST 拒绝续期和通信，既有routing身份的普通授权可用性不被旧AG失效额外封锁；消息expiry不得延长。

#### Scenario: R62TTL-S004 轮询和幂等重试
- **WHEN** 外部经真实Gateway调用MCP/REST Check或Wait，或内部受理新发送；已有ID被重放
- **THEN** 成功鉴权与新受理按节流续有效AG，消息/去重ID及expiry不改；重放事件无新的组use键

#### Scenario: R62TTL-S005 十四天令牌边界
- **WHEN** 组保持有效而时钟为token360小时前一微秒、恰360小时或后一微秒
- **THEN** 前者可鉴权续令牌及有效组，后两者TokenExpired且无续期写入

### Requirement: EXTRENEW-001 续期持久写节流
令牌与临时组续期 MUST 使用1小时共享节流，存储expiry>now+360小时-1小时时不执行续期UPDATE；等于或小于阈值且授权仍有效时续到now+360小时。MUST 通过数据库锁串行化并发，不依赖进程缓存；轮询 MUST NOT 创建组使用事件键。已有短窗口但仍有效对象可在成功交互立即升级；已存消息expiry不改。

#### Scenario: EXTRENEW-S001 高频及并发鉴权
- **WHEN** 小时内重复鉴权，整小时16个并发鉴权，并重建服务实例
- **THEN** 小时内续期UPDATE为0，整点各token/组仅1次；不新增np_temp_group_use，重启不额外写入

#### Scenario: EXTRENEW-S002 过期存量不自动恢复
- **WHEN** 旧7天组已经到期或手动解散，外部发/内部发或调用续期，或只重新认证换token
- **THEN** 不重开旧AG或复活旧件；原期限/墓碑保持，需另走已授权新建关系或等待业主裁定
