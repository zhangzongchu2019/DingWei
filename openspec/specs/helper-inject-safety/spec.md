# helper-inject-safety Specification

## Purpose
本变更把草稿和投递可能交错及模态窗口误判从原有处理改为View 草稿事务、活动代际屏障和有界终端守卫，目的是在不丢草稿的前提下避免插话并保持空闲投递快路径。涉及helper、Hub 和 renderer 的注入协调模块，不影响原写权、只读授权与不确定 I/O 的处理。

## Requirements

### Requirement: IS-001 View草稿保真事务
存在未提交View草稿时，View与helper MUST 在投递前协调准备，精确保留未提交字符串、选择范围/光标及方向；清空显示后才允许注入。注入成功 SHALL 显示1秒「已插入来自 X 的消息」后恢复；失败/断线 SHALL 恢复而不谎报成功。草稿正文不得写日志或经Hub持久化。

#### Scenario: IS-S001 Unicode多行与光标
- **WHEN** 含Unicode/换行/空格的草稿在中间光标时收到投递
- **THEN** 草稿与选择区无损恢复，CLI只收到独立投递，提示一秒后消失

### Requirement: IS-002 双模式模态优先
helper MUST 根据当前可见屏幕在tmux及PTY模式检查Claude/Codex权限、信任、登录、更新/引导模态，模态优先于提示符；MUST NOT 输入文本或Enter，不将历史回答中的普通引用误判为可确认菜单。

#### Scenario: IS-S002 带提示符的确认框
- **WHEN** 模态同时包含提示符且输出已静止
- **THEN** 仍判忙，注入字节数及菜单确认次数为0

### Requirement: IS-003 直接终端草稿延期
tmux屏幕与光标读取 MUST 共用180毫秒单调预算，超时按未知画面延期；tmux输入非空或不可判定 MUST 延后，原投递保留FIFO。SHALL 状态栏显示待投递数量，主动等待最长60秒后提醒且不强制、不丢弃；可确认清空或提交后方能继续。

#### Scenario: IS-S003 人工草稿长期停顿
- **WHEN** 人停顿超过0.8秒乃至60秒仍未提交
- **THEN** 不拼接投递，超时提醒可见，清空后投递保持原ID及顺序

### Requirement: IS-004 冻结期间键入串行
View MUST 隔离恢复期新键入/编辑，先恢复旧草稿再应用排队编辑，不与投递正文交错；没有用户提交动作不得自动发业务POST。发送未知不得因恢复事务重注投递。

#### Scenario: IS-S004 冻结中输入与光标编辑
- **WHEN** 注入准备后人键入、删除、移动光标或粘贴
- **THEN** 原生编辑语义作用在恢复草稿上，投递正文未混入，未提交内容不丢

### Requirement: IS-005 控制授权与代际
准备/确认/结束 SHALL 绑定认证连接、随机事务及当前有效View写页，拒绝越席/只读/旧事务；控制不进入业务队列/模型/历史。View注册失败或事务不明 MUST 不宣称写就绪，不影响旧owner授权边界。

#### Scenario: IS-S005 断线重连与伪造确认
- **WHEN** 外席/旧连接或未解锁页提交确认，或准备中发生断线
- **THEN** 无注入授权，草稿可恢复，旧确认不能放行新连接

#### Scenario: IS-S006 首屏与租约恢复
- **WHEN** 页面声明支持输入保护但尚未取得写页租约、租约失效或从bfcache恢复
- **THEN** 显示保护未就绪且不能编辑/提交，保留原草稿；取得注册后才恢复编辑，恢复期间不自动发送业务POST

#### Scenario: IS-S007 注册响应延迟
- **WHEN** 写页注册响应在本地租约预算耗尽后才返回
- **THEN** 扣除以单调时钟测量的请求耗时，拒绝把旧响应视为就绪，原草稿保留且无业务POST

### Requirement: IS-006 无View与空输入快速投递
helper MUST 在无View或无View输入活动时跳过prepare/grant握手；有View但输入为空 SHALL 不等待控制往返。活动提示只含布尔值、连接epoch及递增版本，只有已授权写页可以更新；旧epoch/乱序提示不得覆盖新状态。有草稿仍须准备确认。所有快路径仍 MUST 校验当前连接，保持旧业务写锁与模态守卫。

#### Scenario: IS-S008 三态延迟
- **WHEN** 无View、空View、有草稿三态分别收到投递
- **THEN** 前两态无新增prepare/commit事件、不等grant，第三态必须等prepared；报告基线配对p50/p95，tmux超时不注入

#### Scenario: IS-S013 迟到活动撤销尚未提交的快路径
- **WHEN** helper在空闲提示上建立fast操作，随后收到同连接当前epoch且递增版本的active=true，并尚未claim首字节提交
- **THEN** helper MUST 撤销该操作，后续idle提示或重放grant不得复活，实际CLI写入前claim拒绝且发送零字节，保留原投递供完整准备后重试。

#### Scenario: IS-S014 CLI探针期间活动更新
- **WHEN** CLI探针在初次授权检查后执行，活动更新与首字节claim并发
- **THEN** helper MUST 以同锁建立唯一顺序：活动先到则零字节延期；claim先到则按已开始提交的既有不透明重投规则完成，不重复注入。
