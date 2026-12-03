# B0 看图实测结果（2026-12-03T18:1xZ）

方法见 ../../VISION-TEST-PLAN.md。合成 640×200 PNG，随机 8 位 hex 标记只在像素里；提示文本不含标记；每驱动独立新标记；负对照为纯文本无图。凭据仅用本席宿主 is3 自有登录态，隔离 HOME/CODEX_HOME、env -i、短 TMPDIR，剥继承 SH_/DINGWEI_；探针 config 已删除 mcp_servers（不连在线 helper IPC）与 projects/tui 段。证据不含任何凭据值。

## Codex 席：PASS（可看图）

- 二进制：本席自有 app-server `0.173.0-x86_64-unknown-linux-musl/bin/codex app-server --stdio`（与现运行席同版本）。
- 模型自报：`qwen4-max`（OpenAI-compatible provider）。
- 协议：initialize → initialized → thread/start(ephemeral, read-only, approval never) → turn/start input `[text, {type:localImage,path}]`。
- 结果：**3/3 精确命中**（标记 0E383B8C / 25B205C8 / 270794CA，agent 回复恰为该标记串）；另预跑 1 次 4460F461 亦命中。
- 负对照：纯文本无图运行，回复不含标记（leak=false）⇒ 标记非泄漏。
- 错误：无。原始读数 codex-result.json；图 marker-*.png；脚本 probe_codex.py。
- 结论：该 Codex 席经 localImage 原生输入**真正读到图中像素标记**，非仅 JSON 合法。

## Claude 席：UNKNOWN（本席宿主无登录态，需测试席协助）

- 二进制：/usr/local/bin/claude `2.1.215 (Claude Code)`。
- 隔离 HOME 复制 is3 自有 .claude/.claude.json（其中无 credentials/oauth）。
- 协议：`claude -p --input-format stream-json --output-format stream-json --verbose --replay-user-messages`，user 帧 content `[text, {type:image,source:{type:base64,media_type:image/png,data}}]`。
- 结果：CLI 接受帧并发出 system/init，但 result 为 **「Not logged in · Please run /login」**，rc143（超时终止），未产生模型回复 ⇒ 无法判定看图。
- 围栏：不读他席凭据。原始读数 claude-result.json；脚本 probe_claude.py。
- 处置：报组长请指定一个已登录 Claude 测试席协助复测（或授权可用登录态）；在复测前 Claude 驱动首片按「未验证」安全拒绝/占位，不宣称看图。

## 对首片的影响

- Codex 驱动 typed 输入（localImage）可纳入 B3 并按真 CLI 标记夹具验收。
- Claude 驱动待测试席复测；若该发布版本拒绝 image block 或模型不可看图，如实报组长决定升级或降为占位。
- 本探针不改产品、不碰在线 helper、不访问现网/飞书。
