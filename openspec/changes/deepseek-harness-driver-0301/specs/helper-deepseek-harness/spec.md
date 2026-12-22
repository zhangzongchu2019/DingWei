## ADDED Requirements

### Requirement: DH-001 原生投递关联
Helper MUST 将每次投递绑定持久 delivery/session/turn；写入 stdin 不等于入场，首个原生 turn/start 才能确认入场。
#### Scenario: DH-S001 两轮续接
- **WHEN** 同一席位连续收到两条消息
- **THEN** 第二轮恢复原 session，回执各自关联原投递。

### Requirement: DH-002 终态必须有证据
Helper MUST 同时核对原生结束时间、原因、final 与退出码；缺少证据保留 unknown，不自动重放。
#### Scenario: DH-S002 进程无 final 退出
- **WHEN** 子进程已接收任务但未提供完整结束事件
- **THEN** 不报告成功，重复 delivery 不再次运行。

### Requirement: DH-003 持久会话独占
Helper MUST 即时保存 session 并限制同一会话目录只有一个 owner。
#### Scenario: DH-S003 首轮失败
- **WHEN** 首轮创建会话后发生明确原生失败
- **THEN** 保留会话绑定，后续消息继续该会话。

### Requirement: DH-004 工具事件完整投影
Helper MUST 保留工具参数、结果与截断标记，按页回放且排空事件后才能报告 done。
#### Scenario: DH-S004 大量工具事件
- **WHEN** 待消费事件超过内存缓存容量
- **THEN** 全部事件按游标交付，不静默截去前部。

### Requirement: DH-005 独立配置与 MCP
Helper MUST 通过独立覆盖层注册 DingWei MCP 与明确模型，不写入模型凭据值。
#### Scenario: DH-S005 新席位配置
- **WHEN** 创建 DeepSeek 驱动
- **THEN** 生成私有覆盖层并沿用本席 IPC 身份，用户 profile 保持原内容。

### Requirement: DH-006 进程树停止
Helper MUST 在停止执行后确认子进程回收，未知原生结局不伪造终态。
#### Scenario: DH-S006 工具忽略 TERM
- **WHEN** 父进程退出而工具子进程忽略 TERM
- **THEN** 回收剩余进程组后才释放 owner。
