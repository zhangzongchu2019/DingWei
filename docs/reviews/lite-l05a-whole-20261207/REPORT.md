# L05a 独立输入安全内核整片交审

实施分支 `coder56solzzc/lite-helper-impl-20261204`。本轮门的产品 SOURCE 为 `e10a7dbbfb1ff52b021a06af5cf18084efa4c742`，包含已核 L05b 只读框架；L05a 产品 `lite_terminal.py`、其41项测试及原 `cli.py`／`injection_safety.py`／`app.py`／`launch.py` 与 raw-A SOURCE `d1b45325ced511132447e5c83dff33cf4fad7e79` 逐字节一致，见 `evidence/SOURCE-IDENTITY.json`。本轮仅补整片交审材料、覆盖矩阵及规格交接记录，未改产品、测试库存或运行接线。

范围依据已核 `docs/implementation/ext-helper-lite/L05-INDEPENDENT-PLAN.md`：L05a 是使用假CLI与本地夹具、复用原协调器和物理锁的独立输入安全内核。T01～T06、8条Requirement、15个Scenario整体交k31独立复核；作者只报告实施与自测，不自验收。原raw-A检查点曾独立PASS（togpt60 `8de08d95`，被审tip `1b267b16`），本轮仍请求整片复核，未将T06局部PASS冒称整片已验收。

## 交件延误

原期限2026-12-07T18:50Z。19:0x催问时本地工作树clean、无未推提交、远端仍为 `1af39b5539097d6848eb711ccbcc2c1cfde299e9`，整片收口未推进且未及时补报。已通过send.py回报实际进度和20:30Z补交时刻（request_id `a18eff470bec467695746c0dccc63a63`，local_queued）。本轮从该已推干净树追加，不改写既有证据或期限记录。

## 完成范围

- 绑定与世代：显式boot-ready、真实同一协调器/锁、首活动快照；同锁轮换，外部协调器轮换使旧绑定失效，旧epoch输入零迁移。
- 有界账本：正整数连续seq、不可变摘要、CAS一次声明；声明后未知先于物理写，连续applied不跨未知/未应用；淘汰旧seq不重写Enter。
- 共享原屏障：原CLIAdapter.inject_text与人工输入串行；探测后重验epoch/current、保留模态/草稿门；固定错误码不泄漏原文或异常。
- 本地控制：epoch/control_seq去重与gap关断，复用原grant/abort/view_state和有界事件，未将None离线兼容当授权。
- raw默认关，显式开启仍过全部绑定与原屏障；raw/DOM模式纳入正文摘要。4KiB首键2秒硬截止不续期，原5秒prepare和物理写阻塞不妨碍独立超时结算。
- 裁定A：未声明写的逐原epoch/seq退回“未应用”；进入物理写而未确认的报“未知”。晚成功不覆盖未知，超时不自动重放（含Enter）。固定DTO三结果和文案，未知不提示重发。
- 结果槽在接纳前预留、未确认结果不淘汰；满则拒新键，断线保留原结果，人工恢复只接新seq，未知须先查看终端并新绑定。明确超时处理不泵写，未超时finish/轮询flush为未来驱动职责。

精确场景、测试ID及冻结设计映射见 `COVERAGE.md`／`COVERAGE.json`。

## 门

官方Go1.22.2、锁定Python3.12.3 venv、白名单环境、普通uid1001、GOMAXPROCS=2。完整run-build-tests原生rc0，起止 `2026-12-07T19:08:02.335907+00:00`～`2026-12-07T19:20:16.281014+00:00`；claude/codex各1581（1569＋12），全部115文件，41项内核各在全门执行一次，共82次；随后27个Python入口与2个shell入口完成，BUILD_TESTS_OK实存。定向每profile46/46（41现有＋原raw公开探针2＋本轮公开探针3），OpenSpec strict原生rc0（95通过、0失败，见原文）。

## 撤修

本轮十九次撤修均原生rc1并命中预期AssertionError；恢复源码后46/46、rc0、status空。可移植脚本用锁定venv另跑十九刀及恢复46项，rc0。七项被动内核刀与九项raw-A刀整体在当前SOURCE重定位；其中两项账本刀重合，19次撤修并非19种互异机制。另三刀针对raw缺省开关、未知结果可重发误导、满槽接纳。每刀须原生rc1且红在预定AssertionError；解释器/刀位错误不算业务红。


| 刀 | 具名断言 |
| --- | --- |
| base-claim-once | `L05_UNKNOWN_ENTER_NO_REPLAY` |
| base-claim-hash | `L05_SEQ_BODY_IMMUTABLE` |
| base-first-snapshot | `L05_UNKNOWN_ACTIVITY_NOT_FAST_PERMISSION` |
| base-control-gap | `L05_CONTROL_GAP_NO_FAST_GUESS` |
| base-rotation-lock | `L05_WRITER_ROTATION_USES_PHYSICAL_LOCK` |
| base-post-probe-current | `L05_NEW_DELIVERY_DURING_PROBE_DEFERRED` |
| base-coordinator-epoch | `L05_EXTERNAL_RECONNECT_OLD_INPUT_ZERO_BYTES` |
| raw-deadline-3s | `L05_RAW_HARD_2S_EACH_SEQ_RETURNED` |
| raw-expired-replay | `L05_RAW_EXPIRED_ENTER_NEVER_REPLAYED` |
| raw-unknown-to-unapplied | `L05_RAW_STARTED_TIMEOUT_IS_UNKNOWN` |
| raw-late-success-overwrites | `L05_RAW_LATE_SUCCESS_CANNOT_REWRITE_UNKNOWN` |
| raw-buffer-8k | `L05_RAW_MAX_4096_BYTES` |
| raw-claim-replay | `L05_UNKNOWN_ENTER_NO_REPLAY` |
| raw-claim-hash | `L05_SEQ_BODY_IMMUTABLE` |
| raw-no-independent-timer | `L05_RAW_TIMER_EXPIRES_WITHOUT_POLL` |
| raw-mode-crossing | `L05_RAW_MODE_CHANGE_NOT_AUTHORITY` |
| raw-default-on | `L05_WHOLE_RAW_DEFAULT_DISABLED` |
| unknown-offers-resend | `L05_WHOLE_UNKNOWN_NO_RESEND` |
| unbounded-result-slots | `L05_WHOLE_UNACKED_RESULTS_BOUND_ADMISSION` |

## 原红与复现边界

历史被动内核和raw-A原红均留在各自原证据目录，不改写。本轮旧撤修脚本对first-snapshot的唯一片段假设失效（当前raw分支有三个同文门），初轮中止，未计业务红；重定位片段并预核数量后重跑。补充默认开关探针初版借旧fixture显式传raw=False，不能杀死“构造器默认开启”变异，rc0原样保留；修探针为直接省略构造器raw参数后再跑，未改产品或放宽业务断言。

可移植脚本首次未指定venv，系统Python缺pexpect，基线ImportError原样归档，未算业务红；显式指定已有锁定venv后十九刀及恢复全绿，未安装任何包。最终公开探针版本另在两个profile各46项重跑，避免借用修探针前读数。

## NOT_RUN／BLOCKED

- 实际C1传输/帧源、输入反向轮询、真实CLI/WAN、首次注入原scope现核继续BLOCKED L04/P2f；boot_ready仅本地装配参数，不是生产授权接口。本地结果DTO及假写者不等同真实C1/View闭环。
- L05c/完整C1未完成、未估造解除时刻；L05b已核只读框架不构成输入接线。
- 本轮无Go/SQL/迁移变化，PG strict整包、Go race专项、浏览器专项NOT_RUN；helper依赖与原协调器/CLI测试由本轮完整双profile构建门覆盖。没有把未运行门写成通过。
- 未并main、未部署、未改scope/token/OAuth、未装系统包。开关和路由遵从已核条件注册检查点，真实运行默认状态未动。

交件前新SSH克隆严格核所有清单与Git实存，再核远端tip；只清本件scratch，保留原证据与共享缓存。SOURCE..交件tip的产品路径零差由VERIFY --git-head校验；允许的文书路径显式列出，不使用“所有非产品文件”宽泛豁免。

## 新克隆实证

首个整片证据tip `dbe6e29b613d92e4bd5537849bb416dc6f095d40` 的全新SSH稀疏克隆：VERIFY --git-head原生rc0（253件）、严格sha256sum -c原生rc0（254项），工作树clean，SOURCE..tip产品零差，六文件字节身份一致。原文见evidence/FRESH-FIRST.json及first-*.log.gz；本追加仅归档该实证并重封清单。最终tip另做全新SSH克隆严格核，通过后才发送交件消息。
