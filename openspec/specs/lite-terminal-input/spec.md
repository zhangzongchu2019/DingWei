# lite-terminal-input Specification

## Purpose
外部 lite 终端的被动输入安全内核：复用内部 CLIAdapter 的同一 write_lock 与 InjectionCoordinator，提供本地 epoch／输入摘要回执、同 seq 一次声明、unknown/epoch/连续确认与未知物理写语义；默认无绑定、无写者、不能启动 CLI，不注册 HTTP／WS／凭据或新 scope。真实 C1 生产装配、CLI 启动与首次注入授权依赖 L04／P2f，尚未完成，本能力不代替该授权。

## Requirements

### Requirement: L05A-001 被动绑定与连接世代

输入内核 MUST 复用所给CLIAdapter的同一write_lock及InjectionCoordinator，默认无绑定、无写者、不能启动CLI。只有装配层显式提供已就绪boot pin和写者后才建立epoch；重连以同一写锁串行轮换epoch与写者，旧输入及旧确认不得作用于新实例。此本地门不代替L04原scope首次注入授权。

#### Scenario: L05A-001-S01 未绑定不能借离线兼容
- **WHEN** 原协调器未绑定且begin可返回None，或boot未就绪
- **THEN** 内核写次数0，不能把None认作C1写授权

#### Scenario: L05A-001-S02 在写时替换连接
- **WHEN** 旧写者已开始且新连接请求轮换
- **THEN** 同锁等待旧写结束，再轮换epoch与写者；旧输入不送新实例

#### Scenario: L05A-001-S03 原协调器在外部轮换世代

- **WHEN** 原协调器在内核外部调用connect轮换epoch，而内核未重新绑定
- **THEN** connected为false，旧epoch人工输入写0字节，不能仅凭同一个协调器对象或在线布尔值沿用旧绑定

### Requirement: L05A-002 输入序列与不可变正文

内核 MUST 按epoch/input_seq保存有界摘要回执，仅接收连续正整数序号；同序号正文摘要固定，缺口和冲突均不写。物理写声明是一次CAS，先记录unknown再调用写者；成功才推进连续applied_seq，未知结果不得自动重放Enter或跳过后续确认。只裁剪已结算的已应用/未应用回执，旧已裁剪序号不能再写，摘要账本不保留输入原文。

#### Scenario: L05A-002-S01 同序号并发或未知重试
- **WHEN** 两调用争同一输入，或物理写部分发生后异常、原seq重试
- **THEN** 至多一次写声明，未知不改成成功/未收到，不二次调用写者

#### Scenario: L05A-002-S02 冲突与缺口
- **WHEN** 同seq换正文，或早前输入仍unknown、后续输入试图推进确认
- **THEN** 拒绝写入或延后，applied_seq不跨越未知输入

### Requirement: L05A-003 共享物理边界与原屏障

内核 MUST 在实际共享写锁内复核连接、epoch、活动事务和既有input_safety_reason；事务在办或CLI有模态/直接草稿则延后，首字节前再次复核并声明。交付注入仍走原CLIAdapter.inject_text，不复制或绕过其claim。写者异常只返回固定unknown，不在回执或日志带正文/异常原文。单个本地输入上限32KiB，超限拒绝不截断、不拆成多个Enter。

#### Scenario: L05A-003-S01 人工与投递并发
- **WHEN** 原inject_text正在写或准备，人工输入到达
- **THEN** 字节不交错，事务期间不开始新人工写；原模态/草稿负例写次数0

#### Scenario: L05A-003-S02 探测期间状态变化
- **WHEN** 探测后发生断线、连接替换或活动事务
- **THEN** 首字节前复核拒绝旧授权，未开始写的回执保持可辨的未应用状态

### Requirement: L05A-004 C1本地控制适配

控制适配 MUST 只接当前epoch的正整数control_seq，成功处理后记高水位，重复/迟到丢弃；grant/abort/view_state委托原协调器。完整view_state可替代旧快照；grant/abort序号缺口不能推断活动状态，关闭绑定并等待新epoch。新绑定在首个真实活动快照前保守等待prepare，不凭缺消息走fast grant。只导出原有有界安全事件，不实施网络C1通道。

#### Scenario: L05A-004-S01 迟到活动与重放
- **WHEN** fast grant后、claim前收到更高序号active，或重复旧控制帧
- **THEN** 原协调器撤销未claim的fast grant；旧控制不再改变状态

#### Scenario: L05A-004-S02 非快照缺口
- **WHEN** grant/abort的序号缺口使活动状态无法确认
- **THEN** 关闭绑定，不写；下一次显式绑定使用新epoch而非补猜旧活动状态

### Requirement: L05A-005 独立片与raw显式开关

本增量 MUST 默认关闭raw-key；显式开启只允许已就绪被动绑定，仍复用原写锁、协调器和模态/草稿探测。真实C1、CLI、WAN、首次注入授权保持BLOCKED；库不由launch/app自动启用，不改变四通讯scope、凭据或内部profile。DOM/raw模式纳入同seq不可变摘要，不允许换模式重试绕过原探测。

#### Scenario: L05A-005-S01 缺省关闭及模式冲突
- **WHEN** raw未显式开启，或同seq正文相同但输入模式改变
- **THEN** 不写；分别返回模式关闭或冲突，不能绕过原屏障

### Requirement: L05A-006 raw持有硬截止与无重放

raw缓冲 MUST 不超过4096字节，首个待写键建立单调时钟2s硬截止，同批后续键不能延长。到期逐个将未声明写的键结算not_applied、清除原文、拒新键；已声明进入物理写调用但未确认者结算unknown，后续返回不覆盖。独立定时器即使原5s准备或写者阻塞仍可结算；写前再验截止。超时回调不得写、不自动重放Enter。显式用户恢复只接新seq，unknown需先检查终端并重新绑定。

#### Scenario: L05A-006-S01 5s准备与2s持有交错
- **WHEN** 原InjectionCoordinator.begin正在5s准备，raw键在0s到达且2s时仍未grant
- **THEN** 2s逐seq退回not_applied、原文缓冲清空；4.999s grant只完成原投递，不补发旧raw键

#### Scenario: L05A-006-S02 部分写与未知
- **WHEN** raw物理写在截止前开始但2s仍未确认，其他键仍持有
- **THEN** 前者unknown、后者not_applied，晚成功/重试均不重放或改成未应用

#### Scenario: L05A-006-S03 溢出与探测期间到期
- **WHEN** 已持有4096字节又来新键，或探测返回前已到截止
- **THEN** 新键明确拒绝且不吞旧键；过期未声明键写0字节

### Requirement: L05A-007 逐序号结果与View固定呈现

被接纳raw键的最终结果 MUST 仅为applied（已应用）、not_applied（未应用）、unknown（未知），含原epoch/input_seq；held/writing只是本地中间态，不伪装最终结果。C1 DTO用固定文案：not_applied为「未应用，可由你决定重发。」且允许手动重发；unknown为「未知，请先查看终端；勿自动重发。」且不允许重发快捷动作。结果不含输入/异常原文。applied_seq不跨过未应用或未知，逐seq结果单独确认，不据此冒充整片C1接线完成。

#### Scenario: L05A-007-S01 结果闭集与误导防护
- **WHEN** C1消费三种最终回执或试图消费held中间态
- **THEN** 三种固定映射互异；held拒绝转换，unknown不能呈现为未应用可重发

### Requirement: L05A-008 有界结果保留与断线

内核 MUST 在接纳raw前预留有界结果槽；未确认结果不淘汰，槽满返回未接纳receipt_limit，不占seq/不写。最终结果保留原epoch直到显式ack；重连不迁移原文到新写者。显式用户恢复不会重写旧not_applied seq，unknown阻断恢复。C1驱动后续须在finish或有界轮询调用非阻塞flush；定时器仅过期、不泵写。当前仅被动API，生产接线仍BLOCKED。

#### Scenario: L05A-008-S01 结果背压与断线重连
- **WHEN** 结果槽满或断线时仍有持有键，随后新绑定/确认结果
- **THEN** 新未接纳键不写；旧键返回原epoch结果，确认后释放槽，旧键不作用新实例
