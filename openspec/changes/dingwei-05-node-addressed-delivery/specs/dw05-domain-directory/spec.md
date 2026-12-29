# Spec Delta

## Purpose

以域为单位注册与周知，让寻址不依赖全局名册，也不依赖广播。涉及域的划分、节点注册与名字到密钥的绑定归属、地址周知的途径、可达性挡位的声明，以及单服务节点与对等组网两种形态的规模界五处。

## ADDED Requirements

### Requirement: DW05-DD-001 域是寻址与扩容的单位，注册是注册设备的副产品，地址不广播

域 MUST 是寻址与扩容的单位。节点注册 MUST 是「注册设备」这件事的副产品，该域的 Hub 因此天然知道域下有哪些节点。寻址 MUST 只需解析域；发信方 MUST NOT 需要一份全局名册。地址的周知 MUST 走带外一次，之后 MUST 靠信封自带（`in_reply_to` 与来信地址）。系统 MUST NOT 广播地址或名册。单个服务节点 MUST 至多承载 50 个 Orca 节点，底座 MUST 不少于 2 核、4 GB 内存、100 GB 盘；对等组网 MUST 可扩到 100 个；再多 MUST 经网关按域组。

#### Scenario: DW05-DD-001-S01 注册是注册设备的副产品，没有第二道注册

- **WHEN** 属主在某个域下注册一台设备
- **THEN** 该域的 Hub MUST 由此获得该节点的名字与公钥绑定，MUST NOT 要求属主再走一道独立的「地址注册」流程
- **AND** 查询「本域下有哪些节点」MUST 只读该 Hub 自己的记录，MUST NOT 向域外发起任何查询

#### Scenario: DW05-DD-001-S02 寻址只解析域，不需要全局名册

- **WHEN** 发信方要投给一个它此前从未投过的地址 `<节点名>@<域>`
- **THEN** 它 MUST 只需解析出该域的投递入口即可发出，MUST NOT 需要先拿到一份域下节点名册、MUST NOT 需要任何跨域的全局目录
- **AND** 节点名是否存在 MUST 由收信域的 Hub 判定并以具名结果回告，MUST NOT 要求发信方预先知道

#### Scenario: DW05-DD-001-S03 周知带外一次，之后靠信封带

- **WHEN** 甲方第一次需要让乙方知道自己的地址
- **THEN** 该地址 MUST 经带外途径交付一次；此后乙方 MUST 能从来信的发信地址与 `in_reply_to` 取得它，MUST NOT 需要再走一次带外
- **AND** 系统 MUST NOT 为此引入任何在线名录查询接口

#### Scenario: DW05-DD-001-S04 不广播，且四条理由各自成立

- **WHEN** 有人提议用广播来解决「让对方知道我的地址」
- **THEN** 该做法 MUST 被拒，理由 MUST 逐条成立：跨互联网没有广播这一层；按节点数是 N² 且要求各方共享状态，直接破掉「无共享状态」这条前提；它把拓扑泄漏给所有人；而它回答的并不是本问题——本问题是「甲怎么把自己的地址告诉乙」，广播回答的是「谁在线」
- **AND** 上述四条 MUST 各自可被单独检查，MUST NOT 只写一句汇总性的「不广播」

#### Scenario: DW05-DD-001-S05 单服务节点的规模与底座

- **WHEN** 交付一个单服务节点形态的部署
- **THEN** 它 MUST 至多承载 50 个 Orca 节点，底座 MUST 不少于 2 核、4 GB 内存、100 GB 盘；超过 50 个 MUST 被判为不合规并拒绝接纳新节点，MUST NOT 以降级服务的方式继续接纳

#### Scenario: DW05-DD-001-S06 对等组网扩到 100，再多经网关按域组

- **WHEN** 采用对等组网形态
- **THEN** 规模 MUST 可扩到 100 个 Orca 节点；再往上 MUST 经网关按域组，MUST NOT 靠把单个域撑大来扩
- **AND** 跨域的消息 MUST 只经网关按域转，网关 MUST NOT 需要知道域内有哪些节点

### Requirement: DW05-DD-002 可达性声明取 `UnavailableStoreForward`，三挡名字是借词不是对齐目标

节点 MUST 声明一个可达性挡位，取值 MUST 限于 `SessionOnly`、`PeriodicallyAvailable`、`UnavailableStoreForward` 三者之一，字面 MUST 与 `draft-chapman-a2a-offline-delivery-00` 原文一致、MUST NOT 自造。DingWei 的节点 MUST 声明为 `UnavailableStoreForward`。该草案 MUST 只作借词来源、MUST NOT 作对齐目标。

#### Scenario: DW05-DD-002-S01 三挡字面一字不差

- **WHEN** 校验可达性声明的取值集合
- **THEN** 它 MUST 恰为 `SessionOnly`、`PeriodicallyAvailable`、`UnavailableStoreForward` 三个字面，大小写 MUST 与草案原文一致
- **AND** 出现任何自造的同义挡位名（例如 `offline`、`store-and-forward`、`always-on`）MUST 被判为不合规

#### Scenario: DW05-DD-002-S02 DingWei 节点声明为 `UnavailableStoreForward`

- **WHEN** 读取一个 DingWei 0.5 节点的可达性声明
- **THEN** 它 MUST 是 `UnavailableStoreForward`；发信方 MUST 据此知道「对端可能长期不在线、消息要先被收下再等它来拉」
- **AND** 系统 MUST NOT 因为某个节点此刻恰好在线就把它改报成 `SessionOnly`

#### Scenario: DW05-DD-002-S03 草案只作借词来源，六条理由各自成立

- **WHEN** 有人主张把 DingWei 的投递面对齐到 `draft-chapman-a2a-offline-delivery-00`
- **THEN** 该主张 MUST 被拒，理由 MUST 逐条成立：该草案 stream 为 null；不属任何 WG；状态为 Experimental；无 IANA 注册；自报只有一个实现
- **AND** 本变更从它借用的 MUST 只有那三个挡位名这一件事，MUST NOT 借用它的状态机、接口或回执格式

#### Scenario: DW05-DD-002-S04 草案到期或改名不触发行为变更

- **WHEN** 该草案到期、改名、被取代或被撤回
- **THEN** DingWei 的三个挡位字面 MUST 保持不变、行为 MUST NOT 因此改变；系统 MUST NOT 为跟随该草案而发起任何变更
