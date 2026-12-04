## ADDED Requirements

### Requirement: LITE-001 复用与唯一持令牌

lite SHALL 复用既有helper的FIFO、出站账本、CLI与注入协调器，以external profile接入；lite进程为席位bearer唯一程序持有者，CLI与浏览器不接收该bearer，Hub单令牌模型及四通讯scope保持。

#### Scenario: CLI经本地shim调用

- **WHEN** CLI调用本地stdio shim
- **THEN** 仅允许外部四通讯能力及安全本地状态；内部工具被拒且子进程与配置无bearer

### Requirement: LITE-002 首次安装信任

安装入口与发布页 SHALL 默认TOFU A并明示首次信任下载源的边界，提供独立公告摘要加固入口；安装后根固定，签名/包摘要不通过不得执行或激活，不静默下载根替换。

#### Scenario: 包摘要不符

- **WHEN** 包内容与签名catalog摘要不符
- **THEN** 执行及激活次数为0，当前版本保持

### Requirement: LITE-003 独立外部Console

外部Console SHALL 使用独立会话表/cookie/守卫，限定本人seat并现核租户、撤销、到期与双世代；不创建或投影内部用户，不接受席位bearer代替cookie。

#### Scenario: 跨席请求

- **WHEN** 有效外部会话请求另一seat
- **THEN** 内容与写副作用均为0；内部/外部cookie互不推导权限

### Requirement: LITE-004 持久收件与原授权

lite SHALL 在持久入库后仅ACK received，按稳定D去重，磁盘失败不ACK且不丢旧消息；同D/g自然重领、人工g+1防御格分开验证，received不回退；旧pending首次注入仍须原route/AG授权，不借新AG。

#### Scenario: 原scope失效

- **WHEN** 旧消息已在本地pending而原scope失效
- **THEN** 不得借当前新AG首次注入；缺现核接口保持不注入并停报

### Requirement: LITE-005 规则启动屏障

lite MUST 复用既有规则验证、缓存与pin语义，以已认证seat.agent_id为访问主体；冷启动仅unavailable且24h内有效缓存可降级，其它失败阻止CLI启动，运行中失败不热换pin或杀CLI。

#### Scenario: 鉴权失败

- **WHEN** 规则获取返回401/403且有旧缓存
- **THEN** 冷启动仍被阻止，不能伪装unavailable使用缓存

### Requirement: LITE-006 C1和输入安全

终端 SHALL 走冻结C1及独立本人授权，默认DOM composer；输入按epoch/seq幂等，raw-key显式模式与注入共享写锁/claim且有界持有，超限明确拒新键，未知物理写不得透明重放Enter。

#### Scenario: 旧epoch重试

- **WHEN** 断线或CLI重启后到达旧epoch输入
- **THEN** 输入不应用到新实例，已有草稿和确认状态不被伪造成功覆盖

### Requirement: LITE-007 两路提及

lite SHALL 同时提供Claude MCP resources和外部View选择器的目标授权接线；读取与发送现核当前作用域，不暴露bearer，不把Codex当作具有Claude资源补全。

#### Scenario: 目标撤销

- **WHEN** 已显示目标随后被撤销
- **THEN** 两路均不再提供或发送到该目标，服务端拒绝旧选择

### Requirement: LITE-008 签名升级与回退

升级器 SHALL 使用固定根验证canonical签名catalog及包SHA，以最高已接纳sequence与期限防重放；自动不降版本，health失败只回本地previous且最高序列不回退，显式降级按签名rollback流程。

#### Scenario: 旧catalog重放

- **WHEN** 健康回退后收到旧已签catalog
- **THEN** 拒绝其激活；本地previous与最高已接纳序列保持

### Requirement: LITE-009 实施门和范围

各切片 MUST 交精确SOURCE/tree、文件范围、正常/具名业务撤修/恢复及实际门原文；实现门覆盖双profile与受影响双引擎，缺资源保持NOT_RUN；迁移写前报号、main只追加merge，新凭据/服务/系统包先停报。

#### Scenario: 缺原生平台资源

- **WHEN** Mac原生安装门没有批准测试机
- **THEN** 保持NOT_RUN并阻止宣称v1全验收，不以Linux mock填PASS

