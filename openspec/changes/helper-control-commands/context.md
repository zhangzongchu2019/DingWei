# 上下文
基 main edb83a8345e4599caf938b65c36b38e453fdd9fd。现有 claudeDriver.deliver 等待 isReplay，UnifiedCommandQueue 负责 FIFO，app.process_inbound_message 会附指南；terminal.go 保留 Hub 入站证明但在线信封会移除此内部标记。新控制不能依赖该被移除字段或调用者自报 source_kind。
工具：Claude 2.1.215，loopback 合成 provider，显式临时 HOME/IPC/数据库；原始帧位于交件 evidence/native 与 evidence/helper-path。现网失败需组长协调 prodops 只读取证。
