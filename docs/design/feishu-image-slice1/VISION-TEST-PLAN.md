# 看图实测方案（B0：Claude 与 Codex 席各一）

目的：证明「已验证可看图席位」——模型**真正读出只存在于图片像素中的随机标记**，不是检查 JSON 合法或 image_key 存在。依据冻结设计 a8db63c8 §5.2/§10 与派单要求。本方案不改产品、不碰在线 helper、不访问现网。

## 1. 测试图（业主可接受的合成图）

- 合成 PNG，640×200（≥10px，远小于限额），白底黑字渲染一个随机标记：8 位大写 hex（如 `A3F9C2E7`），每次运行重新生成；另渲染一行干扰文字。
- 标记**只出现在图片像素里**，不出现在 prompt 文本、文件名、路径、环境变量或任何模型可见文本中。
- 记录图 SHA256、尺寸、格式；图本身入证据（合成图无隐私）。
- 生成用 Python PIL 或纯 Go image/png（本机已有其一即可）；不依赖外网。

## 2. Codex 席实测

- 二进制：本席宿主自有 app-server `0.173.0-x86_64-unknown-linux-musl/bin/codex`（与现运行席同版本；/usr/local/bin/codex 为 0.159.2，另记版本差异，不作为席位代表）。
- 隔离：私有 HOME/CODEX_HOME（短 TMPDIR），仅复制**本席自有**登录态（auth.json）；剥继承 SH_/DINGWEI_ 变量；env -i 启动 `codex app-server --stdio`（或该版本支持的等价本地入口）。
- 协议：thread/start → turn/start，input 有序 `[{type:text,text:提示}, {type:localImage,path:私有缓存图路径}]`；提示为「请读出图片中的标记字符串，只输出该字符串」。
- 判定：agent 最终回复含**精确标记串**（大小写敏感）；每驱动 3 次独立运行（每次新标记），≥2/3 命中判「可看图」；记录模型自报 id、CLI 版本、原始事件摘录（仅标记相关片段，不含凭据）。
- 负对照：同提示纯文本（无图）运行一次，回复不得含标记（证明标记非泄漏）。

## 3. Claude 席实测

- 二进制：/usr/local/bin/claude `2.1.215 (Claude Code)`（宿主现装；若与 Claude 席实际发布版本不同，记录差异并以席版本为准复测）。
- 隔离：私有 HOME，仅复制 is3 自有 .claude 登录态；若登录态失效/无权限，**不读他席凭据**，报组长请派一个 Claude 测试席协助，本驱动标 UNKNOWN。
- 协议：按 claudeDriver 现形状 `claude -p --input-format stream-json --output-format stream-json --replay-user-messages`，写一帧 user：`message.content=[{type:text,...},{type:image,source:{type:base64,media_type:image/png,data:...}}]`（官方流式输入形状，设计 §5.2）。
- 判定/负对照/记录：同 Codex（3 次新标记、≥2/3、精确匹配）。
- 若该 CLI 版本拒绝 image block（schema 不支持）：如实记录拒绝原行，判该版本「不可看图」，报组长决定升级或降为占位，不伪造成功。

## 4. 证据与围栏

- 证据件：VISION-PROBE.md（每驱动：版本、模型、图 SHA/尺寸、每次运行标记与命中布尔、负对照结果、结论）＋原始转录摘录＋图文件＋SHA256SUMS。
- 围栏：不碰在线 helper 进程/库；不向现网 Hub/飞书发任何数据；模型调用仅经本机 CLI 自有登录态；进程全部自启自收（setsid，结束按 pid 清理）；凭据不落证据、不入 Git。
- 失败语义：任何一次运行超时/崩溃如实记录；不以「JSON 被接受」冒称看图；未验证席位类型（PTY/tmux/未知 CLI/外部 MCP）首片一律安全拒绝。

## 5. 与实施的衔接

B0 结论决定 B3 驱动名单：两驱动均过 → 双驱动 typed 输入；仅一过 → 该驱动先上，另一驱动占位＋报组长；均不过 → 首片暂停报组长（不交付假能力）。B3 的真 CLI 夹具复用本方案的标记图生成与判定逻辑（延迟读/临期租约用例另加）。
