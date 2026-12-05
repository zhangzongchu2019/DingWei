## ADDED Requirements

### Requirement: L05A-001 被动绑定与连接世代

输入内核 MUST 复用所给CLIAdapter的同一write_lock及InjectionCoordinator，默认无绑定、无写者、不能启动CLI。只有装配层显式提供已就绪boot pin和写者后才建立epoch；重连以同一写锁串行轮换epoch与写者，旧输入及旧确认不得作用于新实例。此本地门不代替L04原scope首次注入授权。

#### Scenario: L05A-001-S01 未绑定不能借离线兼容
- **WHEN** 原协调器未绑定且begin可返回None，或boot未就绪
- **THEN** 内核写次数0，不能把None认作C1写授权

#### Scenario: L05A-001-S02 在写时替换连接
- **WHEN** 旧写者已开始且新连接请求轮换
- **THEN** 同锁等待旧写结束，再轮换epoch与写者；旧输入不送新实例

### Requirement: L05A-002 输入序列与不可变正文

内核 MUST 按epoch/input_seq保存有界摘要回执，仅接收连续正整数序号；同序号正文摘要固定，缺口和冲突均不写。物理写声明是一次CAS，先记录unknown再调用写者；成功才推进连续applied_seq，未知结果不得自动重放Enter或跳过后续确认。只裁剪已应用回执，旧已裁剪序号不能再写，不保留输入原文。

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

### Requirement: L05A-005 独立片与raw策略边界

本增量 MUST 默认关闭raw-key，策略未定时显式开关也不得转发、缓存或自动补发raw键。持有≤4KiB/≤2s及窗口超时结果另待组长裁定，不以本库通过宣称该分支完成。真实C1、CLI、WAN、首次注入授权保持BLOCKED；库不由launch/app自动启用，不改变四通讯scope、凭据或内部profile。

#### Scenario: L05A-005-S01 raw未就绪
- **WHEN** raw-key默认关闭，或显式开启但超时策略未定
- **THEN** 写者调用0且固定原因可见，原输入不被假称已应用

#### Scenario: L05A-001-S03 原协调器在外部轮换世代

- **WHEN** 原协调器在内核外部调用connect轮换epoch，而内核未重新绑定
- **THEN** connected为false，旧epoch人工输入写0字节，不能仅凭同一个协调器对象或在线布尔值沿用旧绑定
