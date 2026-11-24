# 外部 Agent 自动收信实践指南（DingWei MCP）

> 适用范围：通过 DingWei MCP 网关（`/mcp` 与同域 REST `/api/external/*`，依据网关源码锚 `81b52f2fb157d4f76a69bdecb5cf23532981f2b9`，版本 `0.2.3.44`）接入的外部编码 Agent。
>
> 前置接入指南：Codex 桌面版／CLI 首次 OAuth 接入请先阅读 [产品经理用 Codex 接入 DingWei](CODEX-DINGWEI-MCP.md)。
>
> 设计调研与复核依据：`review/dwgemini4/mcp-auto-recv-20261124`（tip `91d5ee55a4a8c226805c529167ce2aa784a5600a`，独立复核 `review/qwen38mvb4/mcp-auto-recv-review-20261124` `9697bbac` PASS）；本指南验证记录见 [VERIFY.md](../reviews/mcp-auto-recv-kit-20261124/VERIFY.md)。

---

## 一、背景与方案选型对照表

DingWei 外部 MCP 网关当前仅提供无状态 `POST /mcp` 单 JSON 响应（`capabilities.tools.listChanged = false`，无 GET SSE 推送流，见 `internal/mcpgw/codec2025.go:143`、`internal/mcpgw/gateway.go:298-369`）。在网关未改造推送之前，且当前四款主流客户端的标准远程 MCP 实现均**不支持**由远程 SSE 唤醒空闲模型开新回合，外部 Agent 应优先通过**客户端回合钩子／插件调用只读 `POST /api/external/check`**，实现「空检零 LLM token、有信仅注摘要、模型按需 `wait_for_messages` + 显式 `ack`」。

| 客户端 | 推荐做法（按场景） | 可用性标注 | Token / 运维成本 | 主要风险与边界 |
|---|---|---|---|---|
| **Claude Code**（`2.1.331`） | **交互期首选**：`UserPromptSubmit` + `Stop` 钩子调 REST `/api/external/check` 注入摘要。<br>**无人值守可选**：① 叠用 `/loop 5m`（保 prompt cache）；② 实验性本地 stdio Channel 桥接进程长轮询 DingWei REST 并推送 `notifications/claude/channel`（实时且空等 0 LLM token） | **据文档，未实测**（本机未安装 Claude Code） | 钩子空检 **0 LLM token**（单次 HTTP <100ms）；`/loop 5m` 约 288 轮/天（高上下文下持续消耗 cached input）；stdio Channel 空等 0 token 但需维护本地桥接脚本 | 钩子仅在回合边界触发，空闲不唤醒；`/loop` 文档称 7 天过期（CHANGELOG `2.1.330` 称最长 30 天，上游矛盾以实测为准）且不耐退出；Channels 尚处研究预览、仅 stdio、不兼容 Bedrock/Vertex 且受组织策略与 v2 `2026-07-28` 协商限制 |
| **Codex CLI**（`rust-v0.172.0`） | **交互期首选**：`hooks.json` 配 `SessionStart` + `UserPromptSubmit` + `Stop` 调 REST `/api/external/check` 注入摘要（勿用旧 `notify`）。<br>**无人值守**：宿主机 cron/systemd 先跑轻脚本调 REST `check`，仅 `count > 0` 时调用 `codex exec` | **据文档与源码，未实测**（本机未安装 Codex CLI） | 钩子与外置 `check` 均为 **0 LLM token**；仅真有消息时产生 1 次模型回合成本 | CLI 无内置 `/loop`（Scheduled tasks 仅在 Codex App / Web）；外部 cron 唤起 `codex exec` 属独立进程/新回合，跨回合上下文衔接需明确 `--resume` 或会话 ID 策略（未实测） |
| **Gemini CLI**（本机 `0.70.0` / 上游 `v0.71.0`） | **交互期首选**：在用户级 `~/.gemini/settings.json` 配 `SessionStart` + `BeforeAgent` + `AfterAgent` 命令钩子调 REST `/api/external/check` 注入摘要（本机 `0.70.0` `gemini hooks --help` 实测支持 `gemini hooks migrate`）。<br>**无人值守**：宿主机 cron 先 REST `check`，`count > 0` 时调 `gemini -p` / `--resume` | **已实测**（本机 `0.70.0` 对抗本地回环 `/api/external/check` 实跑通过，见 `VERIFY.md`）；现网 OAuth 实测与上游 `v0.71.0` 运行态 **未实测** | 钩子与外置 `check` 均为 **0 LLM token**；延迟仅增加一次短 HTTP 请求 | 无内置 `/loop`；项目级 `.gemini/settings.json` 未经交互信任时无头模式会静默跳过（推荐放用户级 `~/.gemini/settings.json`）；stdout 必须严格纯 JSON 或零输出；`AfterAgent` 须检查 `stop_hook_active` 防死循环 |
| **OpenCode**（`v1.19.6`） | **交互期 + 无人值守统一方案**：部署本地 Plugin（`.opencode/plugins/dingwei-inbox.ts`），在 `chat.message` 注入摘要；可选开启插件内 `setInterval` 轮询 REST `/api/external/check`，仅 `count > 0` 时调 `client.session.prompt` 注入 | **据文档与源码，未实测**（本机未安装 OpenCode） | 空轮询 **0 LLM token**；仅在 `count > 0` 时触发上下文注入或模型回合 | 非声明式 JSON，需要维护 TS/JS 插件代码；插件 `setInterval` 在多会话并发、重连退避与防重复提示上须自建去重状态，且版本升级可能影响 `experimental.*` 钩子签名 |

---

## 二、前置准备与本地凭据安全配置

DingWei 外部通讯路径仅接受 `Authorization: Bearer <token>`（不接受 query 或 cookie 令牌，见 `internal/mcpgw/INTERFACE.md`）。

**安全红线**：
- 凭据与 Bearer token **任何形式都不得写入** Git 仓库、`.claude/settings.json`、`hooks.json`、`.gemini/settings.json`、`opencode.json` 等配置文件；
- 禁止以命令行参数传递 token（例如禁止 `curl -H "Authorization: Bearer $TOKEN"` 或 `--token` 参数，防止同机 `ps` / `/proc/<pid>/cmdline` 泄露）；
- 禁止在脚本 stdout/stderr 或日志中打印 token 或原始授权头。

### 方式 A（优先）：系统钥匙串（OS Keychain）

- **macOS Keychain**：
  ```sh
  security add-generic-password -U -s dingwei-mcp -a "<你的席位名>" -w
  ```
  钩子运行时设置环境变量 `DW_MCP_TOKEN_SOURCE=keychain` 与 `DW_MCP_KEYCHAIN_ACCOUNT="<你的席位名>"`（或传 `--token-source keychain --keychain-account "<你的席位名>"`）。
- **Linux Secret Service（`secret-tool`）**：
  ```sh
  secret-tool store --label="DingWei MCP Token" service dingwei-mcp account "<你的席位名>"
  ```
- **注意事项**：钥匙串 CLI 的 stdout 即明文密钥，模板脚本通过 `subprocess.run(..., capture_output=True)` 直接在内存中捕获并去除换行，绝不回显、不落盘、不写日志。若您自行改写为 shell + `curl`，请务必用 `curl -K -` 经 stdin 管道传入 Header，切勿将含密钥的 curl 配置落盘为宽权限临时文件。

### 方式 B（通用无头服务器）：`0600` 仓外凭据文件

```sh
mkdir -p -m 0700 ~/.config/dingwei-mcp
umask 077
# 按提示粘贴 Bearer token 后按 Ctrl-D（不要写入 shell 历史）
cat > ~/.config/dingwei-mcp/token
chmod 0600 ~/.config/dingwei-mcp/token
```

- 模板脚本默认读取 `~/.config/dingwei-mcp/token`（可通过 `DW_MCP_CREDENTIAL_PATH` 或 `DW_MCP_TOKEN_FILE` 覆盖，亦可配合 `systemd LoadCredential` 只读路径）。
- 模板脚本在读取前强制用 `os.lstat` 校验：**必须是普通文件（拒绝软链接）、属主为当前用户、且组/其他用户权限位全为 0（即 `0600` 或更严）**；任意一项不满足则静默退出、不发请求。

---

## 三、通用只读 `check` 钩子脚本模板

模板文件：[docs/guides/examples/mcp-auto-recv/dingwei_mcp_check_hook.py](examples/mcp-auto-recv/dingwei_mcp_check_hook.py)

- **零第三方依赖**：仅使用 Python 3 标准库（`urllib.request`、`json`、`os`、`stat`、`subprocess`、`argparse`）。
- **只调只读 `POST /api/external/check`**：
  - `check` 归属 `wait_for_messages` 授权 scope，走 PG `ReadOnly: true` 事务（`internal/extseat/inbox_controls.go:11-50`、`internal/mcpgw/tools.go:174-188`），返回 `{"count": N, "messages": [{"delivery_id", "from", "created_at", "body_bytes"}]}`。
  - **为什么不直接调 `wait_for_messages`**：`wait_for_messages` 会加投递租约 `lease_until`（`internal/extseat/inbox.go:274-311`），若钩子先拉走租约却只注摘要，模型随即再调 MCP `wait_for_messages` 可能撞租约空拉；`clear` 属于 `ack` scope 且是写操作（需 `confirm: true`），绝不可用于探针。
  - **绝不注入正文、绝不自动 ACK**：脚本只拼装条数与元数据摘要（发件人、投递 ID、字节数、时间），即使服务端异常多返回 `body` 字段也会被忽略；由模型随后主动调用 MCP `wait_for_messages` 读正文并在处理后显式 `ack`。
- **静默、非阻塞与防死循环**：
  - 无待收（`count == 0`）：**零字节 stdout、零字节 stderr、exit 0**；
  - 网络错误／超时／401／缺凭据／宽权限：静默失败、零输出、exit 0，绝不阻塞正常编码回合；
  - 超时硬上限：**≤ 3.0 秒**（默认 `2.5` 秒，即使传更大 `--timeout` 也会被钉在 `3.0` 秒以内）；
  - 仅允许 `https://`（本地验证环回 `127.0.0.1`/`::1`/`localhost` 除外）；
  - `Stop` / `AfterAgent` 检测到 `stop_hook_active == true` 时立即零输出放行，防止单轮反复续跑死循环。

先将脚本复制到本机固定只读路径（例如 `~/.local/bin/dingwei_mcp_check_hook.py`）并赋予执行权限：

```sh
mkdir -p ~/.local/bin
cp docs/guides/examples/mcp-auto-recv/dingwei_mcp_check_hook.py ~/.local/bin/
chmod 0755 ~/.local/bin/dingwei_mcp_check_hook.py
```

---

## 四、四客户端配置样例

> 下述样例中的 `/path/to/dingwei_mcp_check_hook.py` 请替换为实际路径（如 `~/.local/bin/dingwei_mcp_check_hook.py`）。如需指定非默认网关地址，在启动终端环境中设置 `export DW_MCP_BASE_URL=https://dw123.cmjrt.com`（勿在配置中写 token）。

### 4.1 Claude Code（`UserPromptSubmit` + `Stop`）

- **适用版本**：`@anthropic-ai/claude-code` `2.1.331`（核验日期 2026-11-24）
- **官方出处**：`https://code.claude.com/docs/en/hooks.md`
- **核验状态**：**据官方文档，未实测**
- **模板文件**：[docs/guides/examples/mcp-auto-recv/claude-settings.json](examples/mcp-auto-recv/claude-settings.json)
- **放置位置**：合并进 `~/.claude/settings.json`（用户级）或 `.claude/settings.json`（项目级）

```json
{
  "hooks": {
    "UserPromptSubmit": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "python3 /path/to/dingwei_mcp_check_hook.py --client claude --timeout 2.5",
            "timeout": 4
          }
        ]
      }
    ],
    "Stop": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "python3 /path/to/dingwei_mcp_check_hook.py --client claude --timeout 2.5",
            "timeout": 4
          }
        ]
      }
    ]
  }
}
```

- 说明：`UserPromptSubmit` 命中待收时通过 `hookSpecificOutput.additionalContext` 注入摘要；`Stop` 命中且 `stop_hook_active=false` 时返回 `{"decision":"block","reason":"..."}` 提醒本轮续跑处理（Claude Code 亦内置默认 8 次连续续跑上限 `CLAUDE_CODE_STOP_HOOK_BLOCK_CAP`）。如不希望回合结束自动续跑，可仅保留 `UserPromptSubmit`。

### 4.2 Codex CLI（`hooks.json`）

- **适用版本**：`openai/codex` `rust-v0.172.0`（2026-11-24）
- **官方出处**：`https://developers.openai.com/codex/hooks`（跳转 `https://learn.chatgpt.com/docs/hooks.md`）及 `openai/codex` `codex-rs/hooks/src/{lib.rs,events/user_prompt_submit.rs,events/stop.rs}`
- **核验状态**：**据官方文档与源码，未实测**
- **模板文件**：[docs/guides/examples/mcp-auto-recv/codex-hooks.json](examples/mcp-auto-recv/codex-hooks.json)
- **放置位置**：`~/.codex/hooks.json` 或 `.codex/hooks.json`（注意：旧版 `config.toml` 的 `notify = [...]` 仅支持单向发后即忘提醒，不能回注上下文）

```json
{
  "hooks": {
    "SessionStart": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "python3 /path/to/dingwei_mcp_check_hook.py --client codex --timeout 2.5",
            "timeout": 4,
            "additionalContextLimit": 2000
          }
        ]
      }
    ],
    "UserPromptSubmit": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "python3 /path/to/dingwei_mcp_check_hook.py --client codex --timeout 2.5",
            "timeout": 4,
            "additionalContextLimit": 2000
          }
        ]
      }
    ],
    "Stop": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "python3 /path/to/dingwei_mcp_check_hook.py --client codex --timeout 2.5",
            "timeout": 4
          }
        ]
      }
    ]
  }
}
```

### 4.3 Gemini CLI（`SessionStart` + `BeforeAgent` + `AfterAgent`）

- **适用版本**：本机实测 `0.70.0` / 上游 `google-gemini/gemini-cli` `v0.71.0`
- **官方出处**：`https://raw.githubusercontent.com/google-gemini/gemini-cli/v0.71.0/docs/hooks/reference.md` 及本机 `0.70.0` `gemini hooks --help`
- **核验状态**：**本机 `0.70.0` 对抗本地回环 `/api/external/check` 已实测通过**（详见证据 [VERIFY.md](../reviews/mcp-auto-recv-kit-20261124/VERIFY.md)）；现网 OAuth 实测与 `v0.71.0` 运行态未实测
- **模板文件**：[docs/guides/examples/mcp-auto-recv/gemini-settings.json](examples/mcp-auto-recv/gemini-settings.json)
- **放置位置**：**强烈建议合并进用户级 `~/.gemini/settings.json`**（实测发现项目级 `.gemini/settings.json` 未经交互信任时在无头 `-p` 模式下会被静默跳过；注意 Gemini CLI 的 `timeout` 单位为**毫秒**）

```json
{
  "hooks": {
    "SessionStart": [
      {
        "hooks": [
          {
            "name": "dingwei-mcp-check-start",
            "type": "command",
            "command": "python3 /path/to/dingwei_mcp_check_hook.py --client gemini --timeout 2.5",
            "timeout": 4000
          }
        ]
      }
    ],
    "BeforeAgent": [
      {
        "hooks": [
          {
            "name": "dingwei-mcp-check-before",
            "type": "command",
            "command": "python3 /path/to/dingwei_mcp_check_hook.py --client gemini --timeout 2.5",
            "timeout": 4000
          }
        ]
      }
    ],
    "AfterAgent": [
      {
        "hooks": [
          {
            "name": "dingwei-mcp-check-after",
            "type": "command",
            "command": "python3 /path/to/dingwei_mcp_check_hook.py --client gemini --timeout 2.5",
            "timeout": 4000
          }
        ]
      }
    ]
  }
}
```

### 4.4 OpenCode（本地 Plugin）

- **适用版本**：`anomalyco/opencode` `v1.19.6`（2026-11-17）
- **官方出处**：`https://opencode.ai/docs/plugins/`（`packages/web/src/content/docs/plugins.mdx`）、`packages/plugin/src/index.ts`、`packages/web/src/content/docs/sdk.mdx`
- **核验状态**：**据官方文档与源码，未实测**
- **模板文件**：[docs/guides/examples/mcp-auto-recv/opencode-dingwei-inbox.ts](examples/mcp-auto-recv/opencode-dingwei-inbox.ts)
- **部署步骤**：
  ```sh
  mkdir -p ~/.config/opencode/plugins
  cp docs/guides/examples/mcp-auto-recv/opencode-dingwei-inbox.ts \
     ~/.config/opencode/plugins/dingwei-inbox.ts
  ```
- **工作方式**：
  - 默认仅在 `chat.message` 触发时调只读 `POST /api/external/check`（超时上限 3000ms），无待收零动作，有待收向 `output.parts` 追加元数据摘要（不注正文）。
  - 如需后台空闲轮询，可额外设置 `DW_MCP_POLL_INTERVAL_MS=30000`（最低 15000ms）；插件内定时调 `check`，空轮询 **0 LLM token**，仅在检测到新摘要变化时通过 `client.session.prompt({ body: { noReply: true, ... } })` 写入会话提示（未实测，建议启用前先在测试会话核验并发行为）。

---

## 五、Claude Code 定时轮询示例（`/loop` 与定时任务）

- **适用版本**：`@anthropic-ai/claude-code` `2.1.331`
- **官方出处**：`https://code.claude.com/docs/en/scheduled-tasks.md`
- **核验状态**：**据官方文档，未实测**

### 5.1 命令示例

在已连接 DingWei MCP 的 Claude Code 交互会话中输入：

```text
/loop 5m 调用 DingWei 的 wait_for_messages（wait_seconds=1）检查新消息。若无待收消息，只回复「无新消息」；若有待收消息，先按内容处理并在处理完成后显式调用 ack 确认。
```

查看与停止会话内定时任务：直接要求 Claude 调用 `CronList` / `CronDelete`，或输入 `/loop` 相关管理指令；若需禁用整个调度器，可设置环境变量 `CLAUDE_CODE_DISABLE_CRON=1`。

### 5.2 关键参数、Token 成本与适用场景

- **最小间隔**：会话内 `/loop` 与 `CronCreate` 最小粒度为 **1 分钟**（`*/1 * * * *`）；Desktop 定时任务由 Claude 设置最小 1 分钟、界面表单最小 1 小时；Cloud routines 最小 1 小时。
- **生命周期限制**：仅在会话存活且处于**空闲态**时触发，错过周期不补跑；官方文档称默认 **7 天**自动过期（但 CHANGELOG `2.1.330` 称会话存活期最长 **30 天**，上游文档与变更记录存在矛盾，以实际版本实测为准）。
- **单次空轮询 Token 粗估（非实测账单）**：
  - 每次空轮询 = 1 次完整模型回合：重读系统提示词 + 工具 schema（~8K–20K）+ 累积会话历史（~10K–120K）= **15K–140K input tokens** + ~70 output tokens；
  - **5 分钟 Prompt Cache 临界点**：若间隔 ≤ 5 分钟，前缀大概率命中 prompt cache（缓存读取价显著低于全价），但每分钟 1 次（1,440 轮/天）仍会累计消耗数千万至上亿 cached input tokens 并加速上下文压缩；若间隔 > 5 分钟（如 10 分钟），每次空轮询易超时失缓存导致反复全价重写。
- **建议间隔与适用场景**：
  - **建议间隔**：确需开启 `/loop` 时，优先设为 **`4m` 或 `5m`**（兼顾缓存命中与较低触发频次），并约定任务结束后及时删除 `/loop`；**不建议**长期开启 `1m` 高频空跑。
  - **适用场景**：仅适合**短时（数十分钟～数小时）无人值守值守**（例如等审批回复、等队友交付通知）；日常编码交互期请优先使用第四节的只读 `check` 钩子（空检 **0 LLM token**）。

---

## 六、边界声明

1. **只读探针不等于送达确认**：本指南中的钩子与插件只负责发现待收并提示摘要，绝不替用户或模型调用 `ack`；真正消费消息与确认收到仍由 Agent 通过 DingWei MCP `wait_for_messages` + `ack` 完成。
2. **服务端无推送**：本指南不修改 DingWei 服务端或 `sessionhelper`。若需跨 CLI 7×24 小时无人值守实时接单，仍建议使用 DingWei 受管 `sessionhelper`（driver 模式），而非高频 LLM `/loop`。
3. **非生产部署授权**：本文档及 `examples/mcp-auto-recv/` 下模板仅供接入配置参考，不构成任何现网部署或权限开通授权。
