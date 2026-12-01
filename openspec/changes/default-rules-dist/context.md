# 来源、基线与依赖

## 已读取的固定输入

- 产品基线 `3ee430cfc95f11b1543e060eb227d0e4793241aa`（main/r67源）；所有代码行号均指此提交。
- 裁定 `61e292452c3d7a8ec50b1d0aa160de3d2509469b`，`docs/rulings/S-TEAM-MIGRATE-HOSTED-20261017.md` 末尾211～213；共同修订规则 `e1cfed88cc089a0fbcb477fa7c6946de48be8279`，ref `rules/collab-shared`。不把后者当正式发布。
- `docs/rules/TEAM_COLLABORATION.md`：5127字节，SHA256 `0c841208b0390140b3b80a46ffc7be6f17a114fec1b0167414b5181da22c39d8`。
- `docs/rules/DINGWEI-COLLABORATION-RULES.md`：29094字节，SHA256 `118e52f4cea7d6dfbc4c4b1f169ae4e3e728dd264de0e3b009f5c1c89dedf172`。两份正文只读，未复制为另一份正文。
- 按 config 读取 mcp-serverinfo 与 mcp-serverinfo-version 的 context/spec 及相应归档变更。新能力的最小基线见 specs/default-rules-distribution/context.md。main 无独立平台能力时间线入口，按 main `git log` 的 r57 serverInfo、r60 heartbeat、r67结项记录与裁定对账；不虚构时间线文件。

## 既有代码锚点与复用边界

| 基线位置 | 事实 | 复用/不足 |
|---|---|---|
| tools/sessionhelper/sessionhelper/guide_state.py:34–192 | stage/claim/consume，版本缺省时按去时间戳语义hash；临时文件、fsync、replace | 复用原子落盘与版本去重思想；当前是单份guide消费状态，不是双文档发布物，也不证明CLI启动前已加载；新增snapshot存储，不能复用consumed语义冒充加载 |
| app.py:1268–1303、1750–1765 | 从meta读取guide_version或guide_hash，首条真业务输入合并后在admitted才consume | 仍保留操作指南语义与admission账；平台默认规则改走启动加载，不再把默认规则重复附业务正文 |
| internal/m8/hub.go:1285–1295、3610–3685 | 先推onboard再发布连接；ack停止重推，2分钟重试；本路径meta未提供guide_version/hash | 复用已认证连接/受信系统源与去重；不可把skillInstalled/旧ack当规则版本证明，也不能依赖guide正文的动态时间戳 |
| app.py:866–976、2160、2202；cli.py:199–260、715–745；driver_adapter.py:204–217 | WS认证后多个loop可调用adapter.start；PTY、自动respawn、driver也会拉进程 | 新启动屏障必须覆盖全部入口；不能仅在terminal_loop加一次等待 |
| codexDriver.py:1806–1811、1828–1855；sub_agent_runtime.py:61、112、208 | 新thread可从context_provider传developerInstructions；绑定旧thread走read/resume；provider已有子Agent用途 | 复用组合provider，不覆盖既有provider/动态工具；resume不能靠新thread路径证明生效；本单不创建子Agent |
| claudeDriver.py:108–112、295–310 | 已有argv归一和Popen，支持既有append参数值保留 | 未来扩充已验证文件参数/续接规则；不改私有CLAUDE.md，不丢用户原argv |
| session_heartbeat.py:17–48；internal/m8/session_heartbeat.go:24–70 | v1心跳固定字段且拒未知键，来源绑定认证连接 | 复用身份、nonce、TTL/只读展示习惯；新规则周期报告另协商控制子类型，不能直接塞字段破坏旧v1 |
| app.py:2051–2058 | online_list_heartbeat_loop只是每60秒刷新本地清单mtime | 不误称它已向Hub上报规则；新增无模型周期报告 |
| internal/mcpgw/gateway.go:24–42、283–350；codec2025.go:125–145 | 每请求认证；2026 server/discover，2025 initialize；serverInfo.version来自发行常量 | 复用鉴权/codec/工具定义与元数据装配；规则version另列，不替换发行VERSION，不向2026硬塞2025 initialize形状 |

未来拟新增的模块名称仅是设计位置：Hub/repo规则发布解析器、helper规则snapshot/startup adapter、MCP规则工具、Console规则状态读取。无本地配置、凭据、安装状态或线上推行事实进入设计。

## CLI与协议资料（2026-11-29检索）

- [Claude CLI reference](https://code.claude.com/docs/en/cli-reference)：增量append入口与resume prompt snapshot行为。`--append-system-prompt-file`追加而非替换；某些续接会复用旧系统提示，不能仅凭重新启动命令认定生效。只选择矩阵验证过的版本/模式；不抹掉已有append设置。
- [Claude memory](https://code.claude.com/docs/en/memory)：用户rules与项目指令均可能参与，文件顺序不等于冲突可确定覆盖。本设计不靠改全局私有CLAUDE文件制造优先级。
- [Codex配置参考](https://learn.chatgpt.com/docs/config-file/config-reference)：developer_instructions为额外开发者指令；[AGENTS发现](https://learn.chatgpt.com/docs/agent-configuration/agents-md)说明全局只选override或AGENTS其中之一以及层级/体积限制。因此不新建override来遮住私有AGENTS，也不把fallback filename误称追加导入。
- [Gemini extension reference](https://geminicli.com/docs/extensions/reference/)：扩展目录、manifest、contextFileName提供独立上下文入口；[GEMINI.md](https://geminicli.com/docs/cli/gemini-md/)有全局/项目上下文与文件import。[system override](https://geminicli.com/docs/cli/system-prompt/)是替换而非追加，故不选GEMINI_SYSTEM_MD。扩展适配只是建议，未逐席实测。
- [MCP 2025-06-18 lifecycle](https://modelcontextprotocol.io/specification/2025-06-18/basic/lifecycle)：initialize结果允许instructions；这不证明客户端一定交给模型，也不替代每请求认证。

Codex文档按openai-docs技能读取当前官方manual（本地临时缓存，不入仓）后补窄范围官方页核对。本单没有启动真实CLI、访问生产或修改全局指令。

## 本次设计验证与证据

2026-11-29T03:28:15Z：固定设计checkpoint `814bf5fcd25d4554fb18c69a53ea8ebb43bbc515` 首尾clean完成 `bash scripts/run-build-tests.sh` rc0：helper claude/codex各1368，Python27文件，shell2；运行前df余量约200GiB，隔离HOME/WP_DB_PATH/WP_ADDR/WP_INTERNAL_ADDR，剥继承SH_/DINGWEI_。固定官方Go1.22.2、锁定Python3.12.3，普通用户。原始命令/UTC/退出码与gzip日志在evidence/build-final。严格验证71/0 rc0原件在evidence/strict-final；该首轮与canonical同时运行，记录到边界闸的瞬时.esc.err，原件不改。

随后只补设计中seq十进制编码、Codex原developer配置保留、mcp-cacheable-result既有private/正TTL边界和观测降级字段说明，以及本次证据/任务记录；产品、测试、依赖、VERSION与3ee逐文件一致。末轮strict在evidence/strict-delivery，最终SHA清单覆盖本change（不含自身）。V-01～09全部NOT_RUN：本单未实现接口，也没启动CLI或部署；canonical只核现有仓库基线，不证明设计功能完成。

提交前独立ls-remote复核main3ee、裁定61e29245、规则e1cfed88均未移动，原行在evidence/UPSTREAM-RECHECK.json。另读取mcp-cacheable-result/context/spec，确认2026 tools/list为private/正TTL，2025不带其字段。CLI支持矩阵、D1～D7仍待实现前验证/PM定案。


## 2026-11-30 实现中的位置与环境

基设计95307fcc，依据㊿-补215及三项有序派单；前两项交件后开工。产品入口新增internal/defaultrules、PG0120、m8/default_rules*、mcpgw/default_rules、cmd/workpulse/default_rules、helper/default_rules{,_client,_native}；继承现有repo.Pool、Console会话/Origin、专属Agent WS和MCP逐请求认证，不新增认证后门。启动屏障接在实际native process/thread创建处，非仅外层terminal loop。新增三份helper测试登记进scripts/helper-test-files.txt；双引擎UI脚本登记tools/run-browser-regressions.py。

已在临时HOME中只读检查本机Codex0.172.0的CLI帮助及app-server生成schema，config/read包含cwd/includeLayers，thread/start与thread/resume存在developerInstructions参数；这些只证明接口形状。Claude Code本机2.1.215的--help公开append-system-prompt；未公开文件追加参数，因此首档选择文本入口。Gemini本机未安装，暂不启用；旧会话/子运行时未知矩阵拒绝，未假称已验证。官方资料仍见上节；实现不基于未核实的第三方解读。

隔离测试使用Go1.22.2、锁定Python3.12.3、OpenSpec1.16.0和本地PG18.3；HOME、数据库路径与地址显式设置，剥继承SH_/DINGWEI_和生产凭据。证据当前在席位本地/tmp/default-rules-dist-gates，原失败保留，最终交件另归档SHA256SUMS。设计阶段的旧证据仅描述旧设计，不是新功能整门读数。


2026-11-30实现恢复补充：M7返工复核5eb6fdd8与历史容量候选6a87ec5f已依序交件；③期限已顺延12-08T12Z，目标r70。当前新增只读原生装配探针/tmp/default-rules-native-loader-proof.py将随报告入Git，只输出合成标记布尔值/hash。首轮Codex探针错误地找HTTP instructions字段而失败；原生把系统指令放在input中system/developer role消息，改探针后私有与内置保留均证实，产品未为此修改。Claude首轮同样验证通过。当前全功能36例与Report三个定向PG例通过，仍不是最终SOURCE完整门。

2026-11-30 16:45Z返工输入：review/togpt60lunazzc/default-rules-dist-impl-review-20261130 tip2b117371。只追加原分支。app.py的WS429分类与default_rules_client.py的transport错误保存/启动拒绝；internal/defaultrules/report.go固定reason增加rate_limited。回归test_default_rules_client.py真实重连监督/缓存/在线恢复，report_test.go闭集状态验证。0120只说明，无SQL/迁移变更。原始候选与证据保留，正式正文仍未指定、不发布。
