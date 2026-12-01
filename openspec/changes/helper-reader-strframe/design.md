# Claude reader 帧容错

## 边界与决策
基 r69 03884457 独立修复，不叠 70b31b77。先读 helper-delivery-evidence 与 helper-presubmit-wait 的 context/spec，再按需求新增最小帧能力。

HRF-001：把 json.loads 与 _handle_frame 放在同一逐帧异常边界内。异常只递增进程内 _frame_errors，首条及每 100 条记录计数和异常类名；不记 exception 文本或原帧，防止正文／凭据进入日志。stdout 真正 EOF 仍沿原路径唤醒消费者；不吞进程退出或自动重投。

HRF-002：_content_blocks 只接受 message 字典。content 字符串转换成单 text 块，字典转换成单块，列表逐个保留字典及字符串，跳过 None、数值、嵌套列表等未知成员。text 必须是字符串才显示；工具 ID 必须为非空字符串才用于 pending 集合。user 文本不产生输出、admission 或 terminal；原 replay ACK 路径和真实 result 处理不变。

HRF-003：使用实际 Claude CLI 与本地合成 provider，普通文本触发自动压缩，记录原始 stdin/stdout 和模型用量口径。不得以 /compact 或合成 compact_boundary 代替自动实测。初始未知 fixture-model 两轮未触发；改成 CLI 识别的 claude-sonnet-4-6 后实测 6 个 auto 边界，未见字符串 content。模型响应与 token 用量是本地夹具，不是实际模型推理或生产版本证明。

## 回退
独立代码提交可整体撤回；无迁移、无状态格式变化。撤回会恢复已知 reader 崩溃风险，由发布方决定，当前不操作现网。
