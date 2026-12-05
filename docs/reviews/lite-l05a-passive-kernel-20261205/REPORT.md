# L05a 被动输入内核局部检查点（非整片验收）

SOURCE `366910b3e16e3b881b8ed8c0a8171f2dc2d447df`；分支 `coder56solzzc/lite-helper-impl-20261204`；父为已交路由检查点 `1f0f9be3b9433e78852f841bdcb96b54ac9580be`。main c3423c47 已在实施分支祖先链，不改写历史。仅交局部实现与自测证据，整片 L05a 尚未完成、待独立复核，不报整片 PASS。

## 已实现范围

新增 `tools/sessionhelper/sessionhelper/lite_terminal.py`、其25项测试和helper inventory登记，另将deploy入口合同固定文件数114更新115；规格增量 `ext-helper-lite-l05a`。没有任何运行入口导入新库，没有新增HTTP/WS/CLI启动、scope、OAuth或令牌行为。原投递的CLIAdapter.inject_text、原InjectionCoordinator及原物理写锁实现逐字未改。`SCOPE.json`列出这些原文件在父与SOURCE的同一blob，以及无运行入口import的查询原文。

- 被动装配必须明确boot_ready、绑定原协调器和原写锁。断线先失效；轮换写者等待同一物理锁。初始活动未知保守等待首个快照；None离线兼容不成为C1授权。
- 有界摘要账本只存哈希/状态；同epoch连续seq、正文不可变，物理写前CAS为unknown；不确定写不重放Enter、不跨越未确认游标，已应用历史才可淘汰。连续seq和32KiB接收上限只是保守本地模型，尚未定为生产线协议。
- 人工输入在真实共享写锁内用既有探测，探测后复核连接/epoch/在办事务；与实际原inject_text串行。原prepare/grant/finish、modal/draft、迟到active仍由原协调器执行。
- 本地control_seq去重，当前epoch；完整快照允许跃进，非快照缺口关闭绑定。导出原有安全事件，不实施C1网络通道。
- 回执不回显输入正文或异常；raw默认关，显式打开仍为raw_policy_pending且写入0字节。

## 阻塞与明确未完成

raw-key持有上限2s与注入事务最长5s之间，已持有但尚未写的键到期如何处置，等待组长问题 `7a19c18f45194135969f557695f239d5` 的裁定。不实现超时分支、不延长2s、不自动重放Enter；T-06未勾选。L05a期限仍12-07T18Z，L05b期限12-09T18Z。

L05c、完整C1、生产权限装配、真实CLI/WAN、首次注入原scope/规则授权全部BLOCKED L04/P2f；本库的boot_ready不是授权接口，更不复用重复ACK副作用。纯假物理写者不能替代真实终端验收。没有系统包变更、部署或main合并。

## 门读数

交件SOURCE完整 `run-build-tests` 原生rc0（23:27:33～23:38:58Z）：claude/codex各1,565项（1,553＋12），inventory 115文件；Python 27项、shell 2项均完成。新增25项在两profile各执行一次，共50次；FINAL-SUMMARY.json逐名核数。计数、末尾BUILD_TESTS_OK与原生返回码三者同时核对，未据外层wrapper退出码判绿。

交件SOURCE恢复定向：25 PASS、rc0。首个预冻结定向因PYTHONPATH缺失，ImportError rc1，未执行业务断言，原文完整保留；补齐路径后20项rc0，再补并发/轮换/在办事务用例23项rc0。前两类RUN以父HEAD和dirty状态明确标注，不能冒充干净SOURCE。

OpenSpec strict：交件SOURCE rc0，94/94。

审查阶段发现原协调器外部connect轮换epoch后旧绑定仍在线，原探针22ab源码具名红rc1；f69补epoch一致性检查与两负例。首轮22ab总门rc1：两profile各1563本身rc0，最后deploy入口合同115!=114红。中间f69总门因同一个待修计数问题主动停止，原生rc143，未完成，不算红转绿或最终门。366源码仅新增同步入口合同/规格排序与交接，最终门另行完整执行。所有原文保留。

七刀各native rc1且均AssertionError命中具名业务断言（无编译/导入/设置错误计数）：

| 撤掉保护 | 具名断言 |
|---|---|
| 原协调器外部轮换epoch禁写 | L05_EXTERNAL_RECONNECT_OLD_INPUT_ZERO_BYTES |
| 同seq只声明一次 | L05_UNKNOWN_ENTER_NO_REPLAY |
| 声明时正文哈希 | L05_SEQ_BODY_IMMUTABLE |
| 首个活动快照前禁写 | L05_UNKNOWN_ACTIVITY_NOT_FAST_PERMISSION |
| 非快照控制序号缺口失联 | L05_CONTROL_GAP_NO_FAST_GUESS |
| 轮换写者持真实物理锁 | L05_WRITER_ROTATION_USES_PHYSICAL_LOCK |
| 探测后在办事务复核 | L05_NEW_DELIVERY_DURING_PROBE_DEFERRED |

全部恢复后SOURCE定向25 PASS、rc0，独立mutation工作树status空。可移植REPRO-MUTATIONS.py另外实跑rc0，同样七刀业务红、恢复25项绿；其独立日志位于evidence/portable-repro，不复用历史结果冒充实跑。原错误/具名红均保留，未改写为绿。

## NOT_RUN

- PG strict/Go包：本增量无Go、SQL、迁移或数据库路径变化，且被动库无运行入口，故未重复；相关helper/协调器/CLI测试由完整双profile inventory门覆盖。
- 浏览器/帧源/只读View/真实C1：本增量无UI或路由修改，属后续L05b或L04/P2f组合门。本报告不复用路由片浏览器结果冒充本片读数。
- raw-key持有/超时用例：等待上列裁定，当前仅证明缺省与显式开启都不写。

## 证据与复核

`COMMANDS.md` 给复跑入口；每次大门之前的df原文随RUN归档。原始日志以.gz保存，MANIFEST同时记录压缩件与解压原文SHA。`VERIFY.py --git-head` 核所有清单文件均确实入Git，SHA256SUMS另核，SOURCE至交件tip仅文档/任务进度变化。最终须独立全新克隆复核这两门，避免*.log忽略导致再漏件。

远端首个证据tip `cc34e9cb412ae3aa0c682494a6260c7318ae30aa` 已经独立新SSH稀疏克隆：VERIFY --git-head rc0（133件、Git树逐件核），sha256sum --strict -c rc0（134项），SOURCE至tip零产品差，检出status空。原文与坐标FRESH-FIRST.json已补入；最终追加tip仍须再独立克隆核验后才报。
