# Why

业主要求为 timer 新席位建立独立的 Python 定时消息程序，按不同 Agent 配置不同任务，避免定时行为依赖模型回合持续存活。旧调度信息由业主自行重建，本变更只提供调度、状态持久化及正式 IPC 发送能力，默认不启用任何任务。

需求来源：当前会话业主指令「构建一个python定时消息发送程序，面向不同Agent执行不同的定时任务」。

# What Changes

- 标准库程序支持间隔、每日定点、一次性调度。
- 各任务拥有独立收件席位、正文、启用状态及误期宽限。
- SQLite 持久记录计划发生和发送意图，结果未知不重发。
- 使用已有 send.py 与本席 IPC，不创建额外 Hub 连接。

## 待确认假设

默认采用 America/Los_Angeles 时区，可由配置替换；不会自动迁入历史提醒。

## 待 PM 决策

无阻塞项；具体任务由业主配置。

# Capabilities

## New Capabilities

- timer-message-scheduler：独立持久消息调度。

# Impact

新增 tools/timer-scheduler，运行独立进程，不改变 sessionHelper 的投递协议。
