# 中间源码2fe历史记录，非最新交件锚

# S-INJECT-SAFETY 延迟阻断返工候选

依据 opus50tc2k.zzc 针对独立复核 `5ea75e96` 的返工派单，期限2026-12-02T06:00Z。原分支 `coder56solzzc/inject-safety-20261201`，不改写已推历史。原 `f0701a0c` 仍为祖先；先快进纳入已单独交付的启动保护followup `d636d38a`，再追加本轮修复。PM接入候选已交且冻结，本轮只做本返工；无部署、main推送或制包。

最终产品及常驻测试 SOURCE `2fe826834cf5015703afec14c23e8f5fc3996ca6`，tree `cc18c1f8ff75af03018f045085debb9cf7dbab6d`。此前 `e6b9d1bb` 是本轮中间源码，其门单独保存，不拿来代替最终2fe的全量门。

## 改了什么

1. Hub在helper available和已授权View写页注册/释放时，后台发送该连接epoch、递增version和active布尔值；不传草稿、光标或正文。页面只上报是否非空/正在IME。旧页没带active时保守按有活动处理，不放宽旧页权限。多页取或，空邻页不能隐藏另一页草稿；过期writer不计活动。helper丢弃旧epoch和乱序提示。
2. helper在无View/无输入活动、空View时，`begin`只建立本地快路径事务，不发prepare/commit、不等grant；仍在实际写入前验证当前连接，仍走原业务写锁和模态守卫。连接丢失一律保留投递。原有 `wait_for_web_idle` 和150ms提交等待没有删除，不以撤掉旧安全等待冒充快路径。
3. 有草稿继续原prepare/prepared/grant屏障，清空、注入、成功一秒提示、原文/光标恢复及排队编辑不变。活动提示传输间隙若有人开始输入，快路径根本不读写View的本地textarea，文字仍留原页，不能与CLI投递拼接。发前真实CLI模态/直接终端草稿检查继续独立执行。
4. tmux屏幕与光标读取共用 `time.monotonic()+0.18` 总预算，第二次只用剩余时间；超时/错误返回 `input_unknown`，不把未知当空、不强行注入。Python subprocess超时包括终止/回收子进程，调度/回收本身可能有毫秒级尾差，180ms是命令执行预算，不声称操作系统能硬实时调度。
5. View输入事件即时更新活动；在途注册完成时若布尔值已变化，补报最新值。发送后程序清空也派发input，IME结束刷新，恢复草稿沿原input事件；pagehide在禁用前尝试keepalive释放写页租约。正常空页无需每条投递等待HTTP注册。离页释放丢失时依原writer租约到期清理，保守状态不会越过草稿保护；断网不能承诺立即获知浏览器已经关闭。

## 代码与测试入口

- `internal/m8/injection_safety.go`：后台提示、当前认证连接、写页授权与多页活动合并。
- `tools/sessionhelper/sessionhelper/injection_safety.py`：空闲本地快路径、epoch/version以及发前CAS。
- `tools/sessionhelper/sessionhelper/cli.py`：屏幕/光标共用180ms预算。
- `view-service/renderer-canary-sse.html`：输入活动上报、发送/IME/离页收尾。
- 常驻 `test_inject_safety`：无View/空View/草稿三态begin与实际inject延迟、过期提示、快路径断连、真慢子进程超时未知；原模态、独立提交、FIFO保持。
- `TestInjectionSafetyBackgroundActivityHints`：真实Hub/WS上无页false、空页false、草稿true、空邻页不覆盖、释放false、租约过期false和递增版本；原完整屏障/授权/代际测试照跑。
- 双引擎 `renderer-inject-safety-regression.js` 在原保真/编辑/一秒提示/代际/只读/邻页/启动租约格外，断言空页false、草稿true和控制消息不含草稿。

## 延迟测量方法

`tools/verify-inject-safety-latency.py` 从冻结基线 `edb83a8345e4599caf938b65c36b38e453fdd9fd` 提取**原inject_text函数AST**，在同一真实PTY或tmux合成echo CLI和同一适配器上，与候选交替先后次序配对，每模式每状态20轮。保留基线原有等待；每轮候选减基线求额外耗时，保留全部样本再算中位/p95，不能拿两次独立总分位相减。活动状态用确定性当前epoch提示设定；实际Hub提示传输由上述真实WS测试单独验证，不把此基准声称为现网端到端分位数或真实模型推理耗时。

| 模式 | 状态 | 配对轮数 | 基线总时长p50 ms | 候选总时长p50 ms | 额外p50 ms | 额外p95 ms |
| --- | --- | --- | --- | --- | --- | --- |
| pty | no-view | 20 | 250.279 | 250.393 | 0.103 | 0.158 |
| pty | empty-view | 20 | 250.265 | 250.377 | 0.103 | 0.155 |
| tmux | no-view | 20 | 157.197 | 163.196 | 5.648 | 10.580 |
| tmux | empty-view | 20 | 157.028 | 161.904 | 4.655 | 7.191 |

上述测量为最终2fe源码，原样本见observations/inject-safety-rework-final-latency-20261201/RESULTS.json.gz。PTY总耗时还包含pexpect已有发送间隔，tmux保留两次抓屏/光标进程，这些都按原样测量。没有宣称CPU开销严格为0；派单约束的新增控制往返等待已移除。

## 证据与失败纪律

所有轮次START/RUN/df/raw无损gzip保存于 `rework-evidence/gates/{phase}/{label}/`，`RUN-INDEX.json`列明源码、dirty、起止、rc及工作树状态，最终2fe为isdeliver；中间e6为isfinal，开发诊断为isrework。各矩阵/测量样本、真实CLI合成画面、浏览器receipt独立保存并附SHA256SUMS。旧结果和无效/失败轮次不被最终绿覆盖。

此前复核缺WebKit的情况不在本轮安装系统包；本机复用已有WebKit26.6审计wrapper/依赖，receipt会披露wrapper及实际引擎版本。全量runner不选格运行，等实际结束再写结论。

真实CLI补跑遇到Codex0.172 PTY未出现预期登录模态、停留欢迎/普通输入页，断言 `IS_REAL_CLI_MODAL_CLASSIFICATION` 失败，keys_attempted=0；不据此说守卫已经拒绝一个实际并未出现的模态。保存画面和原rc1，后续复跑单独列出。原已有真CLI证据和本轮新源码上的结果按来源区分；登录/启动模态不声称是运行期权限确认弹框。

本报告仅交候选，独立复核另派；最终tip/tree/ls-remote原行见交件信，避免提交号自引用。

## 已结束的最终源码读数

- `test_inject_safety` 16例rc0，含真实tmux合成CLI和真实超时子进程。
- Hub两项具名回归rc0（真实本地Hub/WS）；活动提示不携带草稿内容，原写页授权与完整屏障仍通过。
- 12/12撤修业务红：原9刀加 idle-fast、draft-fast-bypass、tmux-budget。逐刀锚、命令、源码、具名业务断言和原始输出见矩阵。空闲刀红在 `IS_IDLE_NO_GRANT_ROUNDTRIP`，草稿快放刀红在 `IS_DRAFT_REQUIRES_PREPARED`，预算刀红在 `IS_TMUX_CONFIGURED_BUDGET`。未将编译或依赖错误算红；使用-B防止同尺寸源码变更复用旧字节码。
- 真CLI首次补跑4/5、rc1，失败画面和原因边界见前文；同一最终源码不改产品重放rc0，5/5：Codex0.172.0、Claude Code2.1.215各tmux/PTY，另Codex真tmux人工草稿。四个模态格keys_attempted=0。重放未改变12秒等待或匹配规则，不把重放成功抹掉前次未产生预期模态。具体为何该轮停在欢迎画面未进一步定死。
- OpenSpec all strict rc0，74 passed/0 failed。

完整run-build-tests与全量浏览器receipt将在实际结束后填写，不把RUNNING写成通过。

中间源码e6的完整门有一轮rc1：codex profile中 `test_claude_stream_json_user_frame_boundary_counts_zero_one_two` 等guide consumed超过既有2秒。该driver路径本轮未改；不将其直接归因为机器负载，也不放宽原断言，完整原日志保留在isfinal/canonical-build。最终2fe完整门重新运行，两profile的1372＋12各1384项已完成，完整门以最终结束状态为准。

最终2fe完整run-build-tests rc0，起止 2026-12-01T09:30:21.799559+00:00 ～ 2026-12-01T09:41:58.162665+00:00；Claude/Codex各1384＝1372＋12，inventory101，末行BUILD_TESTS_OK helper_profiles=2 python=27 shell=2。启动及结束工作树状态均空，官方go1.22.2、allowlist环境和显式SOURCE；原中间失败仍留。

新增字段为已协商输入保护连接上的内部可选控制，不改VERSION/数据库。本功能需Hub、View和helper同组集成核验；旧页没有active字段时保守走屏障。不把新helper搭旧Hub的组合算作本轮快路径或草稿事务验证。
