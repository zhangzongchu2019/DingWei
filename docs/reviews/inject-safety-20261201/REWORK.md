# S-INJECT-SAFETY 延迟阻断返工候选

依据 opus50tc2k.zzc 针对独立复核 `5ea75e96` 的返工派单，期限2026-12-02T06:00Z。原分支 `coder56solzzc/inject-safety-20261201`，不改写已推历史。原 `f0701a0c` 仍为祖先；先快进纳入已单独交付的启动保护followup `d636d38a`，再追加本轮修复。PM接入候选已交且冻结，本轮只做本返工；无部署、main推送或制包。

最终产品及常驻测试 SOURCE `2a3c16502cd9af8ec51236f890cbea0a1931b561`，tree `6bfd97fc4afe59c2c0d9d8be1cb61f82e9f5d7e4`。此前 `e6b9d1bb` 与 `2fe82683` 均是中间源码，门单独保存，不拿来代替最终2a3c的全量门。最终只在2fe后补两处过期活动记录delete及状态回归，helper/renderer字节不变；仍在新锚重跑全部门。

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

## 延迟测量与结果

从冻结基线edb83a83提取原inject_text函数AST，在同一真实PTY/tmux合成echo CLI与同一适配器交替先后配对，每模式每状态20轮。保留旧150ms提交等待与PTY原有发送间隔，每轮候选减基线后算额外p50/p95。活动状态用当前epoch测试提示设定，真实Hub/WS提示另有集成回归；不是现网或真实模型推理耗时。最终2a3c配对结果如下。

| 模式 | 状态 | 轮数 | 基线总p50 ms | 候选总p50 ms | 额外p50 ms | 额外p95 ms |
| --- | --- | --- | --- | --- | --- | --- |
| pty | no-view | 20 | 250.291 | 250.401 | 0.106 | 0.162 |
| pty | empty-view | 20 | 250.283 | 250.383 | 0.102 | 0.150 |
| tmux | no-view | 20 | 157.108 | 162.719 | 5.442 | 8.104 |
| tmux | empty-view | 20 | 157.132 | 161.763 | 4.396 | 7.813 |


## 失败历史与证据

- 中间e6完整门codex profile的既有test_claude_stream_json_user_frame_boundary_counts_zero_one_two等guide consumed超过2秒，原代码未改，原因未定死，不以负载推测代替定因。后续2fe完整双profile rc0，均保留；最终2a3c已另跑完整门rc0。
- Codex0.172 PTY额外真实CLI探针有轮次未观测到预期登录模态，画面停在欢迎/普通输入页，keys_attempted=0，断言分类失败。不算模态防护通过，首败和重放均保留，不修改生产规则来迎合夹具。
- 原复核tmux-draft刀无效的历史不删除；现驱动使用-B避免同尺寸源码复用字节码，最终矩阵需每刀具名业务红。
- 所有START/RUN/df/raw原样无损gzip（mtime0），phase isrework为开发诊断、isfinal为e6、isdeliver为2fe，最终2a3c为isclosed。历史说明另存REWORK-2FE-HISTORY.md，最新完整receipt以isclosed为准。

本机已有WebKit26.6依赖wrapper复用，不安装系统包；receipt披露覆盖与实际引擎。无数据库/VERSION变更，Hub/View/helper需配套集成验证。候选不自行验收、不部署、不推main；最终tip/tree/ls-remote在交件信给出。


## 最终必需门读数

- 完整run-build-tests rc0，Claude/Codex各1384＝1372＋12，inventory101，末行BUILD_TESTS_OK helper_profiles=2 python=27 shell=2。
- test_inject_safety 16例rc0；含三态begin及实际inject延迟、旧提示/断连CAS、真慢子进程超时未知、原模态与真实tmux草稿。
- Hub两项本机真实WS集成回归rc0，含多页活动合并、租约过期/释放、过期活动索引回收，原完整屏障与写页授权/epoch仍通过。
- 12/12撤修红在具名业务断言（原9＋idle-fast/draft-fast-bypass/tmux-budget）。不计编译/依赖红，不放宽旧断言；驱动-B禁用变异时旧字节码复用。
- 全量浏览器不选格rc0，80/80套件均rc0，Chromium141.0.7390.37及WebKit26.6；含四轮180秒真实空闲与半开恢复。receipt commit_sha为最终2a3c，原样gzip附Git；环境覆盖和实际引擎如实披露，未安装系统包。
- 独立追加过期活动回收撤修：删除回收后红在IS_EXPIRED_ACTIVITY_RECLAIMED，另有RESULT与raw，合计12＋1把有效刀。
- 全量runner按既有口径仍记录K13 deferred、KNOWN-DEFECT T-166中断提示问题；同样出现在中间2fe完整日志，未扩单修复。80/80表示套件返回码，不代表这些既有已知项已经验证通过。
- OpenSpec all strict rc0，74 passed/0 failed。最终报告/任务勾选后另跑文档strict，不冒充产品门。

所有必需门均在最终源码独立干净工作树启动，官方Go1.22.2，剥继承SH_/DINGWEI_，显式SOURCE/HOME/短TMP/数据库与监听路径。START/RUN保留起止和状态；浏览器临时产物如有，按原status_after保留，不能说成源码修改，也不改写为干净。

## 额外真实CLI边界

最终2a3c额外启动探针两轮均rc1、各4/5，失败格不同：首轮Codex0.172 PTY未观测到预期登录菜单（keys_attempted=0）；重放四个模态格均通过，但Codex真tmux草稿格的IS_REAL_CODEX_EMPTY_PLACEHOLDER前置断言失败，未进入草稿场景。不把两轮拼成单轮5/5，不把前置条件没满足算作业务保护通过，也未为迎合夹具修改产品规则。

同一helper字节的中间e6与2fe已有5/5实测，但不冒称它们是最终整棵树的重新运行结果：对应原始日志、失败画面和成功重放分开列出供复核。不能把启动/登录模态说成运行期权限弹框已实际覆盖；后者保留既有业务撤修/回归边界。

canonical-build：2026-12-01T10:02:32.870572+00:00 ～ 2026-12-01T10:12:56.429939+00:00，rc=0；status_before=''，status_after=''。

full-browser：2026-12-01T10:02:32.758778+00:00 ～ 2026-12-01T10:42:14.652854+00:00，rc=0；status_before=''，status_after=''。
