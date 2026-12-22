# 按 Agent 发送定时消息

Python 3.10+，仅标准库。独立常驻进程运行，不依赖 LLM 回合或后台 sleep；通过 timer 本席的 `send.py` 和已认证 IPC 发信。没有任何 Hub 或 LLM 密钥写入配置。

## 配置

初始配置使用 `tasks.empty.json`，没有任务、不会发送消息。业主自行重建调度信息；`tasks.example.json` 仅为禁用的格式示例，不能视为历史任务恢复。

一个任务配置一个 `target`、`message` 和稳定的 `id`；同一 Agent 可配置多项任务。

| schedule.type | 参数 | 行为 |
|---|---|---|
| interval | seconds、anchor（带时区） | 以 anchor 为锚点每隔指定秒数运行 |
| daily | times，例如 `["06:30","18:30"]` | 按任务 timezone 或全局 timezone 的当地时间运行 |
| once | at（带时区） | 只执行一次 |

`enabled: false` 暂停任务。保存有效配置后下一轮自动加载；建议编辑临时文件、validate 通过后原子替换配置。配置错误时暂停调度，不继续使用旧配置发信。

默认时区 `America/Los_Angeles`，自动处理冬夏令时；若需要全年固定 UTC−8，使用 `Etc/GMT+8`。夏令时跳过的当地时刻不执行，回拨重复的时刻只执行第一次。interval 按实际经过秒数计算。

`misfire_grace_seconds` 默认120秒。首次启用只安排当前及未来时刻；停机错过且超出宽限的任务记录 skipped，不集中补发。修改任务内容或时间后重新安排未来任务，既往发送记录保留。需要补发时应人工核对并另建明确的一次性任务。

## 使用

```bash
python3 scheduler.py --config tasks.json validate
python3 scheduler.py --config tasks.json plan
python3 scheduler.py --config tasks.json --db state.sqlite run
python3 scheduler.py --config tasks.json --db state.sqlite status
```

`plan` 只显示各任务的下一次 UTC 时刻。`run --once` 执行一轮真实扫描，**不是试运行**。

程序通过同一个数据库的独占锁防止重复启动。配置、数据库及其目录只给席位用户访问；数据库包含发送正文。停止可发 SIGTERM，Docker 建议 stop timeout 30秒并使用 restart=unless-stopped。

## 回执与恢复

每次计划发生生成稳定 request_id，发送前先将意图写入 SQLite。进程在发送中崩溃后只查原 request_id，不重发；查询超过24小时仍未明确则标记需要人工核对。

- `accepted`：本地 helper 或 Hub 已持久受理，**不表示对端 Agent 已处理**。
- `unknown`：结果未知，仅查询原请求状态；该任务的后续周期跳过，其他任务继续。
- `rejected`：明确拒绝；不自动换新请求重试。
- `skipped`：错过时限或前次结果未知。
- `cancelled`：尚未尝试的任务因配置变更、暂停或删除取消。

已受理的消息不能通过删除调度任务撤回；须另走平台正式撤回流程。

## 测试

```bash
python3 -m unittest discover -s tools/timer-scheduler/tests -v
```

测试使用本地替身，不向实际 Agent 发消息。
