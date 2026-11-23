# sessionHelper
## 0.2.2.2 开发分支：安装向导与飞书一步配对

本段描述开发中的功能，尚未发布。现网与现有下载不因这份文档改变。

- 首次无配置运行会进入向导：`python -m sessionhelper --setup`。
- 选择 Codex 桌面应用时，向导增量配置本机 DW-MCP，保留原配置和私有备份；不启动第二个 CLI 会话。
- 选择 CLI 托管时，提供 Codex / Claude Code / OpenCode 的安装、原生登录、模型选择和真实就绪检查；通过 Web 交互。
- 默认飞书配对不要求预开户：向导显示当前 Hub 机器人入口与 `#pair` 指令，可信私聊可同时完成普通账号创建、身份绑定及个人设备批准。
- 已绑定飞书身份会复用原账号；不得接管他人账号、自动加入受限组或取得管理权限。
- 配对完成后常驻后台启动；只标记 STARTING，Web 在线/IPC 连接另核。恢复用私有 profile 的 `--run-profile` 入口，保留凭据/AI 登录。
- 桌面工具 `dw_inbox` 支持状态、未读列表、读取、确认和暂停标记；原 `send_message` 可显式发信/回复。原桌面会话自动唤醒尚未实现；当前为 MCP 主动读取/回复。
- 当前本地 IPC 实现适用于 POSIX，Windows 原生 IPC 与真实桌面集成仍待开发/真机验证。不能把源码测试当作跨平台安装包验收。
- 需要 Hub 的 0102_device_claim 迁移与同版接口；旧 Web 审批及旧凭据连接继续保留。

Mac 首轮开发验收：[macOS＋Codex 操作说明](../../docs/sessionhelper/MACOS-CODEX-PILOT.md)。

设计与范围：[桌面与飞书入网设计](../../docs/sessionhelper/DESKTOP-AND-FEISHU-ONBOARDING.md)。


`sessionHelper` 是 DingWei / feishu-bot-bridge 的会话侧适配器。它连接
`/ws/session/{SH_SESSION_NAME}?key_id={SH_KEY_ID}`，其中 `SH_SESSION_NAME`
只填短名，Hub 会按 key 绑定成员自动生成完整注册名。连接使用
`Authorization: Bearer ${SH_SECRET}` 鉴权，并按统一信封 `{id,to,from,body,ts,meta}` 双向收发。

模型授权由所选 AI 工具保管；Agent 凭据仅保存在本机私有状态文件（0600）或既有受管环境中，不写入仓库、公开配置或日志。

## 一条命令启动（Linux / Mac）

本期推荐用源码 bootstrap，不预打二进制：

```bash
cd tools/sessionhelper
./run.sh
```

首次运行会交互引导一次，之后复用本地配置并自动启动：

- 检测 `python3 >= 3.10`、所选 AI CLI（如 `claude` / `codex`）。
- 仅新建 `.venv` 时按 `requirements-runtime.lock` 校验 SHA256 安装运行依赖；现有 venv 版本一致则直接复用，不访问 pip。版本不符明确报错并保留原环境，请为新版本选择新的 `WORKPULSE_SH_VENV`。不污染全局 Python。
- 把配置写入 `~/.workpulse-sh/config`，权限强制 `600`；`SH_SECRET` 不回显、不打印、不写入仓库。
- 导出 `SH_MODE=cli`、`SH_CLI_LAUNCH=pty`、`SH_COLLECT=1`、`SH_CLI_READY_TIMEOUT=90`、`SH_CLI_REPLY_WAIT=45` 等环境变量后运行 `python -m sessionhelper`。
- 默认会静默采集本地 AI CLI 会话轮次到 DingWei，用于团队进度佐证；不会发到飞书。需关闭请联系管理员设置成员 `evidence_optout`，或本地把 `SH_COLLECT=0`。
- sessionHelper 断线会自动重连；PTY 子进程与 sessionHelper 生死绑定。

重新配置：

```bash
./run.sh --reconfigure
```

缺依赖时按平台提示安装：

```bash
# macOS
brew install python

# Debian/Ubuntu
sudo apt-get install python3 python3-venv python3-pip
```

AI CLI 需要用户自行安装并登录，本工具只托管已可用的 CLI，不代装、不保存模型账号。

本地配置项：

| 配置 | 说明 |
|---|---|
| `SH_SESSION_NAME` | 短会话名；完整注册名由 Hub 按 key 绑定成员自动生成 |
| `SH_KEY_ID` | DingWei 公开租户标识，进入地址 |
| `SH_SECRET` | DingWei 私密连接 secret，仅用于 `Authorization: Bearer` |
| `SH_CLI` | AI CLI profile，如 `claude` / `codex` |
| `SH_CLI_CMD` | 可选，自定义 CLI 启动命令 |
| `SH_CLI_CWD` | CLI 工作目录 |
| `SH_OPENCODE_DB` | 可选，opencode SQLite 会话库路径，默认 `~/.local/share/opencode/opencode.db` |
| `SH_CLI_READY_TIMEOUT` | CLI 冷启动等待时间，启动器默认 90 秒 |
| `SH_CLI_REPLY_WAIT` | CLI 首答等待时间，启动器默认 45 秒 |
| `SH_WS_BASE` | DingWei WebSocket base URL |
| `SH_COLLECT` | 是否静默采集 transcript 供佐证使用，默认 `1` |
| `SH_ASYNC_REPLY` | CLI 模式可选，`1` 表示只注入指令，不等待模型输出、不发同步回执 |
| `SH_MIRROR_TO` | 可选，默认镜像目标地址 |
| `SH_BUSY_BUFFER_MAX` | CLI 忙时本地缓存上限，默认 `100`；超限丢最旧并记录日志 |
| `SH_BUSY_REPLY_TEXT` | CLI 忙时发给请求方的节流回执文本 |
| `SH_PROVISION_ALLOWED_HOSTS` | provision 下载 host 白名单，逗号分隔，默认 `dingwei.wegoab.com` |
| `SH_PROVISION_AUDIT_DB` | provision 审计 SQLite 路径，默认 `~/.dingwei/sessionhelper_audit.db` |
| `SH_TARGET_GROUP` | 可选，producer 输出目标飞书群 chat_id；普通会话留空不会向群发 |
| `SH_TARGET_BOT` | 可选，producer 发群时强制使用的 bot_channel；留空则由 DingWei 按群归属解析 |
| `SH_PRODUCER` | 可选，`1` 表示非交互 producer，只从 stdin 推内容到 `SH_TARGET_GROUP` |

## 构建

```bash
python3 -m pip install --require-hashes --only-binary=:all: -r tools/sessionhelper/requirements-runtime.lock
make sessionhelper
./dist/sessionhelper
```

产物为单文件二进制：`dist/sessionhelper`。

## 通用环境变量

```bash
export SH_SESSION_NAME=home
export SH_KEY_ID=FB-xxx-20260701-abcd
export SH_SECRET='只在连接鉴权使用的 secret'
export SH_WS_BASE=ws://127.0.0.1:8080
export SH_BOT_NAME=UnifiedRobot
```

可选：

```bash
export SH_OUTBOX=/tmp/sessionhelper.outbox
export SH_RECONNECT_MIN=1
export SH_RECONNECT_MAX=30
```

`SH_OUTBOX` 每行格式为：

```text
目标地址|正文
```

目标地址可以是会话地址 `developer#FB-...`，也可以是飞书地址
`ou_xxx#FB-...#UnifiedRobot` / `oc_xxx#FB-...#UnifiedRobot`。

## Producer 模式：系统任务发群

普通 sessionHelper 不会自动向飞书群发消息。系统任务需要发群时，使用管理员分配给
`SYSTEM-V-TASK-INTERNAL` 的 key，并显式配置目标群：

```bash
export SH_SESSION_NAME=producer
export SH_KEY_ID=FB-system-v-task-internal
export SH_SECRET='管理员单独发放'
export SH_PRODUCER=1
export SH_TARGET_GROUP=oc_xxx
export SH_TARGET_BOT=bot-test  # 可选；群归属已在 DingWei 里时可不填
./dist/sessionhelper
```

`SH_PRODUCER=1` 时不启动交互 CLI，进程从 stdin 按行读取内容并经 DingWei 发到
`SH_TARGET_GROUP`。发送信封带 `no_mirror`，不会再进入会话镜像链路。

## 模式 A：直连模型 API

```bash
export SH_MODE=llm
export SH_PROVIDER=deepseek
export SH_API_KEY='sk-...'
export SH_MODEL=deepseek-chat
./dist/sessionhelper
```

支持 provider：

| provider | 协议 | 默认 base_url | 默认模型 |
|---|---|---|---|
| `deepseek` | OpenAI compatible | `https://api.deepseek.com/v1` | `deepseek-chat` |
| `qwen` | OpenAI compatible | `https://dashscope.aliyuncs.com/compatible-mode/v1` | `qwen-plus` |
| `kimi` | OpenAI compatible | `https://api.moonshot.cn/v1` | `moonshot-v1-8k` |
| `minimax` | OpenAI compatible | `https://api.minimax.chat/v1` | `MiniMax-Text-01` |
| `glm` | OpenAI compatible | `https://open.bigmodel.cn/api/paas/v4` | `glm-4-flash` |
| `openai` | OpenAI | `https://api.openai.com/v1` | `gpt-4o-mini` |
| `claude` | Anthropic Messages | `https://api.anthropic.com` | `claude-3-5-sonnet-latest` |
| `gemini` | Google Generative Language | `https://generativelanguage.googleapis.com/v1beta` | `gemini-1.5-flash` |

可用 `SH_BASE_URL` / `SH_MODEL` 覆盖默认值。按发起方地址维护简单对话历史，历史长度由
`SH_HISTORY_TURNS` 控制。

## 模式 B：托管终端 CLI

```bash
export SH_MODE=cli
export SH_CLI=claude
export SH_CLI_CWD=/home/ai-dev/content-center
./dist/sessionhelper
```

支持 CLI profile：

| SH_CLI | 默认命令 |
|---|---|
| `claude` | `claude --dangerously-skip-permissions` |
| `codex` | `codex` |
| `aider` | `aider` |
| `cline` | `cline` |
| `gemini` | `gemini` |

可用 `SH_CLI_CMD` 覆盖启动命令，例如：

```bash
export SH_CLI_CMD='codex --dangerously-bypass-approvals-and-sandbox'
```

sessionHelper 默认用 `SH_CLI_LAUNCH=pty` 直接托管 CLI 子进程，原始 PTY 流会同步到
DingWei Web 终端页面 `/view/<会话名>`。页面默认只读；飞书发送
`#解锁输入 <会话名> <页面码>` 后，该页面获得 8 小时输入令牌，同一会话其它页面输入权会被撤销。
需要主动收回时发送 `#锁定输入 <会话名>`。

可调参数：

```bash
export SH_CLI_SETTLE_SECONDS=1.2
export SH_CLI_USER_ACK_WAIT=10
export SH_CLI_REPLY_WAIT=60
export SH_CLI_LAUNCH=pty
export SH_CLI_LAUNCH_RETRIES=3
```

`claude` / `codex` / `opencode` 属于全屏 TUI。sessionHelper 对这几类 CLI **用 PTY 做注入**，
回复和镜像改从 transcript 读取，避免把启动框、ANSI 重绘、输入回显发回飞书：

- `claude`：自动定位 `~/.claude/projects/<cwd-slug>/*.jsonl`，解析 assistant text。
- `codex`：自动定位 `~/.codex/sessions/**/rollout-*.jsonl`，解析 `event_msg/agent_message`。
- `opencode`：只读打开 `~/.local/share/opencode/opencode.db`（可用 `SH_OPENCODE_DB` 覆盖），注入后先找晚于注入时刻且文本匹配的 user message，以其 `session_id` 定位当前会话，再等同会话下 `role=assistant` 且 `finish=true` 的 message，拼接 `part.data.type=text` 的文本作为回复。

自动定位只接受本次启动后新建/首写的 transcript，避免抓到旧 session 文件。可用
`SH_CLI_TRANSCRIPT=/path/to/session.jsonl` 手工指定 transcript。若 transcript 未出现对应
user 轮，会返回“注入未被 CLI 接收”；若 user 轮已落盘但未出现回答，会返回“答案超时”，
不会返回原始 TUI 画面。

CLI 采用懒启动：sessionHelper 会先保持 WS 在线，收到消息时启动/重试 CLI。若 Claude
因 MCP/auth/网络等原因慢启动或未就绪，进程不会退出，会向飞书返回“CLI未就绪”，后续消息仍可
继续触发有限次重试。

长耗时命令接收器可设置 `SH_ASYNC_REPLY=1`。此模式下 CLI 收到指令后只做注入和 user 轮落盘确认，
不等待 assistant 输出，也不发送同步回执；回执由 CLI 内的 wrapper/agent 自行异步发送。

## 模式 C：协议 Driver

协议 Driver 的版本化真源位于 `tools/sessionhelper/sessionhelper/`，不再依赖仓外运行副本：

```bash
export SH_MODE=driver
export SH_DRIVER=codex            # codex | claude | opencode
export SH_EMIT_SESSION_EVENT=1
export SH_TURN_TERMINAL_TIMEOUT_SECONDS=1800
./dist/sessionhelper
```

三来源输入（View 用户、Agent 互调、飞书）进入同一会话级 FIFO。每项按同一
`delivery_id` 发唯一 `queued → admitted` 生命周期事件，并带 `source`、`display_name`、
`open_id`、`queue_seq` 和完整多行 `text`。队列满时拒绝新项，不删除已展示的旧项。
`driver.deliver()` 只在独立 worker 线程执行，不阻塞 WebSocket asyncio 事件循环；admitted
回合若超过 terminal watchdog 且无新进展，会以 `terminal_timeout` 失败并推进下一项。

`SH_SIDECAR_PORT` 可选启用本机 sidecar。构建产物的 hidden imports 已包含三种 driver、
contract、sidecar 和 unified queue。

## 镜像控制

DingWei 侧通过 DM 指令：

```text
mirror on home
mirror off home
```

下发 `meta.type=mirror_control` 信封。sessionHelper 收到后只改变镜像状态，不把控制消息注入模型。
镜像开启后，CLI 输出会同步到 `meta.mirror_to` 指定的飞书地址；关闭后停止。

## 开发检查

```bash
python3 -m compileall -q tools/sessionhelper/sessionhelper tools/sessionhelper/sessionhelper.py
python3 -m unittest discover -s tools/sessionhelper/tests
```

### Dependency reproducibility

Runtime pins: websockets15.0.1 (wheel supports Python3.9+; helper floor is 3.10, see below), pexpect4.9.0, ptyprocess0.7.0, certifi2026.7.22. The lock includes PyPI SHA256 hashes for published wheels, including Linux/Mac variants; source builds are disabled. `requirements.txt` remains a compatibility entry into the same runtime lock. `run.sh` never upgrades pip, silently changes an existing venv, or installs PyInstaller. New-install failures preserve the partial venv; inspect it and select a new path rather than overwriting it. Matching versions are checked through installed distribution metadata, not a fresh download or a full installed-file attestation.

Packaging uses `requirements-build.txt` separately after the runtime lock (the Mac build entry follows this order). PyInstaller is pinned there; its transitive build dependencies are not a full hashed build-environment lock. A native binary still requires its own reviewed build and artifact hashes. This change does not claim Mac runtime or Python3.9 execution was tested on this Linux/Python3.12 seat.

### Python version compatibility

The helper floor is Python 3.10. Python 3.9 fails at import: module-level PEP 604 unions such as `dict | None` (for example `sessionhelper/app.py`) are evaluated at import time and raise `TypeError` on 3.9, so 3.9 never actually ran the helper. The `run.sh` bootstrap gate therefore requires 3.10 or newer and rejects older interpreters with an explicit error before startup.

`asyncio.timeout` exists only on 3.11+; helper call sites import `sessionhelper.asyncio_compat.timeout`, which re-exports `asyncio.timeout` on 3.11+ and selects a single-shot fallback (async-timeout-4.x semantics, raising `asyncio.TimeoutError`) on 3.10. No runtime dependency was added, so existing venvs keep matching the hash lock. The outbound generic failure path preserves `reason=internal_error` plus the exception type name (`error_type`, identifier-only) into the recovery audit instead of masking it as `outbound_confirmation_unavailable`.

Known 3.10 limit and backstop (r64a REWORK-2): 3.10 has no `Task.uncancel` / `Task.cancelling`. When this layer's timeout expiry and an external stop cancel collide in the same event-loop turn (the expiry cancels the awaited future first, the external cancel arrives before the task resumes), the fallback cannot tell the two apart and classifies the external cancel as `TimeoutError`; async-timeout 4.0.2/4.0.3 show the same limit on real 3.10. A long loop that catches `Exception` (the durable outbound writer, `sub_agent_feature_off_returns`) can therefore keep running after a single supervisor cancel. The consequence is backstopped, not left as a log difference: `supervise_connection_loops` performs bounded repeated cancellation on exit — cancel, wait at most 2 seconds, re-cancel, up to 3 rounds; if a loop still survives it logs clearly and releases the supervisor, and the outbound writer flock is freed on the exit path (`OutboundRecovery.release_writer_lock`, also called by `run_forever`) without depending on the task ending naturally. 3.11+ native cancellation is unaffected: the first cancel collects every loop and behavior is unchanged. `tests/test_outbound_writer_lifecycle.py` drives the real broker -> recovery -> supervisor chain and is red before the bounded re-cancel on real 3.10 (writer stuck, flock held), green after; 3.12 native does not regress.

r64a REWORK-3 closes the consequence layer further. `OutboundRecovery.release_writer_lock` now revokes the writer's generation before closing the fd (revoke-then-release): every `run()` owns one monotonically increasing generation, and the writer checks that fence before each claim, body send and metadata write, so a writer that survives the bounded cancels cannot start new outbound work after a forced release — an in-flight send still records its honest receipt, but no next message follows without the lock. The supervisor also retrieves every cleanup-phase child exception (tasks already done on entry, each `asyncio.wait` done set, and tasks completing after the bounded release via a done callback) and logs the type name only, restoring the old `gather(return_exceptions=True)` terminal-state guarantee on all interpreters (no "Task exception was never retrieved"). `test_forced_release_fences_old_writer_before_next_send` and the two new `test_supervise_connection_loops.py` cases are red before these fixes on real 3.10 and 3.12, green after.

`scripts/run-helper-simulated-py310.py` reproduces a 3.10 interpreter on newer ones by deleting `asyncio.timeout` and rebinding the helper modules to the fallback; `tests/test_asyncio_compat.py` is the regression gate (removing the compat import or the reason preservation turns it red). Separate 3.11 assumptions remain outside this contract: the dw123 immutable-root launcher verification (`update_launcher/cwd_import.py`) and the Mac desktop build entry (`deploy/macos/build-desktop-candidate.sh`); `setup.configure_mcp` still imports `tomllib` (3.11+) and is a known 3.10 setup-path gap tracked in the r64a report.


### Agent disk metrics: Codex daemon work directory

For a started, helper-managed Codex driver (`transport_mode=daemon_ws`,
`manage_daemon=True`), **daemon mode uses the driver-configured working directory**
(`driver._workdir`): the local daemon start command and `thread/start` both use
this cwd. It does not use an RPC subprocess PID, because this transport has none.
The disk basis stays `cli_workdir_filesystem` and refers to that configured local
thread directory's filesystem. The existing collector opens the absolute
candidate with `O_DIRECTORY|O_NOFOLLOW`, checks that it is a real directory with
stable descriptor/named device and inode, then samples that descriptor's
`fstatvfs`. Invalid candidates report unavailable; no helper-current-directory
fallback is used. External daemons (`manage_daemon is not True`) remain `workdir_unbound` (「未知」).
Claude, OpenCode, direct/proxy Codex and PTY CLI retain their existing owned-process
binding; tmux/remote/unsupported sources remain unknown. This is authenticated
helper self-report, not external-daemon namespace attestation. See the full
[A6 disk contract](../../docs/reviews/coder-a6-real-disk/CONTRACT.md).

### 飞书外部主动发送（兼容路径）

`send_message`／`send.py` 支持显式 ASCII 地址 `ou_<id>#<owner_key>#<BotName>`、`oc_<id>#<owner_key>#<BotName>`，以及旧两段 `ou_<id>#<owner_key>`／`oc_<id>#<owner_key>`。owner 与渠道含义不同；新开户配置中的 `enrolled` 是占位，真实 owner 从已验证的 Hub capability 取得。非法外部形状、其它多段／URI／email 渠道不支持且不可重试；这不是 Agent 身份解析失败后的通用回落。

外部路径先保存无正文的摘要栅栏，再最多写一次当前认证 WS；没有外部提交回执时结果始终 `unknown`、`accepted_by=unknown`、`retryable=false`。写入 WS 不等于 Hub 入队、飞书接受或用户已读。相同 request_id 同摘要只返回原未知结果，改正文／目标或在 Agent 与外部间换路会拒绝；跨重启、断链、取消后均不自动补发。新意图离线／尚无可信 owner 时明确未接管，可等待就绪后重试。

外部摘要在私有 outbox 的独立 `outbound_external_request` 表，既不保存正文，也不被 Agent writer claim。未知栅栏不自动淘汰，和 Agent 窗内记录共用 65536 条硬界；满额返回 `local_queue_full`，不能用删未知 ID 的方式自动重开发送。Hub 的渠道／跨 key 权限与原业务 meta（含 ipc_body_amr_v1）保留。发往外部地址的正文若含提及，Hub 会按既有 AMR 另行投递，与 0.2.3.39 相同；这是已知行为，非本补丁新增。helper 不新增 fanout，不做正文静态拒绝；外部结果仍为 unknown、不自动重发。若要改变外部正文 AMR 取舍，应另立单。

`dw_reply_message` 范围不变：driver 不支持 reply 操作，desktop 仅支持可靠 Agent confirmed 目标；飞书 reply 支持列入 r64b，不能用本次主动 send 修复宣称已支持。
