# lite-identity-profile Specification

## Purpose
本能力约束 lite 的身份与 profile 隔离：OAuth 公共客户端 DCR＋code＋PKCE、state／code／回调一次性绑定、唯一持令牌（bearer 只在 lite 进程与 0600 身份文件）、profile 隔离、shim／IPC 双层工具白名单、子进程无 bearer。由 ext-helper-lite-l02 变更归档形成；真实飞书 OAuth 验收与后续切片另单。

## Requirements

### Requirement: L02-001 OAuth现有合同

客户端 SHALL 固定issuer/resource与四scope，使用public DCR/code+PKCE S256，不信任异源metadata或重定向，不创建真实新身份接口。

#### Scenario: L02-001-S01 异源token端点
- **WHEN** metadata将token_endpoint指向另一origin
- **THEN** 拒绝且不发送code/verifier/bearer

### Requirement: L02-002 回调一次性与绑定

回调 MUST 限numeric loopback随机端口和精确host/path，state/iss/code唯一且匹配；verifier不落盘，过期/取消/重复不得换令牌。

#### Scenario: L02-002-S01 错state
- **WHEN** 合法授权code回调携错state
- **THEN** 无token交换或身份文件

### Requirement: L02-003 唯一owner与凭据文件

lite MUST 在登录或读取令牌前取得单实例锁，仅owner读0600身份文件；不在响应、日志或repr暴露bearer，不以旧expiry快照断言滑动有效期。

#### Scenario: L02-003-S01 第二owner
- **WHEN** 首owner持锁时另一个lite尝试登录
- **THEN** 在DCR/身份读取前拒绝，首owner保持

### Requirement: L02-004 profile隔离

external SHALL 在内部凭据必填及enrollment前分流，除无环境读取的公共--version信息入口外，未知profile正常操作拒绝；默认internal行为保持。

#### Scenario: L02-004-S01 无内部凭据
- **WHEN** external执行状态或MCP初始化而无SH_SECRET
- **THEN** 不进入内部配对流程

### Requirement: L02-005 双层工具白名单

external shim与IPC服务 MUST 只接四通讯工具和安全lite_status，内部工具/任意协议拒绝。未装配L04时返回not_ready，不直接消费Hub收件。

#### Scenario: L02-005-S01 直连内部操作
- **WHEN** 客户端越过shim给IPC发spec或host操作
- **THEN** 副作用与外发次数均0

### Requirement: L02-006 子进程无bearer

CLI环境、argv、MCP配置和输出 SHALL 不含席位bearer；shim不得读取身份文件或直接认证Hub。

#### Scenario: L02-006-S01 恶意反射
- **WHEN** 下游响应或候选子环境含当前bearer
- **THEN** 拒绝/清除且不进入子进程或输出
