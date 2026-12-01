# S-HELPER-CTRL-CMDS 候选报告

目标 r70；不部署、不推 main、不修改 VERSION。源码 SOURCE 23c8998c4f683b1c3addf654daf8bb8cb830908a，tree c5fa33aa6e959c1a6e7708e64f7803b3b3ff52dd，基 main edb83a8345e4599caf938b65c36b38e453fdd9fd。候选结论交 togpt60 独立复核，本席不自验收。

## 实测与失败定位
先测再实现：真实 Claude Code 2.1.215，原生 stream-json；本地合成 provider、临时 HOME/IPC/DB/cwd，剥继承身份与认证环境；真实 SessionHelper 类和 DriverAdapter，合成 websocket 接收端。另有真 Hub WS 来源伪造与飞书 Dispatch 路由测试。没有把类级 helper 探针称作在线实例全链路验收。

短历史下 /compact 返回 result/success、num_turns=0、Not enough messages to compact；不声明压缩成功。八轮合成对话后出现 system/compact_boundary，再有字符串正文的 user 摘要，以及 isReplay=true 的 local-command-stdout Compacted，最后 result/success。此 isReplay 是命令输出，不是 /compact 输入原文回显。/clear 出现 conversation_reset 和 result/success；/usage、/cost 返回原生费用/Token 摘要，以 result/success 结束，无命令输入回显。provider 数字全是夹具，不代表实际账户额度或账单。

原 helper 处理 /compact 摘要时，在 claudeDriver.py 对字符串逐字符调用 c.get，读线程 AttributeError；实际 CLI 已输出 result，但 helper 收不到完成，达到本探针显式设为 4 秒的 admission_timeout。修后处理字符串帧，控制不等 isReplay；固定 SOURCE 的四条均收到原生结果，/compact 保留 boundary 证据。普通消息原有 admission 证据不放宽。

今天业主 Console 那次「无法投递」的现网定因仍 UNKNOWN：缺目标/UTC/request 与日志关联。本席已向组长申请只读证据，请转 prodops；请求已 Hub 持久入队。上述是本地机制复现，不替代现网因果。

## 范围与边界
trim 后精确白名单；带参数或上下文仍是普通正文。Hub 依据保留的入站认证标记及实际平台身份，只允许目标 owner 的 Console 或飞书机器人应用＋open_id；普通 Agent、外部 MCP、跨 owner 联系人不获得控制权。Hub 最终路由删除并重建 helper_control_v1 证明，helper 核目标绑定。专用凭据使用握手 X-DW-Agent-ID，不使用 enrolled 占位 key。未协商 helper_control_v1 的旧 helper 明确拒绝。

Claude 原始命令进入本席 FIFO，等待前轮终结；跳过指南与飞书回发地址正文包装。控制使用 helper_control 信封与独立结果，不冒充普通模型投递/模型轮次 ACK。SQLite 写前意图日志阻止重启后自动重放未知控制。结果回 Console session_event，飞书走现有 reply_target，断线时内存中未完成发送项保留待后续连接处理。

Codex 接现有 compact()／thread/compact/start，明确回报“已受理”，不宣称压缩已完成；其他三项不支持。OpenCode 本轮不接：现文件仅声明 API 说明，没有可复用 compact 方法，明确不支持。Claude usage 不可用时汇总当前 helper 管道驱动实例创建以来实际 result 用量，展示统计起点，非账户额度；驱动重建后重新计数，不伪称整个账号或整个历史会话。

## 验证
定向 helper 17 例；Hub 4 例；完整构建、m8 整包 PG strict 与 strict 以最终 evidence 读数为准。
12 把有效撤修：来源、精确白名单、原生完成、压缩字符串帧、串行屏障、用量累加、Codex 不支持分支、飞书回原渠道、Hub owner 校验、结果时间戳、原生失败原因与未提交去重释放，均业务断言红。字符串帧第一版只撤外层类型判断，内层仍能挡住，rc0 不计有效刀；两层都撤后红，原记录保留。

## 后续
复核方独立复跑，现网失败关联另补；前两单若有返工仍先处理。没有部署、换包、重启在线 helper 或改 main。

## 最终门读数

| 门 | 结果 |
|---|---|
| run-build-tests | rc0；Claude/Codex 各 1385 例（主套件 1373＋监督器 12），101 个清单文件；全部追加 Python/Shell 门完成 |
| m8 整包 PG strict | rc0；1 包；顶层 {'PASS': 1073, 'SKIP': 11}；叶子用例 {'PASS': 1694, 'SKIP': 29}；所有结果节点 {'PASS': 1855, 'SKIP': 29}，这三种口径不相加 |
| OpenSpec strict | 74 passed／0 failed |
| 真实管道 | 四条原生命令＋真实 helper 路径均 rc0，原始 stdin/stdout 帧见 evidence |
| 撤修 | 最终 SOURCE 12/12 有效刀红在业务断言；另有首版无效刀 rc0，未计数 |

SKIP 用例名与原因逐条见 evidence/SKIPS.json。m8 可选的真实 CLI/Hub crash-window 验收因未设置 DW_ACK_V2_E2E_PYTHON 而 SKIP；不把它计成通过。此次真实 Claude 控制命令证据来自独立隔离探针，而不是这些被跳过的通用验收格。

## 失败与修正留痕

- a921c320：完整门发现新增绑定对无 adapter 的旧夹具不兼容，以及新测试未接统一 HomeIsolation；m8 一格真实 helper 握手亦失败。原日志保留。
- 2631b838：两 helper profile 各 1384 例 rc0，m8 整包 rc0；总门随后红于构建入口仍钉 100 个测试文件，实际为 101。现更新钉值，逐文件撤除检查保留。
- 收尾新增红绿：控制结果时间戳缺失、原生失败原因退化、能力拒绝后去重占用未释放；在旧 SOURCE 上先红，23c8998c 修后绿，并加进最终 12 刀。
- 23c8998c：上述最终所有门在同一干净 SOURCE 上运行，精确起止 UTC 见 evidence/SUMMARY.json。

## 复跑与证据

原始 .log/.jsonl 仅无损 gzip（mtime=0）；evidence/ORIGINALS.json 列出解压后原始字节 SHA256 与长度，SHA256SUMS 校验归档文件。12 刀矩阵见 evidence/MUTATIONS-VALID.json，复跑脚本 evidence/replay-mutations.py 要求独立、干净且 HEAD 恰为 SOURCE 的 worktree；逐刀恢复文件，不改主候选。设计一页见 openspec/changes/helper-control-commands/design.md。

限制：Codex 此回执只证明既有 compact RPC 被受理；OpenCode 本轮不接；控制结果的断线待发送项在内存保留，进程崩溃后的自动结果补发未实现，SQLite 意图日志仍防止未知控制自动重放。现网当次故障仍待日志关联，不宣称已关闭。
