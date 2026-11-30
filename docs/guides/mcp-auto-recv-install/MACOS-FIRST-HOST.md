# macOS 首台实测清单

目标：iMac M1、arm64、16GB、macOS Sonoma 14.6.1，Codex桌面版26.1103.60933。由机器本人在业主协调下执行；本轮未远程接入或在该机器安装。每一步记录UTC、版本、命令及PASS/FAIL/SKIP，不记录设备序列号、授权码、令牌或消息正文。未核字段保持“未核实、须实测”。

1. 本人确认测试窗口、受控发件方、可消耗的模型预算。核OS/架构与Python≥3.10；无Python或机器不匹配则停止，不装系统包。
2. 用 `plan --client auto` 只读检测；列出桌面应用与CLI的实际home。确认桌面应用是否读取标准hooks.json，是否需要不同profile；不确定则停止写配置，仅记录unsupported_profile。若需要Codex CLI由本人选择安装，不能假称Desktop等同CLI。
3. 只在明确的测试profile运行install，先保留自定义hook和注释。两次重装后自定义内容保持、每事件只一个owned节点、目录0700文件0600；并发编辑或软链接应拒绝。仅写JSON不算active。
4. 使用已登记的独立公共OAuth客户端授权，macOS Keychain落点。进程argv、hook配置、公开输出均不含令牌；钥匙串取消/锁住应明确pending，不自动落明文文件。核精确Agent/origin/resource；self不支持则本人Console核对后才人工绑定。
5. 在Codex桌面端Review hooks/Settings Hooks由本人信任，触发新回合并观察钩子是否执行、实际文件路径与事件JSON。记录确切版本；无事件则失败，不使用绕过信任选项。按事实记录确认，CLI配置识别不代替Desktop实测。
6. 空收件连续100次，摘要模型启动/请求计数增量必须0；有信时只注条数与固定领取说明。Stop重入不循环阻止退出。此步是交互hook，不是空闲唤醒。
7. 先验证专用摘要程序的真实无工具权限，确认不能shell/发信/改配置，不复用人工session。未验证则unsupported_wake，不开启无人值守。确认是否需独立Codex CLI或其它已核无工具程序；Desktop外部唤起接口未核实，不能声称自动注入当前桌面对话。
8. 本人确认预算/唯一收件主机后生成launchd用户模板并审阅注册。空闲、桌面退出各空跑100次，模型0；受控发1条，有信私有落盘后ACK，再摘要一次，status可读结果。ACK只是接收，不当模型完成。check后被别的消费者领走时模型0。
9. 锁屏、钥匙串锁住、用户登出、睡眠恢复、断网、401、429分别记录。不可用或需登录则pending，不提升服务权限或改组织策略；恢复不密集补跑。记录桌面/CLI是否实际新回合，仅有独立摘要结果不能叫桌面已收到。
10. 模型进程接纳后中断：journal应unknown，下一tick不自动再调模型。满盘/容量失败不ACK，同ID新gen不重复摘要；并发两个tick最多一个模型。只在本人的隔离测试profile做故障注入。
11. 先disable-timer，停并移除本profile的launchd标签，再卸载；用户后改配置保持，未处理/unknown及共享凭据不被删除。退出后无新自动模型请求；服务端授权由本人另行吊销验证。

其它机器/客户端具名SKIP：本轮无Gemini CLI实机、OpenCode V1/V2实机、Windows凭据/调度器；Linux用户scheduler激活与macOS Keychain/锁屏/登出须分别实测。不能用生成的plist或合成JSON证明这些状态通过。
