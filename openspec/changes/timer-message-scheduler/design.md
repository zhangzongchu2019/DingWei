# Context

timer 的模型执行区间会在回合结束后被回收，因此周期调度必须在独立进程中维护。配置与状态均属于席位私有运行数据。

# Decisions

- TM-001：JSON 配置热加载，变更只安排未来时刻。daily 遵循 IANA 时区；DST 不存在时刻跳过，重复时刻执行第一次。
- TM-002：SQLite FULL 同步；每个计划发生生成稳定 request_id，先写 submitting 再调用 send.py。重启将 submitting 置 unknown，只查询原请求。
- TM-003：严格校验带相同 request_id 的正式受理回执。accepted 仅表示本地或 Hub 受理，不能宣称对端已处理。
- TM-004：数据库独占锁限制单实例。空配置默认不发送；配置无效暂停扫描。任务超出宽限跳过，不积压补发。

# Risks / Trade-offs

不宣称分布式 exactly-once；依赖本席 send.py 的幂等与持久受理协议。unknown 超24小时需人工核查，禁止通过换请求ID绕过。已受理消息不因停用调度任务自动撤回。状态数据库含正文，须保持私有权限。
