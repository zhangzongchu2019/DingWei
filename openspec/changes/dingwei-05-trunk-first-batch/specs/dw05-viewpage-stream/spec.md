# Spec Delta

## Purpose

本变更把 ViewPage 的取数方式从「反复轮询状态」改为「每会话一条带 resume 位置的推送事件流，Web、CLI 与手机网页读同一条流」，并把「已读」这个状态从 0.5 中彻底去掉，目的是既去掉重复的状态查询，又让在途态不会被误读成「对方已看过」。涉及会话事件流、三端渲染面与注销期间的在途呈现三处。

## ADDED Requirements

### Requirement: DW05-VP-001 每会话一条事件流，三端同流，全程没有已读

每个会话 MUST 只有一条推送事件流，该流 MUST 带 resume 位置。Web、CLI 文本与手机版网页 MUST 读同一条流，同一会话在三端 MUST 呈现一致。0.5 MUST NOT 有「已读」这个状态：任何界面 MUST NOT 出现「已读」「对方已查看」或同义字样。手机侧 MUST 只做手机版网页，MUST NOT 做原生 App、MUST NOT 碰推送通道与商店签名。

#### Scenario: DW05-VP-001-S01 三端读同一条流

- **WHEN** 同一个会话分别在 Web、CLI 文本与手机版网页上打开
- **THEN** 三端 MUST 读同一条事件流，呈现的事件集合与顺序 MUST 一致，MUST NOT 各自另起一套轮询接口

#### Scenario: DW05-VP-001-S02 断线重连按 resume 位置续读

- **WHEN** 任一端断线后重连，并带上它最后确认的 resume 位置
- **THEN** 服务端 MUST 从该位置之后继续推送，MUST NOT 重放已确认的部分、MUST NOT 留下空档

#### Scenario: DW05-VP-001-S03 切后台回来按 resume 位置补

- **WHEN** 手机版网页被切到后台一段时间后回到前台
- **THEN** 它 MUST 按自己最后确认的 resume 位置补齐期间的事件，MUST NOT 全量重拉、MUST NOT 丢掉期间的事件

#### Scenario: DW05-VP-001-S04 界面上不存在已读

- **WHEN** 检查任意一端在任意状态下的全部文案
- **THEN** MUST NOT 出现「已读」「对方已查看」或任何暗示人或 agent 看过的字样；「已存到目标机」MUST 只表示写进了目标机

#### Scenario: DW05-VP-001-S05 注销期间显示为等待对方设备上线

- **WHEN** 一条消息因对方设备注销而停在「已受理待投」
- **THEN** 界面 MUST 显示为「等待对方设备上线」一类的在途态并带上自某时刻起等待的相对时刻，且该在途态与「已送达」MUST 在文案、图标、颜色三者上都分开

#### Scenario: DW05-VP-001-S06 续投成功不插入补偿状态

- **WHEN** 对方设备重新登录、原消息续投成功
- **THEN** 状态 MUST 从「等待对方设备上线」直接走到「已送达」，MUST NOT 插入任何「已读」或「已处理」一类的补偿性状态

#### Scenario: DW05-VP-001-S07 迟到的交付上报不让界面倒退

- **WHEN** 一条已显示为「已交给 agent」的消息又收到迟到的交付上报
- **THEN** 界面 MUST 保持原状态，MUST NOT 倒退回在途态、MUST NOT 显示成第二次交付

#### Scenario: DW05-VP-001-S08 bridge 重启不自记 resume 位置

- **WHEN** bridge 重启
- **THEN** 它 MUST 从事件流带来的、自己最后确认的位置继续，MUST NOT 以本地另存的位置为准
