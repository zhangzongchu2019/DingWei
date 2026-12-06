# lite-external-console Specification

## Purpose
本能力约束外部 Console 会话与授权：独立 PG 会话表 np_extconsole_session（迁移 0126）、绝对 TTL 不超过 12 小时且不续期、revoked 即拒、token／seat／AG／属主／双世代每请求复核、独立 cookie 与内部路由双向隔离、不自动建 np_user／np_agent、授权前不触业务内容。由 ext-helper-lite-l03 变更归档形成；旧 Hub 与旧组件 bootstrap-admin 兼容保留。

## Requirements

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
