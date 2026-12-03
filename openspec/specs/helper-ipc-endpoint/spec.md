# helper-ipc-endpoint Specification

## Purpose
本变更把自部署 CLI 缺省猜测 IPC 地址改为继承 helper 的实际地址并校验本席身份、祖先进程和当前 socket 绑定，目的是避免找不到本席或误连其他席位。涉及 helper、CLI 与发送入口，不影响 Hub 授权和原回执语义。

## Requirements

### Requirement: SIP-001 CLI获得实际IPC环境
helper SHALL 在任何CLI适配器创建前把实际绝对socket同时导出为SH_MCP_IPC_SOCK和DINGWEI_MCP_IPC_SOCK，独立于上传功能；tmux MUST 显式传入，不能依赖既有server环境。禁用时不得遗留其他席位配置。

#### Scenario: SIP-001-S01 两布局继承
- **WHEN** selfhost或容器布局只配置DINGWEI路径并由helper启动CLI
- **THEN** CLI中两个变量均为真实绑定路径，send.py可通过本席IPC入队

### Requirement: SIP-002 缺变量只发现本席
send.py SHALL 在两个变量均缺失时只接受当前UID私有原子记录，并核活祖先进程PID及起始标识、继承的本席seat/key标识/精确socket地址、当前socket设备号与inode及唯一性。身份缺失或不一致 MUST 拒绝，不允许从发现文件自证席位。显式SH优先DINGWEI，任何情况下 MUST NOT 猜其他席位、遍历任意socket或默认尝试/run。

#### Scenario: SIP-002-S01 缺变量与拒绝外席
- **WHEN** CLI删去socket变量或全部IPC提示，或发现陈旧/非祖先/宽权限/symlink/多条匹配
- **THEN** 唯一本席祖先记录可用，其余情况明确失败且不连接其他席位

### Requirement: SIP-003 失败回执不漂移
找不到本席IPC时send.py SHALL 明确提示SH_MCP_IPC_SOCK及DINGWEI_MCP_IPC_SOCK，MUST 保留原unknown、request_id/status_ref、retryable=false，不宣称拒绝或已送达、不自动重发。

#### Scenario: SIP-003-S01 找不到路径
- **WHEN** 无显式路径也无可确认本席发现记录
- **THEN** stderr有配置提示，stdout为原ipc_confirmation_unavailable且同ID可查询，不触碰其他socket

#### Scenario: SIP-002-S02 同UID双席伪造记录
- **WHEN** 同一OS用户运行两席helper，发现记录的seat、key标识或socket路径被改写，或伪造记录沿用真实祖先身份指向另一席，或调用进程缺失独立身份
- **THEN** 精确提示路径及HOME扫描两条路径均拒绝，不向任一席位提交该业务，提示两个socket变量名

#### Scenario: SIP-002-S03 同路径socket被替换
- **WHEN** 记录发布后的socket被同UID新socket替换，设备号或inode与记录不符
- **THEN** 发现失败且不连接替换的socket；listener重绑后重新发布当前记录才可再发现
