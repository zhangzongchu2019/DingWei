# unconfirmed-delivery-operations Specification

## Purpose
本变更把未确认投递的展示与处置从页面本地事件计数改为按稳定 Agent 身份授权的持久全量读取、归档和幂等重投，目的是避免积压不可见和重复执行。涉及 Console、应用 SQLite、renderer 与运维 CLI，不影响 helper 投递协议，也不冒充模型终态或改变生产存量。

## Requirements

### Requirement: UI-001 未确认条目全量口径与一致读取

服务 MUST 以认证主体拥有的 Agent 身份从应用库读取未归档三态全量；计数不得受页面事件、年龄、本地收起或在线状态影响。响应 MUST 不含 envelope 正文。

#### Scenario: 页面明细仅为全量的一部分
- **WHEN** 指定 Agent 有 23 条符合条件的记录而浏览器只载入 3 个事件
- **THEN** 摘要显示数据库总数 23，分页去重遍历得到 23 条，且不显示 helper 聚合数代替总量

### Requirement: INB-001 入站未知状态按证据分类

Console/View MUST 将“排队等待目标空闲”“可能已送达但尚未确认目标接收”“已进入会话但尚缺回合结束记录”分别绑定到对应的生命周期证据。通用 unknown MUST NOT 被称作“Agent 忙”，也不得由文案改变重投资格。

#### Scenario: 三类证据使用各自措辞
- **WHEN** 回归分别提供 `delivery_waiting_agent_idle`、`model_admission_unknown`、`turn_terminal_unknown`
- **THEN** 显示三类对应文案；generic unknown 不出现“Agent 忙”，所有动作资格保持原值

#### Scenario: 通用 unknown 没有忙碌证据
- **WHEN** 事件只有未知阶段或未识别 reason
- **THEN** 显示通用核对提示，不归类为 Agent 忙、不推断已送达或可重投

### Requirement: UI-002 分页读取不漏项

分页 MUST 基于同一只读快照，稳定排序并绑定主体与 Agent 的短期 cursor；快照预算、TTL、过期、跨用户和刷新语义遵守冻结设计。任何过量 MUST 明确拒绝，不得静默截断。

#### Scenario: 翻页期间记录变化
- **WHEN** 首次读取后并发新增、确认或归档记录
- **THEN** 当前快照无重复无漏项，刷新获取新快照，写操作重新检查现态

### Requirement: UI-003 逐席授权

服务 MUST 由认证主体解析 Agent owner 和稳定 Agent ID；不得信任请求 owner、key_id 或 session_name。读取、预演、提交和结果查询逐席鉴权，跨 owner 不泄露计数或内容。

#### Scenario: 跨 owner 查询
- **WHEN** 主体 B 用主体 A 的 Agent 标识或 cursor 请求
- **THEN** 返回统一拒绝且不泄露记录存在性或条数

### Requirement: UI-004 确认收起为持久归档

归档 MUST 保留原行及审计，按固定清单、版本和现态条件事务提交；不得暗示模型执行成功、删除、自动扩展至新件或改写既有处理事实。

#### Scenario: 归档刷新与计数
- **WHEN** owner 确认归档有效条目
- **THEN** 原行保留并标记归档，其他视图全量计数一致减少，旧事件不能恢复其未知态

### Requirement: UI-005 重投保留原新关联并幂等

同一原件最多产生一个持久关联的新 delivery；超时重试、并发提交及重复 request MUST 返回同一关联。重投 MUST 二次确认重复执行风险，并保留原件事实，不得承诺业务 exactly-once。已由该功能或既有重投产生的派生件 MUST NOT 再作为重投根，拒绝前不创建新 delivery。

#### Scenario: 并发重投同一原件
- **WHEN** 两个客户端同时确认重投同一 delivery
- **THEN** 只有一个新 ID 被持久创建，原新 ID 双向可查，另一请求读到同一结果

#### Scenario: 派生件不能继续作为重投根
- **WHEN** A 的重投派生件 B 本身进入 admission_unknown，owner 对 B 再确认重投
- **THEN** HTTP 预演与存储事务都拒绝，且不存在 C、B 状态不变、无新增重投关联和审计

### Requirement: UI-006 处置事务并发安全

归档、重投关联、operation result 与审计 MUST 在同一应用库事务内提交；操作按固定清单有界执行，并在提交前重新验证权限、版本、状态、租约与身份代际。

#### Scenario: 批次内一项变更
- **WHEN** 预演后任一所选记录状态或权限改变
- **THEN** 整批拒绝且无部分处置写入

#### Scenario: 两个提交同时竞争同一批
- **WHEN** 两个独立 operation 同时确认归档同一组原件
- **THEN** 仅一个 operation 提交并写一组审计；另一个返回冲突，原件只终态化一次

### Requirement: UI-007 CLI 默认 dry-run 零写入既有门

现有 delivery-archive CLI MUST 保持 `OpenSQLiteZeroWrite` dry-run，不迁移或改写数据库；本变更不得放宽其 .41 资格与 cutoff 校验。

#### Scenario: 复核 dry-run
- **WHEN** 在只读 fixture 执行缺省预览
- **THEN** 文件与数据库内容保持不变，无法安全只读时明确拒绝

### Requirement: UI-008 存量处置不得一键清空

系统 MUST 把存量盘点与处置分开；处置仅针对经 owner 明确批准的固定 ID 清单，默认不重投，不要求总数降为零。

#### Scenario: 盘点之后新增条目
- **WHEN** 批次确认前出现新 delivery 或原件自然完成
- **THEN** 新件不纳入批次，变化项拒绝，期初范围按归档、重投处置、自然完成与仍未处理对账

### Requirement: INB-002 admitted 长尾只读对账

系统 MUST 对 admitted 长尾提供可见告警与只读对账入口，显示原 delivery/turn、入场年龄、最后进展和缺失证据；历史与当前运行 MUST 分栏。该入口 MUST NOT 重发或修改 processed。对账 item MUST 纯加性序列化持久终态证据 turn_outcome、ack_protocol、processing_mode（无 schema／迁移改动），并 MUST 支持可选 ids 查询限定（重复或逗号分隔，去重后上限 200）；带 ids 时只回本席这些 ID 的行，不带 ids 时回全量且行为与旧版一致。授权边界 MUST 保持逐席只读（仍只能取本席），旧客户端 MUST 能忽略新字段正常解码。

#### Scenario: 长尾缺少终态证据
- **WHEN** admitted 记录超过可见告警阈值且无终态证据
- **THEN** owner 可读取诊断信息，入口无重投动作，delivery 状态不变

#### Scenario: 加性终态字段与 ids 限定
- **WHEN** 本席存在已 processed 的 v2/driver 投递，owner 分别以无 ids、ids=本席ID、ids=他席ID 请求对账
- **THEN** 无 ids 回全量且每条 processed 行带 turn_outcome/ack_protocol/processing_mode；ids=本席ID 只回该行；ids=他席ID 回空集，他席行任何情况下不可取；只解旧字段的旧客户端解码不报错且旧字段不变

#### Scenario: 撤掉席别限定
- **WHEN** 从对账存储查询撤掉 session_name 席别限定
- **THEN** 契约测试在「cross-seat ID must not be fetchable」具名断言红；恢复即绿
