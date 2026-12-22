# Context

基线 SOURCE 175f291a35579f7ebc039f853792050c2c9157c7。采用现有 DriverAdapter，不修改公共 Driver 契约。

# Decisions

- DH-001：以独占子进程区间关联 Hub delivery 和原生 session；首个原生 turn/start 绑定稳定 turn，后续内部 turn 不替换入场关联。
- DH-002：Headless JSON 未携带原生事件时间。独立 Cordis 插件只转发根会话 turn/start、turn/end 的原生 time/seq，不输出思考内容。缺证据保留 unknown，禁止自动重放和自动开启下一条任务。
- DH-003：SQLite 保存会话、投递和事件。原生 session 事件立即持久化。文件锁限制单一 owner；子进程继承锁句柄，异常存活时新 owner 不竞争会话。
- DH-004：工具参数和结果分别转换为已有 SessionEvent；最终文本仅输出一次；按页重放持久事件。
- DH-005：独立 JSON 覆盖层配置官方模型与 MCP shim；用户已有 profile 不改。控制动作继续使用现有鉴权，未实现的能力明确 unsupported。
- DH-006：SIGTERM 后强制回收剩余进程组。中断但没有原生终态时不伪造完成或中断 ACK。

# Risks / Trade-offs

单轮 headless 退出，因此持久定时任务不能依赖该子进程后台存活；应由平台调度消息唤醒。历史未知状态不提供自动对账修复入口，须人工核对原生记录。本次暂不扩展通用安装向导与公共升级包。
