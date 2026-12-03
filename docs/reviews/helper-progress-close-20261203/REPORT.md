# S-HELPER-PROGRESS-CLOSE＋P2bc 候选（不作自验收）

## 坐标

私有仓 ssh://git@git.code.tencent.com/wego-ai/dingwei.git；分支 coder56solzzc/delivery-backlog-p2bc-20261203；产品 SOURCE `51ef4c525a9d8711bd957e126e80a0a4eab23271`，tree `7cec88f1eb97f21cc5a3e6c0e5009ed3ca75251f`。包含 main1d5941bc 与冻结P2a70a8baf4；该分支未并r71，不动r71冻结。SOURCE之后仅允许docs／openspec证据追加，无main／部署／版本位／迁移变动。本件是P2b/P2c＋组长000d05f9、1b2e7756扩围，旧785检查点不充作本件完成。

## 行为

1. main1d的两条driver提前返回与app/lifecycle未知写入缺口均仍存在。原始核查evidence/MAIN-AUDIT.json；先行4个方法基线7项业务红，原始rc1保留。所有真实unknown写入在原事务成功后收口观察；telemetry失败不回滚ACK、不产生新的ACK。原生完成提前返回只收口progress，保留原有原生时间与证据判断。
2. inbox_progress与P2a receiver_local_pending共用只读SQL投影。真正未交付模型的阶段才计入待注入；admission_unknown与缺证据的admitted单列结果不明；原生有admitted＋processed时间及原始outcome者是terminal。legacy processed不当作原生完成，仅明确活排队观察仍待交付；仅遗留disk_received不推断仍在排队。
3. 旧库存量dispatching＋真实unknown升级后pending0、单列unknown；测试保存并比对全部原inbox/ACK行、claim无新件，不重放、不重发、不bump代际。原生完成且漏观察者只修显示。
4. Hub只收当前认证连接与已授权读取的历史页中相同delivery_id的canonical turn_completed，最多4096 ID，失去连接不跨席继承。历史hook按owner＋session＋稳定AgentID匹配，不新扫描历史库，不在查单/租约增加I/O。完成事实不写回持久inbox/ACK，不改r52 unknown；归档与完成按ID并集扣减，重复完成不双扣。仅text或别席/旧连接事件不产生事实。
5. 保留旧X-DW-Inbox-Progress=inbox-progress/v1，新增X-DW-Inbox-Projection=inbox-projection/v1才令新helper发送schema v2，控制信封类型仍inbox_progress_v1。v1仍接收，不对混有历史非计数unknown的旧明细冒然扣减；新helper遇旧Hub回退v1，旧helper忽略新header。v2明细unknown属于当前计数闭集，256条截断无法闭合时返回状态未知，不伪造精确数。当前样本最多256引用固定保留，其余事实按4096硬上限淘汰；4100后续完成事件的探针保持已完成ID不反弹。连接更替后须由新的获权历史页再观察；不因不明数触发任何重发。
6. View改为「结果不明 N 条」。projection_seq只是显示观察版本，不是ACK代际；同采样仅更高投影可刷新，重复/旧代/旧席拒绝，不延长原deadline，临时unknown清空record后仍保留last的期限上限。沿用5秒只读轮询，不加业务POST。1280桌面可见；390窄屏沿用原CSS隐藏状态栏，测试附着/内容及原布局，不冒称窄屏可见。
7. P2b/P2c的持久传输、临时授权错误延后、队列满背压、旧dead不复活、unknown不重放等行为保持，详见原检查点历史报告与本SOURCE重跑14刀。P2d/e/f不在本件；OBS-P2A-BASELINE-CLI-WINDOW仍单列旧短租约物理重投窗口，不顺手修改。

## 同SOURCE门

官方Go1.22.2／锁定Python3.12.3；独立HOME／WP／短TMPDIR，剥继承SH_*／DINGWEI_*与所有现网凭据。临时PG strict，未接现网。所有required gate源均为上述SOURCE、首尾干净，原命令、df、计时与raw在evidence/gates。完整run-build-tests rc0；helper双profile `[{"actual": 1504, "actual_SH_DRIVER": "claude", "expected": 1504, "files": 109, "groups": [1492, 12], "profile": "claude", "rc": 0}, {"actual": 1504, "actual_SH_DRIVER": "codex", "expected": 1504, "files": 109, "groups": [1492, 12], "profile": "codex", "rc": 0}]`。OpenSpec all strict90/0。

| 包 | 顶层PASS | 含子用例PASS | SKIP | FAIL |
| --- | ---: | ---: | ---: | ---: |
| m8 | 1133 | 1955 | 24 | 0 |
| store | 475 | 756 | 5 | 0 |
| workpulse | 199 | 326 | 8 | 0 |

SKIP逐项原文见SKIPS.md，不折算PASS。相关真实浏览器：Console backlog两引擎各10，renderer状态31，inbox状态两引擎各28（含桌面/窄屏与期限）。receipt-*五份是在canonical完成后同一干净SOURCE重新运行，避免临时测试输出影响干净树证明。相关布局守卫保持原断言，未删测试或改期望回避1778的真失败。没有声称全量浏览器runner通过或生产验收通过。

## 撤修

独立私有工作树同一SOURCE串行单文件撤修、逐刀恢复；HPC9／9＋P2bc14／14业务红，非编译/依赖红。两条提前返回各独立；新增deadline刀钉住unknown响应后不得续期。每刀INPUT.diff与原始命令/退出码均保留。

| 刀 | 业务断言 | 结果 |
| --- | --- | --- |
| final5-hpc-active-pin | HPC_ACTIVE_COMPLETION_MUST_NOT_REAPPEAR_AFTER_CACHE_FLOOD | rc1，业务红 |
| final5-hpc-deadline | HPC_PROJECTION_AFTER_UNKNOWN_MUST_NOT_RENEW_ORIGINAL_DEADLINE | rc1，业务红 |
| final5-hpc-unknown-early | HPC_UNKNOWN_EARLY_RETURN_MUST_CLOSE_PROGRESS | rc1，业务红 |
| final5-hpc-native-early | HPC_NATIVE_EARLY_RETURN_MUST_CLOSE_PROGRESS | rc1，业务红 |
| final5-hpc-shared-projection | HPC_OLD_UNKNOWN_NOT_PENDING | rc1，业务红 |
| final5-hpc-live-hook | HPC_SAME_ID_COMPLETION_ONCE | rc1，业务红 |
| final5-hpc-cohort | HPC_TRUNCATED_COHORT_NO_GUESSED_COUNT | rc1，业务红 |
| final5-hpc-view-projection | AssertionError | rc1，业务红 |
| final5-hpc-old-hub | HPC_OLD_HUB_MUST_NOT_RECEIVE_NEW_SCHEMA | rc1，业务红 |
| ttl | DBP_TRANSPORT_TTL_MUST_NOT_TERMINATE | rc1，业务红 |
| sweep | DBP_SWEEP | rc1，业务红 |
| retry-cap | DBP_RETRY_BUDGET_MUST_NOT_TERMINATE | rc1，业务红 |
| queue-full | DBP_PRESSURE_NOT_TERMINAL | rc1，业务红 |
| custody-receipt | DBP_ | rc1，业务红 |
| custody-temp | DBP_TRANSIENT_LOOKUP_NOT_TERMINAL | rc1，业务红 |
| custody-binding | DBP_CUSTODY_NO_NAME_RETARGET | rc1，业务红 |
| sticky-temp | DBP_STICKY_TEMPORARY_NOT_REVOKED | rc1，业务红 |
| owned-no-replay | DBP_ | rc1，业务红 |
| old-dead | DBP_ | rc1，业务红 |
| legacy-no-replay | DBP_LEGACY_UNKNOWN_NOT_RETRYABLE | rc1，业务红 |
| legacy-retry-hold | DBP_LEGACY_UNKNOWN_NO_AUTOREPLAY | rc1，业务红 |
| legacy-busy-hold | DBP_LEGACY_UNKNOWN_NO_AUTOREPLAY | rc1，业务红 |
| legacy-native-boundary | DBP_LEGACY_CANNOT_ERASE_NATIVE_RECEIPT | rc1，业务红 |

## 真失败、未冒充绿与发布前置

- 初版helper100个定向用例中1红，发现legacy processed仅遗留disk_received误入pending；修后100/100，随后真实publisher协商新增用例亦由完整双profile重跑。
- 浏览器旧探针要求窄屏状态栏可见而超时，未改产品CSS，改为分别断言原布局。初版无限等待由本席停止自己的隔离进程，并保留STOP-REASON；之后加独立60秒watchdog。
- f38新鲜度反例实证原deadline9000→9500，业务红；6cf保持9000，绿。f38的canonical与PG整门主动停止分别rc143／-15，不算PASS，SUPERSEDED原文保留。6cf的一轮门在组长批准审计扩展后亦主动停止（rc143／-15）；dedf的有界缓存反例又实证4100事件后当前已完成ID反弹为不明，保留该红并在1778固定当前样本引用；dedf未完成整门主动停止保留rc143／-15，1778完整canonical随后真实rc1（两个profile各1504，唯一test_no_definitions_after_main_guard红：我新增协商测试类放在unittest.main后）。f447仅将原入口移至全部定义之后，102定向含原守卫绿；1778未完PG停止保留-15。f447双profile各1504已全部绿、PG三包亦rc0，但完整canonical后段View旧回归仍期望旧文案而rc1；51ef只同步view-service/test_inbox_lag_resource.py一条期望为需求指定「结果不明」，定向8/8，非docs/spec全源检索确认无旧串遗漏。最后在51ef重新完整跑required门，未把此前未完成或失败结果当PASS。
- canonical夹具短暂生成又清理根目录.esc.err，首批浏览器本体rc0但外层clean-tree断言rc1；两层退出含义分别记录，不将wrapper1换算0。随后待canonical结束重跑五份receipt绿。
- 额外internal/version.TestExternalHelperPathsAndLockRemainBounded初测rc1，三个本单路径不在旧清单，原红保留。组长d90a8c36明确批准在本分支做孤立审计；dedfbd85只加inbox_lifecycle.py、inbox_progress.py、tests/test_inbox_progress.py三路径，旁注依据bfaeebe6且待独立复核，不改守卫逻辑、不写独立PASS。本SOURCE包含该孤立审计并重跑该门rc0；进集成时由集成席补真实复核PASS坐标。该审计提交与产品提交分离，授权原文在evidence/AUDIT-AUTHORIZATION.json。
- 运行期活动事实仅内存4096／当前连接（当前样本引用优先保留）；超过256明细闭集不全显示未知，这是观测上限，不代表丢信。未部署，旧版helper不因此自动升级；部署时Hub／helper／View版本兼容顺序须由发布席确认。旧View忽略projection_seq时，同seq投影可能等到下个新helper采样才呈现，不影响持久投递。

独立复核另派，候选不作自验收。

补核：tasks证据坐标10项全部可git cat-file读取；任务更新后在802984db再次OpenSpec all strict90/0，原始日志见evidence/gates/post-tasks-strict。SOURCE后所有路径均为docs/openspec，未改产品字节。
