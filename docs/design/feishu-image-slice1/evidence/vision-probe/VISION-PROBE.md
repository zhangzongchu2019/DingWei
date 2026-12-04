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

---

# B3 复测：真 helper 驱动路径（2026-12-04T03:1xZ）

## Codex 席：PASS（产品驱动路径 → 真 CLI，标记只在像素里）

- 路径：`DriverAdapter.handle_delivery` → `_prepare_media`（读租约）→ `CodexProtocolDriver.deliver(media=[私有缓存记录])` → 真 `codex app-server --stdio`（direct 传输）。**不是** B0 的裸 JSON-RPC 探针：本次走产品适配器与产品驱动代码，turn 参数经产品 `_turn_start_writing` 钩子（观察包装，不改行为）记录。
- 二进制：本席现运行版本 `0.174.0-x86_64-unknown-linux-musl/bin/codex`（B0 为 0.173.0；两版本二进制均在盘）。模型 qwen4-max（B0 同源配置，mcp_servers 已删，不连在线 helper IPC）。
- 凭据：仅本席自有 QWEN_API_KEY（自本席 app-server /proc environ 读取，从不打印/入证据）；隔离 HOME/CODEX_HOME、env -i、短 TMPDIR。
- 正文＝成功占位「[飞书图片1，PNG，640×200，随本条输入提供]」＋读标记指令；提示文本不含标记。
- **attempt1（03:14Z，codex-driver-result-attempt1.json / img-attempt1/）：2/3**。标记 E0F661FA 被模型读成 EOF661FA（0→O 的字形误读）；turn 参数证明 localImage 已送达、receipt=done、租约已释放 ⇒ 属模型 OCR 误读，非驱动路径失败。如实保留，不删不改。
- **attempt2（03:17Z，最终，codex-driver-result.json / img/）：3/3 精确命中**（6CC86A4D / F03452ED / D846708E，回复恰为标记串）；负对照 B1CB437D 无图 → 回复 NOIMAGE、无泄漏。四格 receipt 均 done；三格读租约均在终态后释放；turn input 类型均 [text, localImage]。
- 脚本 probe_codex_driver.py、运行日志 codex-driver-probe.log（grep 凭据关键词 0 命中）。

## Claude 席：帧夹具 PASS ＋ 组长代测 PASS（本席无登录态，如实报）

- 本席 claude 2.1.215 无登录态（B0 已报），**未**在本席跑真 Claude CLI 模型回合；不借他席凭据。
- 产品路径覆盖（helper 测试，31/31 绿）：
  - `ClaudeTypedInputTest`：真 `ClaudeProtocolDriver.deliver(media=…)` → 帧捕获进程，断言 user 帧 content＝[text, image(base64)]，base64 解码逐字节等于缓存 PNG；读时 SHA 不符/超帧预算/路径逃逸均拒且**无帧**。
  - `AdapterMediaTest.test_claude_branch_passes_media`：适配器 `_bounded_deliver` claude 分支把已解析 media 原样传驱动。
- 组长 opus50tc2k 用自有登录态代测 **PASS**（claude 2.1.234、claude-haiku-4-5-20251001，3/3 命中 22CA40D8/3D3F0477/20C0D941＋负对照 NOIMAGE）：逐字转录见 **LEAD-CLAUDE-PROXY-20261203.md**（来源投递 dw-dlv_901090f7db129036378dd3680f01d638）。
- 按组长裁定：Claude 纳入首片「已验证」，前提帧格式与本测一致；**各 Claude 席实际 CLI 版本须验收时核**（代测 2.1.234 新于本席 2.1.215）。真飞书端到端（含 Claude 席现网看图）不在首片，组长另安排业主测试图验收。

## 围栏

本探针不改产品代码、不碰在线 helper、不访问现网/飞书；证据不含任何凭据值。
