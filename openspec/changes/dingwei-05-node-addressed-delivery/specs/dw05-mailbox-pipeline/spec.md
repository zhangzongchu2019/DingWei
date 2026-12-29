# Spec Delta

## Purpose

本变更把投递面的核心表述从「一条队列从头通到尾」改为「信箱是核心、队列是管道」，目的是让两种有界物各走各的处置——队列触顶是拒收，信箱触顶是作废并回告——而不是把它们混成一种。涉及发信域 Hub 的 `outbox` 与三道闸、收信域 Hub 的信箱到期与配额、三种具名结果与重试指引、准实时两个数的前提与时钟域四处。

## ADDED Requirements

### Requirement: DW05-MP-001 信箱是核心、队列是管道，两种有界不是一种

投递面 MUST 按两种物件表述：**信箱**是核心，负责收下并持有消息；**队列**是管道，只负责把消息从一处搬到另一处。发信域 Hub MUST 持有一个 `outbox`，它 MUST 是管道、MUST NOT 被当作信箱。两种有界 MUST NOT 被当成一种：队列的界触顶 MUST 是拒收，信箱的界触顶 MUST 是作废并回告。信箱 MUST NOT 有排空义务。信箱 MUST NOT 承诺投递顺序。

#### Scenario: DW05-MP-001-S01 `outbox` 是管道，有自己的编号需求

- **WHEN** 检查发信域 Hub 的 `outbox`
- **THEN** 它 MUST 由本需求与 `DW05-MP-002` 规定其界与触顶结果，MUST NOT 只作为 design 里的散文出现
- **AND** `outbox` MUST NOT 持有「已交到对端、等人来取」的消息——那是收信域信箱的职责
- **AND** 三挡状态的产生点 MUST 分开：发信域 Hub 受理并入 `outbox` 时产生 `accepted`；**收信节点**确认落盘并把回执交回收信域 Hub 时产生 `stored`；收信节点把消息交给本地的 agent 并回出 ACK 时产生 `given`
- **AND** 收信域 Hub 把消息落进自己的信箱 MUST NOT 产生 `stored`——那一刻消息 MUST 仍停在 `accepted`；Hub 自己写一份入队凭据 MUST NOT 被当作「到了目标节点」

#### Scenario: DW05-MP-001-S02 两种有界各走各的处置

- **WHEN** 队列的界触顶与信箱的界触顶分别发生
- **THEN** 前者 MUST 以拒收收场：该消息 MUST NOT 被受理，发信方 MUST 立刻拿到 `queue_full`
- **AND** 后者 MUST 以作废并回告收场：该消息已被受理，系统 MUST 留下一条有记录的终局并 MUST 回告发信方，MUST NOT 当作拒收处理

#### Scenario: DW05-MP-001-S03 信箱没有排空义务

- **WHEN** 一条消息已进入收信域的信箱，而收信节点长期没有来取
- **THEN** 该状态 MUST 被当作合法常态；系统 MUST NOT 据此告警、MUST NOT 据此判为投递失败
- **AND** 系统 MUST NOT 实现任何「启动时排空收件箱」的动作——「投到了没人读」MUST NOT 被当作需要被清掉的异常

#### Scenario: DW05-MP-001-S04 信箱不承诺投递顺序

- **WHEN** 同一个发信方先后发出若干条消息
- **THEN** 收信节点取到它们的次序 MUST NOT 被承诺与发出次序一致；发信方 MUST NOT 依赖投递顺序，系统 MUST NOT 为保序而阻塞后发的消息

#### Scenario: DW05-MP-001-S05 不承诺顺序不等于面板可以乱序呈现

- **WHEN** 收信节点在面板上呈现一批已取到的消息
- **THEN** 呈现顺序 MUST 由本地自行决定并 MUST 稳定（同一批消息重复打开 MUST 得到同一个次序）
- **AND** 「投递不承诺顺序」MUST NOT 被用作「面板可以乱序」的理由；两者 MUST 被写成两件事

#### Scenario: DW05-MP-001-S06 收信节点来拉，至少一次加幂等，Hub 留到节点确认落盘

- **WHEN** 收信节点连上收信域 Hub 来取信箱里的消息
- **THEN** 投递 MUST 按「至少一次」语义交付，收信节点 MUST 按「发信节点地址 ＋ id」幂等去重，重复取到同一条 MUST NOT 被交付两次
- **AND** 收信域 Hub MUST 一直留着该消息直到节点**确认落盘**；仅发出去 MUST NOT 被当作已交付，节点未确认落盘前 MUST NOT 把它从信箱里清掉
- **AND** 节点确认落盘 MUST 产生 `stored`，MUST NOT 产生 `given`——`given` MUST 只在本地分发把消息交给 agent 之后由节点回出

### Requirement: DW05-MP-002 `outbox` 三道闸、具名队满，与准实时两个数的前提

`outbox` MUST 有三道闸：待投**条数**、待投**字节数**、**每对端待投数**。任一触顶 MUST 返一个具名的队满结果（`queue_full_count`／`queue_full_bytes`／`queue_full_per_peer`），MUST NOT 静默丢弃、MUST NOT 阻塞调用方。三个阈值本变更 MUST NOT 钉死，只定形状与具名。准实时那两个数 MUST 明写「以节点在线为前提」，离线那一段 MUST NOT 计入时延。

#### Scenario: DW05-MP-002-S01 条数闸触顶返 `queue_full_count`

- **WHEN** `outbox` 的待投条数已达上限，又来一条新消息
- **THEN** 该消息 MUST 被拒收并返 `queue_full_count`，MUST NOT 被受理、MUST NOT 被静默丢弃

#### Scenario: DW05-MP-002-S02 字节闸触顶返 `queue_full_bytes`

- **WHEN** `outbox` 的待投字节数已达上限，又来一条新消息（含「条数未到顶但单条很大」的情形）
- **THEN** 该消息 MUST 被拒收并返 `queue_full_bytes`；只看条数的实现 MUST NOT 算判到位

#### Scenario: DW05-MP-002-S03 每对端闸触顶返 `queue_full_per_peer`，一个慢对端不拖垮其余对端

- **WHEN** 某一个对端长期取不走消息，它名下的待投数已达每对端上限，此时又来一条发往**该对端**的消息，以及一条发往**另一个健康对端**的消息
- **THEN** 发往该对端的那条 MUST 被拒收并返 `queue_full_per_peer`；发往健康对端的那条 MUST 被正常受理
- **AND** 只有总条数与总字节两道闸的实现 MUST NOT 算判到位——它数不出「单个对端吃满了整条管道」这一情形

#### Scenario: DW05-MP-002-S04 触顶既不静默也不阻塞

- **WHEN** 任一道闸触顶
- **THEN** 调用方 MUST 立刻拿到对应的具名队满结果，MUST NOT 被阻塞等待、MUST NOT 拿到一个看起来成功的回应
- **AND** 触顶 MUST NOT 导致任何**已受理**消息被丢弃——闸只管拦住新来的

#### Scenario: DW05-MP-002-S05 阈值不在本变更钉死

- **WHEN** 审阅本变更是否给出了三个阈值的数值
- **THEN** 本变更 MUST 只定三道闸的形状与触顶结果的具名，MUST NOT 钉死任何数值；数值 MUST 另立待测，并 MUST 在那一单里写明是在哪种底座上量到的

#### Scenario: DW05-MP-002-S06 准实时两个数以节点在线为前提

- **WHEN** 验收「100 条里至少 95 条 5 秒内到对端」与「不可投递 60 秒内回告」这两个数
- **THEN** 二者 MUST 以收信节点在线为前提；节点离线的那一段 MUST NOT 计入时延，MUST NOT 据此判这两个数不达标
- **AND** 离线期间的消息 MUST 由消息到期（`DW05-MP-003`）与 `expired_unclaimed`（`DW05-MP-004`）兜住，MUST NOT 被判为 `undeliverable`

#### Scenario: DW05-MP-002-S07 计时起点与测量点在同一时钟域

- **WHEN** 取那 5 秒的读数——计时起点取服务端受理时刻，而测量点是对端落盘、由对端上报
- **THEN** 计时起点与测量点 MUST 在同一时钟域；跨时钟域取差 MUST 被判为无效读数
- **AND** 上报自身的时延 MUST 被明确声明为计入或排除，MUST NOT 含糊；条文 MUST NOT 只写「两端计时以服务端时刻为准」就算定清楚——对端落盘那一刻的时刻来源 MUST 一并写明

### Requirement: DW05-MP-003 消息到期，作废是有记录的终局并且必须回告

消息 MUST 有到期（TTL）。「已 `accepted` 的消息 MUST NOT 丢失」MUST 被写准为「MUST NOT **静默**消失」，MUST NOT 被读成「永不作废」。作废 MUST 是一个有记录的终局，并且 MUST 回告发信方。信箱配额淘汰 MUST 走同一条路：MUST 留记录、MUST 回告，MUST NOT 静默偏离。系统 MUST NOT 保留任何做不到的「永不丢失」承诺。

#### Scenario: DW05-MP-003-S01 到期产生有记录的终局并回告

- **WHEN** 一条已进入信箱的消息到了它的 TTL 而仍无人来取
- **THEN** 系统 MUST 把它置为一个终局并留下可按消息 ID 复查的记录，且 MUST 回告发信方；该消息 MUST NOT 悄悄从信箱里消失

#### Scenario: DW05-MP-003-S02 配额淘汰与到期走同一条路

- **WHEN** 信箱的配额触顶，系统需要腾出位置
- **THEN** 被淘汰的那条 MUST 同样留下有记录的终局并 MUST 回告发信方，MUST NOT 被静默删除
- **AND** 「配额淘汰」MUST NOT 被实现成一条绕开回告的捷径——只删不告 MUST 被判为不合规

#### Scenario: DW05-MP-003-S03 「不得丢失」的真实含义（对照断言）

- **WHEN** 审阅「已 `accepted` 的消息 MUST NOT 丢失」这句话与信箱配额淘汰是否相容
- **THEN** 该句 MUST 被读成「MUST NOT 静默消失」：一条已 `accepted` 的消息**可以**走到作废这个终局，但 MUST 留记录且 MUST 回告
- **AND** 任何把它读成「永不作废」的条文 MUST 被判为做不到的承诺并 MUST 被改掉，MUST NOT 以「配额永远够用」为由留着它

#### Scenario: DW05-MP-003-S04 回告送不到也要留记录

- **WHEN** 一条消息被作废，而回告发信方这一步当时送不出去
- **THEN** 那条终局记录 MUST 仍然留下；回告 MUST 被当作待办继续投，MUST NOT 因回告失败就把终局记录一并撤掉
- **AND** 系统 MUST NOT 因为「回告没送到」就把该消息改判回未作废

#### Scenario: DW05-MP-003-S05 TTL 由发信方给、由收信域判

- **WHEN** 一条消息带着发信方给的 TTL 进入收信域的信箱
- **THEN** 到期与否 MUST 由收信域的服务端时刻判定，MUST NOT 由发信方自报时刻判定
- **AND** 发信方未给 TTL 时 MUST 取该域的缺省值，MUST NOT 当作「永不到期」

### Requirement: DW05-MP-004 三种具名结果、重试指引，与 `given` 之后的可选终态

投递 MUST 给出三种互斥且具名的结果：`queue_full`（队满，拒收）、`undeliverable`（不可投递，投不到）、`expired_unclaimed`（无人接，收下了但到期没人取）。名字 MUST 是发信方的 LLM 读得懂的字面，MUST NOT 只给数字码。每个结果 MUST 带一个具名的重试指引。`given` 之后的终态 MUST 只作 A2A 扩展的**可选**终态，MUST NOT 改 DingWei 自身的职责边界。

#### Scenario: DW05-MP-004-S01 三种结果互斥且具名

- **WHEN** 一次投递没能走到 `given`
- **THEN** 发信方拿到的结果 MUST 恰为 `queue_full`、`undeliverable`、`expired_unclaimed` 三者之一，MUST NOT 同时取两个、MUST NOT 落到一个兜底的「失败」上
- **AND** 三者 MUST 可被单独检查：`queue_full` 的消息从未被受理，`undeliverable` 的消息受理了但投不到，`expired_unclaimed` 的消息已被收下但到期没人取

#### Scenario: DW05-MP-004-S02 三种结果的重试指引相反

- **WHEN** 发信方读到其中任一结果
- **THEN** 它 MUST 同时拿到一个具名的重试指引：`queue_full` 配 `retry_after`（等一会儿重试）、`undeliverable` 配 `use_another_route`（换条路）、`expired_unclaimed` 配 `do_not_retry`（绝不该重试）
- **AND** 系统 MUST NOT 给出与结果不匹配的指引

#### Scenario: DW05-MP-004-S03 不得只给数字码

- **WHEN** 检查回给发信方的结果字段
- **THEN** 它 MUST 带上述可读字面，MUST NOT 只给一个数字码或一个需要查表才能读懂的缩写
- **AND** 理由 MUST 写进件：三者处置相反，混成一个「失败」必然导致对不该重试的那一类反复重试，形成重试风暴

#### Scenario: DW05-MP-004-S04 `expired_unclaimed` 的子原因必填

- **WHEN** 一条消息以 `expired_unclaimed` 收场
- **THEN** 它 MUST 带一个必填子原因，取值 MUST 限于 `ttl_elapsed`（到了 TTL 没人取）与 `mailbox_quota`（信箱配额淘汰）
- **AND** 子原因缺失 MUST 被判为不合规，MUST NOT 以空值或「其它」兜底

#### Scenario: DW05-MP-004-S05 `given` 之后的终态是可选扩展

- **WHEN** 对端作为 A2A 扩展回出一个 `given` 之后的终态 `handled`
- **THEN** DingWei MUST 原样记下并可呈现给发信方，但该终态 MUST NOT 成为 DingWei 的职责——责任仍止于 `given`

#### Scenario: DW05-MP-004-S06 终态缺失的三条 MUST NOT

- **WHEN** 一条消息已进入 `given`，而对端始终没有回出 `handled`
- **THEN** DingWei MUST NOT 等待该终态、MUST NOT 因该终态缺失而重投、MUST NOT 把该终态缺失报成投递失败
- **AND** 该消息对发信方 MUST 仍显示为 `given`，MUST NOT 被改判成三种具名结果中的任何一个
