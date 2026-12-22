# Why

业主要求将 timer 席位迁至新主机，使用 DeepSeek Harness 并保持 sessionHelper 0.3.0.1 基线。原 PTY 原型缺少原生回合证据、工具事件与失败续接，可能把未知结果当作完成，故新增专用协议驱动和独立配置覆盖层。

需求来源：本次业主会话中的 timer 迁移与 DeepSeek Harness 适配指令。

# What Changes

- 接入 headless JSON 与最小原生事件旁路，持久保存会话和投递绑定。
- 新增进程回收、工具事件、幂等及未知状态保护。
- 生成独立模型与 DingWei MCP 覆盖层，保留用户 profile。

# Impact

只在 SH_DRIVER=deepseek-harness 时启用；沿用 0.3.0.1 的 Hub 协议与队列。

## 待确认假设

无新增业务假设。模型别名由服务商映射版本，记录实际配置与调用结果。

## 待 PM 决策

无。本次为业主授权的单席迁移试用，不宣称为公共正式发行版本。
