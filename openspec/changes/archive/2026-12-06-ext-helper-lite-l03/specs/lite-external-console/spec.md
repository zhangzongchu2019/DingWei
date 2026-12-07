## ADDED Requirements

### Requirement: L03-001 独立身份与会话

外部Console MUST 仅从服务端同租户飞书证明查已存principal与席位，不自动创建或投影np_user/np_agent；使用独立np_extconsole_session与dw_extconsole，cookie为Secure/HttpOnly/SameSite=Lax，TTL不超过12小时，只存会话hash，不接受席位bearer。

#### Scenario: L03-001-S01 未绑定主体
- **WHEN** 飞书证明有效但无外部principal/席位映射
- **THEN** 拒绝，无新内部/外部身份或会话写入

### Requirement: L03-002 一次性浏览器绑定

OAuth登录 MUST 使用既有服务端协议、独立一次性短TTL状态与同浏览器绑定，不接受客户端自称主体或任意redirect；多席选择只取当前已验证主体的有效闭集；原生form外部导航仅允许服务端配置的授权origin，默认加载仍禁用。

#### Scenario: L03-002-S01 回调重放
- **WHEN** 同一授权state已消费，或另一浏览器提交合法code
- **THEN** 不交换或重发会话，旧状态不能恢复

### Requirement: L03-003 本人守卫

外部路由 SHALL 在读取/写入业务内容前核本人seat；内部cookie不能访问外部路由，外部cookie不能得到内部用户/Agent/编组/规格/升级目录权限；服务未装配时拒绝。

#### Scenario: L03-003-S01 跨席
- **WHEN** 有效外部cookie请求另一席位
- **THEN** 响应无内容且业务读写次数0

### Requirement: L03-004 权威复核

每请求 MUST 现核租户、主体/席位/Agent/属主、有效席位token、撤销、期限、auth_generation及可选AG当前代次；锁等待后重采样时钟，不续已过期对象。无AG的路由身份保持0代次显式快照。

#### Scenario: L03-004-S01 世代变化
- **WHEN** 签发后auth_generation或已有AG代次变化，或组/席位/令牌过期吊销
- **THEN** 旧会话即时拒绝，不读取本人业务内容，不写续期或复活

### Requirement: L03-005 迁移与双部署

实施 SHALL 先报迁移号获准才写加性SQL，旧迁移digest不改；旧/N3登录均提供独立外部入口，内部成功路径保持，外部不走N3投影。

#### Scenario: L03-005-S01 旧二进制兼容
- **WHEN** 应用新表后用旧迁移集合复核原表/账本
- **THEN** 原迁移digest与原有读取可用，新会话表不授予旧内部访问

### Requirement: L03-006 R53辅助边界

合同 SHALL 保持四通讯scope原文；terminal_view独立且限本人，rules仅只读辅助资源；内部升级面继续拒外部，匿名签名公共目录不作为内部授权例外。

#### Scenario: L03-006-S01 辅助能力不扩scope
- **WHEN** 外部登录后访问本人状态或后续规则/画面接口
- **THEN** 席位token四scope不变，不新增内部工具或升级目录权限

### Requirement: L03-007 开启且装配成功才注册

外部Console MUST 仅在外部席位开关开启且服务/登录装配成功后注册本人页面、会话与退出三条路由。默认关闭时旧/N3整张路由表与冻结main逐项相同；开启但装配失败或任一组件缺失时零外部Console路由。开启成功仍执行本人cookie、跨席、Origin、撤销与世代现核，不以handler返回404替代零注册。

#### Scenario: L03-007-S01 默认关闭
- **WHEN** 外部席位开关默认关闭或非开启值
- **THEN** 真实注册表与main逐项相同，三条路由不存在

#### Scenario: L03-007-S02 开启成功
- **WHEN** 开关开启且装配成功
- **THEN** 三条路由全部存在，本人可用且匿名/内部cookie/跨席无业务读取或写入

#### Scenario: L03-007-S03 开启失败
- **WHEN** 开关开启但装配早期或后期失败，或服务/登录组件任一缺失
- **THEN** 三条路由均不存在，不留下半装配的外部Console入口
