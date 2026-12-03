# 设计

## 定因
config接受SH_MCP_IPC_SOCK及DINGWEI_MCP_IPC_SOCK，原install_upload_command只导出DINGWEI，且依赖socket配置和upload_policy.enabled；原send.py只读SH并缺省/run/sessionhelper/dingwei-mcp.sock。setup.py生成selfhost/profile时主要写DINGWEI。dingwei-file及mcp_shim均只认DINGWEI、缺失时失败，故原导出恰好覆盖它们而漏send。

## SIP-001 环境
install_send_script移到Helper初始cfg之后、创建适配器之前；将cfg实际socket绝对化后同时导出SH和DINGWEI，禁用时清空两者防残留。DINGWEI_MCP_IPC_DISCOVERY只含本机路径，不含key。PTY/native driver沿原继承；tmux已有server不继承新客户端任意env，故new-session命令经env明确带入这4个非凭据设置，不改原业务cwd/CLI参数。

## SIP-002 本席发现
同目录stdlib ipc_discovery.py随send.py安装，不依赖PYTHONPATH另一个席位的模块。helper以原子0600记录写HOME/.dingwei/ipc-endpoints，文件名为席位名与实际socket地址哈希、内容仅version/seat/helper_pid/helper_start/socket；目录必须当前UID所有且不可被组/其他用户写。进程起始标识用Linux/proc，其他POSIX用/bin/ps的ppid和lstart，不读命令或env。最多64条/64级祖先，文件8KB，拒symlink/非私有/非socket/其他UID/陈旧PID起始/非祖先记录。唯一匹配才选；多条即拒不猜。

显式SH优先于DINGWEI；显式变量存在时不跨到其他记录。socket变量缺失，可按导出的精确发现路径或HOME下记录找，但均须祖先绑定；普通无绑定外部shell不能借当前HOME任一活socket。旧CLI不在当前helper祖先链或tmuxserver隔离时显式env/重启，而非猜测。记录不是认证凭据、不是加密证明，不替代现有IPC权限或Hub授权。

## SIP-003 失败语义
不再无条件尝试/run。无法确定时stderr明确提示两个socket变量名，stdout继续原unknown/ipc_confirmation_unavailable、同request_id/status_ref/retryable=false，不变造accepted/rejected，不自动换ID重发。dingwei-file与shim读取逻辑不改，只因统一导出获得正确DINGWEI值。

## 验证
真实helper独立进程+真实CLIAdapter+真实安装send.py+Unix IPC/SQLite/WS；CLI模型脚本和Hub远端契约是本地合成。两布局每个3种环境模式，检查变量一致、3个唯一意图/帧。client进程有明确Unix连接白名单测试屏障，仅允许夹具socket，尤其基线旧/run默认会被系统调用前阻止，不能接触在线helper。此屏障不伪造合法IPC结果。

## 2026-12-01 复核阻断返工（SIP-002）
旧候选只核祖先与UID，没有独立席位校验，记录可被改为同UID另一席路径。修复在适配器创建前由cfg生成DINGWEI_MCP_IPC_IDENTITY（seat、key_id标识、绝对socket路径；无secret），PTY/native继承，tmux明确传入；不从发现记录反推本席。两个socket变量缺失时必须有此身份，并逐项比对记录。身份本身被调用者删改不作可信恢复，缺失直接拒绝并提示变量。

记录升为version2，新增key_id、socket_dev/socket_ino；不接受旧v1。初始化只确定记录路径并导出身份，实际发布移到ipc_listener.listen后、bound.set前的同步on_bound回调，消除尚未绑定/旧inode记录；重绑会重写，发布失败保留显式配置路径但缺变量发现失败。路径也要与独立继承值一致，因此攻击者即使把seat/key/PID及记录inode一起改成外席值，也不能改变调用者的预期路径。当前socket设备号/inode必须与记录相同，同路径替换拒绝。

此机制防止发现文件误导及错席，不宣称能隔离已控制同UID进程/其继承env的恶意主体；同UID不是认证安全边界，既有显式路径与IPC/Hub授权语义不变。新测试在同UID、同HOME下真起两helper，并直接执行安装send.py，不用旧白名单连接屏障掩盖外席误投；外席队列必须0。hint及无hint扫描各测六种篡改/缺身份。另钉住同路径inode替换。旧祖先/权限/symlink/唯一性保护保留。
