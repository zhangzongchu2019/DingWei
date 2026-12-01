## ADDED Requirements

### Requirement: SIP-001 CLI获得实际IPC环境
helper SHALL 在任何CLI适配器创建前把实际绝对socket同时导出为SH_MCP_IPC_SOCK和DINGWEI_MCP_IPC_SOCK，独立于上传功能；tmux MUST 显式传入，不能依赖既有server环境。禁用时不得遗留其他席位配置。

#### Scenario: SIP-001-S01 两布局继承
- **WHEN** selfhost或容器布局只配置DINGWEI路径并由helper启动CLI
- **THEN** CLI中两个变量均为真实绑定路径，send.py可通过本席IPC入队

### Requirement: SIP-002 缺变量只发现本席
send.py SHALL 在两个变量均缺失时只接受当前UID私有原子记录，并核活祖先进程PID及起始标识、实际Unix socket与唯一性。显式SH优先DINGWEI，任何情况下 MUST NOT 猜其他席位、遍历任意socket或默认尝试/run。

#### Scenario: SIP-002-S01 缺变量与拒绝外席
- **WHEN** CLI删去socket变量或全部IPC提示，或发现陈旧/非祖先/宽权限/symlink/多条匹配
- **THEN** 唯一本席祖先记录可用，其余情况明确失败且不连接其他席位

### Requirement: SIP-003 失败回执不漂移
找不到本席IPC时send.py SHALL 明确提示SH_MCP_IPC_SOCK及DINGWEI_MCP_IPC_SOCK，MUST 保留原unknown、request_id/status_ref、retryable=false，不宣称拒绝或已送达、不自动重发。

#### Scenario: SIP-003-S01 找不到路径
- **WHEN** 无显式路径也无可确认本席发现记录
- **THEN** stderr有配置提示，stdout为原ipc_confirmation_unavailable且同ID可查询，不触碰其他socket
