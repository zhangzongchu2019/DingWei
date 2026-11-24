# S-MCP-AUTO-RECV-KIT 验证报告（VERIFY）

- **任务编号**：`S-MCP-AUTO-RECV-KIT`（业主 ㊿-补164，rulings `c33cce23`）
- **验证时间**：`2026-11-24T09:04Z` – `2026-11-24T09:05Z` UTC
- **执行席位**：`dwgemini4.zzc`（普通用户 `uid=1000(node)`）
- **软件环境**：`gemini 0.70.0`（`/usr/local/bin/gemini`）、`Python 3.11.2`（`/usr/bin/python3`）
- **环境隔离纪律**：所有实跑均剥离继承的 `SH_*` 与 `DINGWEI_*` 环境变量，显式设置独立临时 `HOME`、临时 `0600` 凭据文件与本地回环端口，未触碰在线 `sessionhelper` 或现网服务。

---

## 一、验证范围与诚实边界

| 对象 | 状态 | 说明 |
|---|---|---|
| `dingwei_mcp_check_hook.py` 8 项安全与行为判据＋变异门 | **已实测（8/8 PASS，8/8 变异必红）** | 本机 Python 3.11.2 对抗本地回环 `/api/external/check` 服务端 |
| **Gemini CLI `0.70.0` 端到端钩子实跑**（`BeforeAgent` / `AfterAgent`） | **已实测（3/3 场景通过）** | 本机真实 `/usr/local/bin/gemini`（`0.70.0`）触发真实钩子脚本，对抗符合 `81b52f2f` 契约的本地回环 `/api/external/check` 与本地回环 `GOOGLE_GEMINI_BASE_URL` |
| 现网 `https://dw123.cmjrt.com/api/external/check` 在线实调 | **未实测** | 本席为内部 `sessionhelper` 席位，容器内无外部 MCP OAuth Bearer token |
| **Claude Code**（`2.1.331`）配置样例与 `/loop` | **据文档，未实测** | 本机未安装 Claude Code |
| **Codex CLI**（`rust-v0.172.0`）`hooks.json` 配置样例 | **据文档与源码，未实测** | 本机未安装 Codex CLI |
| **OpenCode**（`v1.19.6`）插件模板 | **据文档与源码，未实测** | 本机未安装 OpenCode |
| `scripts/run-build-tests.sh` | **跳过（明示）** | 跳过条件：本单仅新增文档与示例脚本，未改 Go 产品代码或 `sessionhelper`；且本机未安装 Go 工具链（`go: command not found`） |

---

## 二、本机 Gemini CLI `0.70.0` 端到端实跑记录

### 2.1 实跑条件与发现

- 被测脚本：`docs/guides/examples/mcp-auto-recv/dingwei_mcp_check_hook.py`
- 钩子配置：按 `docs/guides/examples/mcp-auto-recv/gemini-settings.json` 将 `BeforeAgent` 与 `AfterAgent` 写入隔离 `$HOME/.gemini/settings.json`；默认 `0600` 临时测试凭据置于 `$HOME/.config/dingwei-mcp/token`（已去敏，测试结束后立即销毁）。
- **实测重要发现（已写回实践指南 §4.3）**：首次将钩子置于项目级 `.gemini/settings.json` 跑 `gemini --skip-trust -p` 时，`/api/external/check` 命中数为 `0`（因 Gemini CLI `0.70.0` 的 `TrustedHooksManager` 要求项目级钩子先经交互信任审批，未信任时无头模式静默跳过）；改放用户级 `$HOME/.gemini/settings.json` 后，`BeforeAgent` 与 `AfterAgent` 立即正常触发。

### 2.2 实跑命令（去凭据）

```sh
# 剥离 SH_* / DINGWEI_*，使用独立 HOME 与本地回环 /api/external/check + GOOGLE_GEMINI_BASE_URL
env -u SH_CLI -u SH_DRIVER -u SH_STATE_DIR -u SH_WS_BASE \
  HOME="$TMP_HOME" \
  DW_MCP_BASE_URL="http://127.0.0.1:<port>" \
  GEMINI_API_KEY="<loopback-test-only>" \
  GOOGLE_GEMINI_BASE_URL="http://127.0.0.1:<port>" \
  gemini --skip-trust -o json -p "hello verify"
```

### 2.3 实跑原始观测输出（去凭据，UTC `2026-11-24T09:05:12Z`）

```text
=== CASE A_EMPTY (mode=empty) rc=0 dt=15.06s ===
  /api/external/check hits=2: [{'path': '/api/external/check', 'auth_ok': True, 'body': '{}', 'mode': 'empty'}, {'path': '/api/external/check', 'auth_ok': True, 'body': '{}', 'mode': 'empty'}]
  Total HTTP LLM calls=3 (main streamGenerateContent turns=1)
  Main LLM turn #1: has_dingwei_summary=False has_forbidden_body=False has_token=False
    USER_PART: 'hello verify'

=== CASE B_ONE_PENDING (mode=one) rc=0 dt=16.90s ===
  /api/external/check hits=3: [{'path': '/api/external/check', 'auth_ok': True, 'body': '{}', 'mode': 'one'}, {'path': '/api/external/check', 'auth_ok': True, 'body': '{}', 'mode': 'one'}, {'path': '/api/external/check', 'auth_ok': True, 'body': '{}', 'mode': 'one'}]
  Total HTTP LLM calls=4 (main streamGenerateContent turns=2)
  Main LLM turn #1: has_dingwei_summary=True has_forbidden_body=False has_token=False
    USER_PART: 'hello verify'
    USER_PART: '<hook_context>[DingWei] 您有 1 条待收消息（from=dwgemini4.zzc id=dw-ext_self_test_001 bytes=42B at=2026-11-24T09:00:00Z）。请调用 DingWei MCP 工具 wait_for_messages 领取正文，并在处理完成后显式调用 ack 确认。</hook_context>'
  Main LLM turn #2: has_dingwei_summary=True has_forbidden_body=False has_token=False
    USER_PART: 'hello verify'
    USER_PART: '<hook_context>[DingWei] 您有 1 条待收消息（from=dwgemini4.zzc id=dw-ext_self_test_001 bytes=42B at=2026-11-24T09:00:00Z）。请调用 DingWei MCP 工具 wait_for_messages 领取正文，并在处理完成后显式调用 ack 确认。</hook_context>'
    USER_PART: '[DingWei] 您有 1 条待收消息（from=dwgemini4.zzc id=dw-ext_self_test_001 bytes=42B at=2026-11-24T09:00:00Z）。请调用 DingWei MCP 工具 wait_for_messages 领取正文，并在处理完成后显式调用 ack 确认。'
    USER_PART: '<hook_context>[DingWei] 您有 1 条待收消息（from=dwgemini4.zzc id=dw-ext_self_test_001 bytes=42B at=2026-11-24T09:00:00Z）。请调用 DingWei MCP 工具 wait_for_messages 领取正文，并在处理完成后显式调用 ack 确认。</hook_context>'

=== CASE C_TIMEOUT_FAILOPEN (mode=slow) rc=0 dt=22.59s ===
  /api/external/check hits=2: [{'path': '/api/external/check', 'auth_ok': True, 'body': '{}', 'mode': 'slow'}, {'path': '/api/external/check', 'auth_ok': True, 'body': '{}', 'mode': 'slow'}]
  Total HTTP LLM calls=3 (main streamGenerateContent turns=1)
  Main LLM turn #1: has_dingwei_summary=False has_forbidden_body=False has_token=False
    USER_PART: 'hello verify'
```

### 2.4 三场景判据核对

1. **Case A（无待收 `count=0`）**：`BeforeAgent` 与 `AfterAgent` 共 2 次只读命中 `/api/external/check`（`auth_ok=True`、`body='{}'`）；脚本零输出；模型主请求仅 1 轮（无额外续跑模型调用），请求体中 `has_dingwei_summary=False`，仅含原提示 `'hello verify'`。
2. **Case B（造一条发给自己的测试待收：`from="dwgemini4.zzc"`、`id="dw-ext_self_test_001"`、`body_bytes=42`，并故意在 mock 响应夹带 `body="SECRET_BODY_MUST_NOT_BE_INJECTED_9944"`）**：
   - `BeforeAgent` 成功将条数与元数据摘要注入 Gemini CLI 的 `<hook_context>`；
   - `has_forbidden_body=False`、`has_token=False`（正文与凭据均未进入模型上下文）；
   - `AfterAgent` 首次 `stop_hook_active=False` 触发 1 次有界续跑后，第二次 `stop_hook_active=True` 立即零输出放行（甚至未发起第 4 次 HTTP `check`），进程 `rc=0` 正常结束，无死循环。
3. **Case C（服务端卡顿 3.5 秒超时）**：两次钩子均在 `2.5s` 超时阈值内静默返回，零输出、零注入、不阻塞用户回合（`rc=0`，主模型回合数保持 1）。

---

## 三、脚本 8 项安全与行为判据及变异读数（UTC `2026-11-24T09:04:36Z`）

对 `docs/guides/examples/mcp-auto-recv/dingwei_mcp_check_hook.py` 逐条执行正向断言与定向删保护变异（均在临时副本变异，原文件未修改）：

| 编号 | 判据 | 正向结果 | 变异方式（删保护） | 变异读数 |
|---|---|---|---|---|
| C1 | `count == 0` 时零 stdout、零 stderr、rc=0 | PASS | 删除 `if count <= 0: return None` | **RED**（输出含空摘要 JSON） |
| C2 | `count > 0` 时 Claude/Codex/Gemini 均按规范 JSON 注入元数据摘要，**不注 `body`、不泄 token** | PASS | 在 `format_summary` 拼入 `item.get('body')` | **RED**（触发 `leaked body/token`） |
| C3 | `0644` 宽权限凭据文件被拒且零 HTTP 请求 | PASS | 删除 `(st.st_mode & 0o077) != 0` 校验 | **RED**（触发 `wide perm accepted!`） |
| C4 | 指向 `0600` 文件的软链接凭据被拒且零 HTTP 请求 | PASS | 将 `os.lstat` 改为 `os.stat` | **RED**（触发 `symlink accepted!`） |
| C5 | `Stop` / `AfterAgent` 在 `stop_hook_active=True` 时零输出防死循环 | PASS | 删除 `stop_hook_active` 放行判断 | **RED**（触发 `stop loop not blocked`） |
| C6 | 传入 `--timeout 10` 对抗 3.5s 慢服务端仍被硬上限钉在 ≤3.0s 静默退出 | PASS | 将 `min(float(raw), MAX_TIMEOUT_SECONDS)` 改为 `float(raw)` | **RED**（`dt=3.57s`，触发 `timeout not capped`） |
| C7 | 拒绝非回环明文 `http://example.com`，允许 `https://dw123.cmjrt.com` | PASS | `_is_allowed_base_url` 兜底 `return False` 改为 `return True` | **RED**（触发 `remote http allowed!`） |
| C8 | 拒绝 `--token` 命令行参数且零 stdout / 零 stderr（不把参数值回显到 stderr） | PASS | `_SilentArgumentParser.error` 改为 `super().error(message)` | **RED**（`stderr` 泄漏 usage/flag 文本） |
