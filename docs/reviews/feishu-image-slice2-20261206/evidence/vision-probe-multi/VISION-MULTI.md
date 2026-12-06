# S-FEISHU-IMAGE-SLICE2 多图 typed-input 实测（B4 验证）

日期：2026-12-06T20:5xZ（UTC）。方法沿用首片 evidence/vision-probe（随机 8 位十六进制标记只画在像素里，640×200 PNG，每轮新标记；负对照不附图）。
本片加严：**每轮两张图**，要求按附序输出两个标记；帧由**真实 helper 代码**构造，不是手写帧。

## 一、真实 helper 路径（离线，两驱动都核）

probe_multi.py 直接 import 本分支 tools/sessionhelper 并调用真实方法（无实例副作用）：

- `DriverAdapter._fit_media_frame_prefix`（stub driver.feishu_frame_budget=CLAUDE_FRAME_BUDGET=8388608）：
  text_used=1330（64+6×正文 UTF-8 字节），两图 need=8968／6204（4×ceil(size/3)+128），total=16502 ≤ 8388608 ⇒ fitted=[1,2]，failures=[]。
- `ClaudeProtocolDriver._image_blocks(None, text, records)`：产出 2 个 image block（image/png），base64 解码后 sha256 与文件逐一相同（bytes_match=true）。
- `CodexProtocolDriver._local_image_inputs(None, records)`：产出 2 个 localImage 输入，路径均在私有 cache_root 内。
- 完整性负例：scratch 副本末字节翻转后走真实 `_image_blocks` ⇒ `media_integrity_mismatch` 拒绝（tamper_refused=true）。
- 预算溢出负例：budget=2048 ⇒ 确定性前缀拟合 fitted=[]，failures=[(1,frame_budget),(2,frame_budget)]（不拆轮、不越序）。

## 二、Codex 席 live（自有登录态）

- 二进制：codex-cli 0.174.0（app-server-daemon releases/0.174.0，与本席现用 daemon 同版）；模型 qwen4-max（本席 config 同值）。
- 凭据：本席自有 app-server 进程环境 QWEN_API_KEY（只读自 /proc，不落盘、不打印）；CODEX_HOME 隔离临时目录＋qwen provider config（与首片 probe 同）。
- 输入：`turn/start input=[text]+真实 _local_image_inputs 产出的两个 localImage`；ephemeral thread、read-only sandbox、approval never。

读数（multi-result.json 原文为准）：

```
run0 markers=DA644715,6A467DDE turn=completed agent_text="DA644715,6A467DDE" hit=true order_correct=true
run1 markers=C24BA1E4,CDD2697B turn=completed agent_text="C24BA1E4,CDD2697B" hit=true order_correct=true
负对照（无图） agent_text="NOIMAGE" noimage_answer=true leak=false
```

结论：**2/2 双标记精确命中且顺序正确，负对照未泄漏** ⇒ Codex 驱动多图 localImage 路径可看图。

## 三、Claude 席 live —— NOT_RUN（如实报）

本席自有 HOME 与首片 probe HOME 均无 Claude 登录态（首片本席 probe 即报 "Not logged in"，组长 opus50tc2k 以其自有 Claude 席代测单图 PASS，见首片 evidence/vision-probe/LEAD-CLAUDE-PROXY-20261203.md）。按组长首片裁定「不借他席凭据、Claude 席另安排」：

- 本片 Claude **helper 帧构造路径已离线实证**（上节：真实 `_image_blocks` 双图、字节一致、完整性拒绝、预算拟合），帧格式与组长代测 PASS 的 stream-json image block 完全一致（text＋N×image base64）。
- Claude CLI 本机版本 2.1.215（≥2.1.215 前提满足）。
- live 双图复测待组长安排 Claude 席代测（可直接用 probe_multi.py 的 claude_offline 产物帧）；不阻断本片交件，列为交件说明项。

## 四、attempt1 401 说明（环境配置，非产品红）

首次运行 codex_hits=0：全新 CODEX_HOME 未带 provider config，0.174.0 默认走 api.openai.com ⇒ 401 Missing bearer（attempt1-401-debug.out 原文）。复制首片 probe 的 qwen provider config.toml（无凭据值，env_key 只是变量名）后复跑即上节读数。原 attempt1 结果保留备查。

## 五、文件

- probe_multi.py —— 探针源码（真实 helper 方法调用＋live RPC）。
- multi-result.json —— 最终读数（含 helper_fit、负对照、版本）。
- multi-result-attempt1.json / attempt1-401-debug.out —— 首跑 401 备查。
- multi-*.png —— 各轮标记图（sha256 见 multi-result.json records_sha256）。
