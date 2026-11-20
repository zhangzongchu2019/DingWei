# S-EXTSEAT-DEDUP-A PM05 业主模型只读评估（qwen38mvb4.zzc）

只读评估，不改代码、不改设计冻结件（09cabc5d4）。依据组长 2026-11-19T23:5xZ 令（rulings ㊿-补142④）。代码行号引候选 eebc1ffef（与基线 5248e813 在所述文件逐字节同，除 extseat 本片改动）。

业主原话（23:0xZ）：「同一套 AGENT 运行环境应该只有一个身份。但是允许不同 AGENT 使用同样的 FEISHU 身份挂上来。此时最多允许 4 个是成立的。」

与现冻结差别：现冻结＝同人同目标一席、该席最多 4 枚活令牌（cap 单位＝令牌／席）、client_id 不进键（PM05 丙）。业主要＝不同 Agent（如 Codex 与 Claude）共用同一飞书身份各自成席、每人上限 4 席（cap 单位＝席／人）、同一运行环境再授权复用原席。两处实质变化：cap 计数单位（令牌→席）、去重键需含「运行环境」区分量。

## 一 授权时可用信号（可区分性与稳定性）

| 信号 | 代码出处 | 能区分什么 | 可伪造性 | 稳定性 |
|---|---|---|---|---|
| OAuth client_id | mcpgw/oauth.go:105/111-116；codex_client.go:13/15 | 产品族：Codex 全球共用 pinned URL `https://chatgpt.com/oauth/codex/client.json`（或本地镜像 /mcp/clients/codex.json）；Claude Code 等走 CIMD Resolve（oauth.go:116，clients.go:59）为其 CIMD URL | 高：公共客户端 auth_method=none（oauth.go:58），client_id 为公开 CIMD URL，任一客户端可任报 | 按产品族稳定（pinned/CIMD URL 不随重装变）；不区分同产品的两个实例。本基线无 DCR（DCR 为另片 mcp-dcr，未入基线；即便有，DCR client_id 重装/再注册即变，更不稳定） |
| MCP initialize clientInfo.name/version | mcpgw/codec2025.go:68-75（结构）、:131（仅非空校验） | 产品名/版本（客户端自报，如 codex／claude-code 一类） | 高：完全由客户端自报 | 名按产品稳定、版本随升级变；不区分实例。🔴 现仅校验非空，不落库、不与签发关联（rg 核 ClientInfo.Name 无持久化消费） |
| 授权页用户选择 target_agent | feishulogin/connect.go:197（IssueRequest.TargetAgent） | 被绑定的内部目标 Agent，非运行环境 | 用户自选（合法输入） | 稳定但语义是「目标」不是「客户端运行环境」 |
| 飞书主体 ph（tenant+app+open_id） | extseat/service.go:450/463（现去重键） | 人（同一飞书身份） | 低：飞书 OAuth 服务端核验 | 稳定。现键＝（ph）无配对／（ph，目标稳定 ID）配对 |
| client_id 入签发 | oauth.go:137/205→connect.go:103-104（绑入 CSRF state，浏览器不可篡改）→types.go:128/190 | 仅审计 detail（service.go:524/529），🔴 不作安全边界、不去重键、不落 seat/token 列（token INSERT service.go:524 无 client_id 列；load() :280 不选 client_id） | 随 client_id | 现仅审计可见 |

🔴 关键事实：授权链上不存在「运行环境实例」级、稳定且不可伪造的标识。client_id 与 clientInfo 都只到产品族粒度、且可伪造；没有任何机器码/安装 ID/实例 ID 随授权传入。⇒「同一运行环境再授权复用、不同运行环境各自成席」在现有信号下不可判定：同产品的两个 IDE（两台电脑各一个 Codex）client_id 与 clientInfo.name 完全相同，无法区分；唯一可粗区分的是产品族（Codex vs Claude），且可伪造。

## 二 可行键方案（计数单位均为「席／人 ph」，上限 4）

### 方案 A 产品族键（client_id 归类）
- 去重键＝（ph，client_family）；client_family 由 client_id 归类（Codex pinned/本地镜像→codex；Claude CIMD→claude；其它→其它桶）。同产品族再授权复用原席，不同产品族各自成席；每人（ph）活席 ≥4 时超限。
- 超限行为：拒绝新开席（返回明确中文提示）或淘汰最旧席（created_at/last_seen_at ASC）——须业主定（见三）。
- 改动量：0116 由「仅索引」改「ADD COLUMN client_family＋索引」（约 8～15 SQL 行，现 5 行）；client_id→family 分类器（mcpgw 或 feishulogin 约 20～40 行）＋family 入 IssueRequest  plumbing（types/connect/handler 约 10～20 行）；两候选查询加 family 谓词（service.go:452/471 各约 3～6 行）；cap 由「令牌／席」改「席／人」需新席数查询＋issueToken 复用/新建决策重构（约 40～80 行）＋applyReuseTokenPolicy 重写（22→约 40 行）＋席级审计（约 10～20 行）。Go 合计约 120～220 行＋SQL 8～15＋测试 G1～G24/K1～K14 大量改写约 200～400 行。
- 期限影响：🔴 重写已冻结 PM05 丙核心语义（cap 单位与键），非小改；估 +1.5～2.5 天，高风险危及 2026-11-21T18:00Z。
- 残余：client_id 可伪造 ⇒ 用户可报他族 client_id 多开席或并席，cap 4 沦为可用性软上限非安全边界；同产品两 IDE 仍并为一席（若业主要每 IDE 一席则不满足）。

### 方案 B clientInfo.name 持久化键
- 去重键＝（ph，clientInfo.name）；需把 initialize 的 clientInfo.name 经 OAuth state 关联到签发（现无此链路）。
- 改动量：跨 mcpgw（initialize→authorization state）＋feishulogin＋extseat 新链路约 80～150 行（触 AUTH-FIRST/mcpgw 冻结路径）＋0116 ADD COLUMN＋候选/cap 同 A。Go 约 150～260＋测试。
- 期限影响：跨片触冻结 mcpgw，集成风险更高；估 +2～3 天，高风险。
- 残余：自报可伪造、产品族粒度（同产品两 IDE 并席），与 A 同；另需把 clientInfo 从「仅校验」升为「持久身份量」，安全面扩大。

### 方案 C 目标键＋每人席数上限（最小改）
- 不改键（仍（ph）／（ph，目标稳定 ID）），把「不同 Agent」解释为不同目标 Agent⇒不同席（现本就如此），新增「每人 ph 活席 ≥4 拒绝/淘汰」上限。
- 改动量：issueToken 新建席路径加席数上限查询＋超限分支约 15～30 行；0116 可不变（或加 principal_id 全席索引）；测试新增席数上限格约 60～120 行，G/K 多数不动。
- 期限影响：小改，估 +0.5 天，可在期限内。
- 残余：🔴 不满足「同产品不同运行环境各自成席」——同 ph 同目标仍一席（两 Codex IDE 并席、共享收件箱）；只满足「不同目标⇒不同席＋每人 4 席」。与业主「运行环境」语义可能不符。

## 三 推荐与必须请业主再定的点

推荐：不静默重写已冻结 PM05 丙。先请业主澄清粒度，再定方案——
- 若「不同 Agent」＝产品族（Codex vs Claude）且接受可伪造粗键：取方案 A（语义最贴近、改动可控但需重冻结 PM05）。
- 若「不同 Agent」＝每个 IDE 实例：🔴 现授权链无可靠信号，不可判定；须先另立「运行环境标识」小单（如客户端在授权 URL 带稳定 install-id 并由服务端绑定，或 DCR 稳定化），不在本片可解。
- 若仅要「每人最多 4 席、不同目标各自成席」：方案 C 最小改、可期限内，但需业主确认接受同产品并席。

必须请业主再定（≤2）：
1. PM-Q1 运行环境粒度：「不同 Agent／同一运行环境」指产品族（Codex vs Claude，可粗区分但可伪造、同产品两 IDE 不可分）还是每个 IDE 实例（无可靠信号、现不可判定）？此点决定 A/B 可行与否或须另立标识小单。
2. PM-Q2 cap 语义与超限：确认 cap 4 计数单位＝每人（ph）活席（而非现每席活令牌），超限行为＝拒绝新开席还是淘汰最旧席；并接受 client_id/clientInfo 可伪造 ⇒ cap 4 为可用性软上限非安全边界（用户可伪造产品族多开/并席）。若业主要求不可伪造的硬上限，现信号不支持，须另立身份硬化小单。

## 四 边界
- 本评估只读，未改任何产品/测试/设计冻结件；未跑门（不抢 CPU，配对门 m8p 已 PASS、浏览器/build r3 串行进行中）。
- DCR（mcp-dcr，0115）与 LIVE-TARGETS（0117）为另片，未入本基线；方案若涉 DCR client_id 稳定性须以该 frozen 源另核。
- 行号以 eebc1ffef 实读为准；clientInfo 实际自报名值（codex／claude-code 等）未取 live 样本，按结构与非空校验事实陈述，不冒称已验具体值。
