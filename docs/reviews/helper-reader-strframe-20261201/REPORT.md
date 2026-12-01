# S-HELPER-READER-STRFRAME 候选准备

基 r69 03884457bd78c862f9bb0d32c87cee37f43338bf，独立分支，不叠 CTRL-CMDS 70b31b77；不改 Hub、协议、VERSION，不部署。

## 实测先报
实际本机 Claude CLI 2.1.215，临时 HOME/cwd/IPC/DB，与在线 socket inode/mtime 前后对照不变。使用普通文本，无 /compact；loopback 合成 provider 与合成 token 用量，阈值 CLAUDE_AUTOCOMPACT_PCT_OVERRIDE=1。
fixture-model 先后以 6000、195000 input_tokens 运行 8、6 轮都未触发（rc2，保留）。换用 CLI 识别的 claude-sonnet-4-6 后，8 轮内出现 6 次原生 compact_boundary trigger=auto；未观察 user/assistant 字符串 content。该轮 native_probe rc0。不是现网 2.1.285 的阴性证明，也不是实际模型效果、实际账单的证明。组长已收到独立结论请求 coder56-reader-auto-empirical-20261201，等待送达状态核实。未触发约定 P0 升级条件。

## 实现
逐帧 JSON 解析和 handler 一并隔离异常；进程内累计 _frame_errors，首条及每 100 条记录计数、异常类名，不记录帧、异常文本。user/assistant 内容按字符串、单字典、混合列表归一化；未知成员跳过，text 需为字符串，工具 ID 需为非空字符串。user 摘要不制造 ACK 或终态，原 replay ACK 与真实 result 路径保留。

## 验证进度
定向 6 例通过；真实子进程管道加精确释放栅栏，保证 ACK 返回后才发送后续帧。初版夹具 ACK/result 竞态与 logger 名称错误的失败完整保留，不算产品失败或有效撤修。三把撤修与干净 SOURCE 整门结果后续追加。

## 风险与限制
每帧隔离保护 reader 存活，不修复模型、传输 EOF 或进程崩溃；被拒坏帧的内容不回放、不补造处理结果。对于损坏 result 本身不能保证成功，只保证后续真实合法 result 仍有读取机会。无迁移、无授权变化。
