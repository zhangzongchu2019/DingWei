# 设计

## 定因
config接受SH_MCP_IPC_SOCK及DINGWEI_MCP_IPC_SOCK，原install_upload_command只导出DINGWEI，且依赖socket配置和upload_policy.enabled；原send.py只读SH并缺省/run/sessionhelper/dingwei-mcp.sock。setup.py生成selfhost/profile时主要写DINGWEI。dingwei-file及mcp_shim均只认DINGWEI、缺失时失败，故原导出恰好覆盖它们而漏send。

## SIP-001 环境
install_send_script移到Helper初始cfg之后、创建适配器之前；将cfg实际socket绝对化后同时导出SH和DINGWEI，禁用时清空两者防残留。DINGWEI_MCP_IPC_DISCOVERY只含本机路径，不含key。PTY/native driver沿原继承；tmux已有server不继承新客户端任意env，故new-session命令经env明确带入这3个非凭据设置，不改原业务cwd/CLI参数。

## SIP-002 本席发现
同目录stdlib ipc_discovery.py随send.py安装，不依赖PYTHONPATH另一个席位的模块。helper以原子0600记录写HOME/.dingwei/ipc-endpoints，文件名为席位名与实际socket地址哈希、内容仅version/seat/helper_pid/helper_start/socket；目录必须当前UID所有且不可被组/其他用户写。进程起始标识用Linux/proc，其他POSIX用/bin/ps的ppid和lstart，不读命令或env。最多64条/64级祖先，文件8KB，拒symlink/非私有/非socket/其他UID/陈旧PID起始/非祖先记录。唯一匹配才选；多条即拒不猜。

显式SH优先于DINGWEI；显式变量存在时不跨到其他记录。socket变量缺失，可按导出的精确发现路径或HOME下记录找，但均须祖先绑定；普通无绑定外部shell不能借当前HOME任一活socket。旧CLI不在当前helper祖先链或tmuxserver隔离时显式env/重启，而非猜测。记录不是认证凭据、不是加密证明，不替代现有IPC权限或Hub授权。

## SIP-003 失败语义
不再无条件尝试/run。无法确定时stderr明确提示两个socket变量名，stdout继续原unknown/ipc_confirmation_unavailable、同request_id/status_ref/retryable=false，不变造accepted/rejected，不自动换ID重发。dingwei-file与shim读取逻辑不改，只因统一导出获得正确DINGWEI值。

## 验证
真实helper独立进程+真实CLIAdapter+真实安装send.py+Unix IPC/SQLite/WS；CLI模型脚本和Hub远端契约是本地合成。两布局每个3种环境模式，检查变量一致、3个唯一意图/帧。client进程有明确Unix连接白名单测试屏障，仅允许夹具socket，尤其基线旧/run默认会被系统调用前阻止，不能接触在线helper。此屏障不伪造合法IPC结果。
