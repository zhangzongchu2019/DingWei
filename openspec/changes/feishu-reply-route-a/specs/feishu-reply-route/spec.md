## ADDED Requirements

### Requirement: FR1-001 持久账本与装配
Hub MUST 用身份域 PG 账本和 SQLite 内部引用；迁移先于启用，运行期不得建表；默认关闭。

#### Scenario: FR1-001-01 判据
- **WHEN** 缺迁移或渠道域配置
- **THEN** 启用失败且不退到内存

### Requirement: FR1-002 原始发送身份
Hub MUST 从原始专属凭据连接捕获 stable Agent ID，异步与 reply-to-origin 保留；不得按同名当前连接猜测。

#### Scenario: FR1-002-01 判据
- **WHEN** 原连接离线后同名新席上线
- **THEN** 不得把旧消息映射给新席

### Requirement: FR1-003 父消息可信域
Hub MUST 仅使用认证个人消息 parent_id，并绑定 bot/app/tenant/epoch/收件人；root 或正文不作父消息。

#### Scenario: FR1-003-01 判据
- **WHEN** 跨域或伪造父消息
- **THEN** 拒绝正文投递且不回落

### Requirement: FR1-004 单次外发与未知诚实性
writer MUST 提交 sending 后至多调用一次 Send；丢回执为 unknown；持久 fence 不清理且满额拒绝。

#### Scenario: FR1-004-01 判据
- **WHEN** 发送成功但回填或 Ack 失败
- **THEN** 恢复只补账或 Ack，不再发送

### Requirement: FR1-005 入站跨库幂等
Hub MUST 按不可变 operation 冻结决定并唯一入 SQLite。PG pending 而 SQLite 明确失败只按原决定恢复；accepted 缺 SQLite 不自动重投。

#### Scenario: FR1-005-01 判据
- **WHEN** PG 接受决定后 SQLite 明确失败
- **THEN** 读回原 operation，不改目标或产生第二条投递

#### Scenario: FR1-005-02 SQLite 已入而 PG 检查点失败
- **WHEN** SQLite 已有投递且 PG 接受检查点失败或其回执丢失
- **THEN** 维护只按原证据补账并唤醒同一条投递，没有第二次正文提交

### Requirement: FR1-006 独立物理准入
writer MUST 在实际连接写锁内重新核稳定身份、凭据、owner、域和操作，开关关闭不跳过守卫。

#### Scenario: FR1-006-01 判据
- **WHEN** 撤权先于准入或旧代恢复
- **THEN** 零新物理投递；已准入至多一在途诚实结算

### Requirement: FR1-007 M0 与优先级
Hub MUST 保持选择符优先；回复命中不刷新粘滞；缺映射只提示并列本人候选，正文不投。

#### Scenario: FR1-007-01 判据
- **WHEN** 可信个人消息回复缺映射
- **THEN** 有提示无 session delivery，普通无 parent 仍走旧路径

### Requirement: FR1-008 清理与降级
Hub MUST 独立有界清理诊断明细，保留 fence 和 guard latch；拒绝过期入站重放；不得依赖粘滞开关。

#### Scenario: FR1-008-01 判据
- **WHEN** 关闭开关或清理后重放 source ID
- **THEN** 不重发且不能以丢失明细解除守卫

### Requirement: FR1-009 B 采集排除
Phase 1 A MUST 不新增飞书账号观察、union_id 采集或认证许可复用。

#### Scenario: FR1-009-01 判据
- **WHEN** 仅启用 A
- **THEN** 无账号观察写入或提醒许可改变

### Requirement: FR1-010 B 界面排除
Phase 1 A MUST 不新增本人账号查看、解绑、提醒发送和退订入口。

#### Scenario: FR1-010-01 判据
- **WHEN** 检查路由与 schema 增量
- **THEN** 仅含 A 的路由账本及守卫，无 B API

