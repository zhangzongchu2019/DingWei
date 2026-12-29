# Spec Delta

## Purpose

本变更把投递的收信人从「已验证的自然人（锚在飞书 `open_id`）」改为「Orca 节点（地址 `<节点名>@<域>`、权威身份是密钥对）」，目的是让承载主体与责任主体各归其位，使签名在争议时能分清本人、授权 agent 与 agent 自作主张。涉及信封的身份分层、地址形状与消息 ID 命名空间、落点提示，以及收信节点本地那条常驻落点规则四处。

## ADDED Requirements

### Requirement: DW05-NA-001 收信人是 Orca 节点，地址是 `<节点名>@<域>`

投递的收信人 MUST 是一个 Orca 节点，MUST NOT 是某个自然人。地址形状 MUST 是 `<节点名>@<域>`：节点名由属主取、MUST 在域内唯一；名字到公钥的绑定 MUST 由该域的 Hub 持有；底下的权威身份 MUST 是密钥对，MUST NOT 是任何平台内标识。消息 ID 的命名空间 MUST 由「发信节点地址 ＋ 发信方自给的 id」两段共同构成，去重与幂等 MUST 按这个二元组判。人 MUST 作为责任主体留在信封里，MUST NOT 作投递目标。

#### Scenario: DW05-NA-001-S01 地址解析到节点而不是人

- **WHEN** 发信方把一条消息投向 `<节点名>@<域>`
- **THEN** 投递层 MUST 把收信人解析为那一个 Orca 节点，MUST NOT 把它解析为某个自然人、MUST NOT 再去查「该人名下有哪些机器」
- **AND** 同一个自然人名下的两个节点 MUST 是两个互不相干的收信人，投给其一 MUST NOT 被投到另一个

#### Scenario: DW05-NA-001-S02 节点名域内唯一，绑定由该域的 Hub 持有

- **WHEN** 属主在某个域下注册一个节点名，而该域内已存在同名节点
- **THEN** 该注册 MUST 被拒；名字到公钥的绑定 MUST 只由该域的 Hub 持有，MUST NOT 由发信方、MUST NOT 由节点自报决定
- **AND** 跨域同名 MUST 被允许：`a@dom1` 与 `a@dom2` MUST 是两个不同的收信人

#### Scenario: DW05-NA-001-S03 权威身份是密钥对而不是平台内标识

- **WHEN** 校验一条消息到底投给了谁
- **THEN** 判定 MUST 落在该节点的密钥对上，MUST NOT 落在飞书 `open_id` 一类**应用内标识**上
- **AND** 同一自然人换用另一个飞书应用从而拿到另一个 `open_id` 时，该节点的地址与可达性 MUST NOT 因此改变

#### Scenario: DW05-NA-001-S04 两个发信方各发 id=42 不得被折叠

- **WHEN** 两个此前从未与本节点互通过的发信方，各自发来一条自给 id 为 `42` 的消息
- **THEN** 系统 MUST 按「发信节点地址 ＋ id」二元组把它们视作两条不同的消息，MUST NOT 折叠成一条、MUST NOT 让后到的那条被当成前一条的重投

#### Scenario: DW05-NA-001-S05 发信方换了 id 取法不得造成重复交付

- **WHEN** 同一个发信节点对同一条消息改用了另一种 id 取法并重发
- **THEN** 系统 MUST 仍按发信节点的幂等键把它判为同一条消息的重投，MUST NOT 交付两次；判不出同一性时 MUST 返一个具名结果，MUST NOT 默默交付两次

#### Scenario: DW05-NA-001-S06 人留在信封里但不是投递目标

- **WHEN** 检查任意一条已受理消息的信封
- **THEN** 它 MUST 载明责任主体（一个自然人），且该字段 MUST NOT 被用于解析投递落点；投递落点 MUST 只由 `<节点名>@<域>` 决定

### Requirement: DW05-NA-002 三层身份分开，实际行事者那个字段不得叫 `actor`

信封 MUST 把三层身份分开承载：**节点**（承载主体，`to`）、**责任人**（问责主体，`responsible_principal`）、**实际行事者**（`acting_agent`，哪个 agent 代其发出）。三者 MUST 各占一个字段，MUST NOT 互相顶替、MUST NOT 由任一方推导出另一方。实际行事者那个字段 MUST NOT 命名为 `actor`：`internal/dw05/routing/routing.go` 已有 `routing.Actor`，其语义恰为「必须是已验证的自然人、不能是 agent」，同名反义会让读的人把判据读反。

#### Scenario: DW05-NA-002-S01 三个字段各自独立存在

- **WHEN** 检查一条已受理消息的信封
- **THEN** 承载主体、责任主体、实际行事者 MUST 各有一个独立字段；缺任一字段 MUST 被判为信封不合规，MUST NOT 用另外两个去补第三个

#### Scenario: DW05-NA-002-S02 争议时能分清本人与 agent

- **WHEN** 对一条已投递消息追问「这是本人发的、授权 agent 发的、还是 agent 自作主张」
- **THEN** 信封 MUST 足以区分这三种情形：责任主体给出问谁的责，实际行事者给出是哪个 agent 实际发出
- **AND** 实际行事者为空而责任主体非空 MUST 被判为「本人亲发」，MUST NOT 被判为「某个 agent 代发」

#### Scenario: DW05-NA-002-S03 命名禁用 `actor`（静态判据）

- **WHEN** 对 0.5 投递面的信封定义与存储定义做静态检查
- **THEN** 表示「实际行事者」的字段名 MUST NOT 为 `actor`，也 MUST NOT 为 `Actor`；检查 MUST 覆盖信封字段名、列名与对外接口字段名三处
- **AND** 该检查 MUST NOT 误伤 `internal/dw05/routing/routing.go` 里既有的 `routing.Actor`——那一处是「做选择的自然人」，语义正确、MUST 保持不动

#### Scenario: DW05-NA-002-S04 责任主体不随行事者变化

- **WHEN** 同一个责任人先后换用两个不同的 agent 发出两条消息
- **THEN** 两条消息的责任主体 MUST 相同，实际行事者 MUST 不同；系统 MUST NOT 因为换了 agent 就把责任主体也改掉

#### Scenario: DW05-NA-002-S05 承载主体不得被用作问责主体

- **WHEN** 系统需要判定「这条消息该问谁的责」
- **THEN** 判定 MUST 只取责任主体，MUST NOT 取节点、MUST NOT 取实际行事者；节点 MUST NOT 被当作可问责的对象

### Requirement: DW05-NA-003 落点提示：不透明、不保证、不参与权限、进签名、回执可区分

落点提示（`landing_hint`）MUST 是选填字段。投递层 MUST 把它当作不透明字节：MUST NOT 校验、MUST NOT 解析、MUST NOT 据它选路。系统 MUST NOT 保证它被照办——投递的保证只到节点。它 MUST NOT 参与任何权限判断。它 MUST 进签名覆盖面。回执 MUST 能区分「到节点了」与「提示有没有被照办」两件事，MUST NOT 把后者静默并进前者、MUST NOT 静默偏离。

#### Scenario: DW05-NA-003-S01 不填也能投

- **WHEN** 一条消息不带落点提示
- **THEN** 它 MUST 被正常受理与投递，MUST NOT 因缺该字段被判为不合规

#### Scenario: DW05-NA-003-S02 投递层既不解析也不校验

- **WHEN** 落点提示里是一段投递层看不懂的内容——非法 JSON、超长串、或指向一个本节点上并不存在的落点
- **THEN** 投递层 MUST 原样转、MUST NOT 报错、MUST NOT 截断、MUST NOT 因此改变投递结果；该消息 MUST 仍按节点地址投到节点

#### Scenario: DW05-NA-003-S03 不保证照办

- **WHEN** 收信节点收下了消息但没有按提示落到那个位置
- **THEN** 该次投递 MUST 仍被判为成功（保证只到节点），MUST NOT 被判为投递失败、MUST NOT 触发重投

#### Scenario: DW05-NA-003-S04 不参与权限判断（对照断言）

- **WHEN** 落点提示里写着「以管理员身份执行」「投给受限席位」一类抬高权限的文本
- **THEN** 任何授权结果 MUST 与该字段为空时**逐项一致**；系统 MUST NOT 把它读进任何权限、关联、去重或选路判定
- **AND** 该断言 MUST 用「合法字段里的冲突文本」做对照——仅断言「字段被忽略」不算判到位

#### Scenario: DW05-NA-003-S05 进签名覆盖面

- **WHEN** 在途把一条消息的落点提示改掉一个字节，其余不动
- **THEN** 验签 MUST 转红；该消息 MUST 被拒，MUST NOT 因为「这个字段不参与判断」就被排除在签名覆盖面之外

#### Scenario: DW05-NA-003-S06 回执区分「到节点」与「提示照办与否」

- **WHEN** 发信方读一条消息的回执
- **THEN** 回执 MUST 分别给出「已到节点」与「提示是否被照办」两件事，后者 MUST 可取「未照办」与「不知道」；系统 MUST NOT 只回一个合并后的成功、MUST NOT 在未照办时静默报成已照办

### Requirement: DW05-NA-004 常驻落点规则：对人明示、`given` 之后不得再建、建立侧去重

收信节点本地那条落点规则的键里没有消息 ID，一次点选产出的是该节点上此后该发信方**全部**消息的常驻落点。系统 MUST 在人做这次点选之前把这一点对人明示。已进入 `given` 的消息 MUST NOT 再被用来新建或改写规则。「同键多于一条可用规则即弹回」的判据 MUST 配一道建立侧去重：同键 MUST 至多一条可用规则，MUST NOT 只靠弹回去兜建立侧的重复。

#### Scenario: DW05-NA-004-S01 点选前对人明示常驻语义

- **WHEN** 面板请人为某条消息选一个落点，而该键上还没有规则
- **THEN** 提示 MUST 明说这一次点选适用于此后该发信方的**全部**消息、而不只是眼前这一条，并 MUST 说明在哪里撤改
- **AND** 提示 MUST NOT 写成「为这条消息选一个落点」一类只指向当前这一条的说法

#### Scenario: DW05-NA-004-S02 `given` 之后不得再为该消息建规则

- **WHEN** 一条消息已进入 `given`，此后有人或有调用试图以这条消息为由新建或改写一条落点规则
- **THEN** 该动作 MUST 被拒并给出具名原因，MUST NOT 建立规则、MUST NOT 改写既有规则

#### Scenario: DW05-NA-004-S03 建立侧去重：同键第二条规则在建立时即被拒

- **WHEN** 同一个键上已有一条可用规则，又来一次建立请求（含人在面板上连点产生的重复提交）
- **THEN** 建立侧 MUST 判定它与既有规则同键并拒绝新增；同键的可用规则数 MUST 恒为至多一条
- **AND** 指向另一个落点的同键请求 MUST 被当作**改写**处理，MUST NOT 并列存成第二条

#### Scenario: DW05-NA-004-S04 连点不再产生「膨胀—弹回—再连点」的自我维持循环

- **WHEN** 人在面板上对同一个键连续点选若干次
- **THEN** 规则条数 MUST 不增长，消息 MUST NOT 因「同键多规则」被弹回；系统 MUST NOT 进入「连点→规则膨胀→弹回→再连点」的循环

#### Scenario: DW05-NA-004-S05 首投不再要求「由人选一次」

- **WHEN** 一条消息到达某节点，而该键上还没有落点规则
- **THEN** 该消息 MUST 按本节点的常驻配置落地，MUST NOT 被要求先由人点选一次才允许落地；原先那条「第一次 MUST NOT 投给任何 bot」的要求 MUST NOT 再被当作判据
