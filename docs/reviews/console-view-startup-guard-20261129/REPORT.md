# S-CONSOLE-VIEW-STARTUP-GUARD-20261129 候选交件

Console在View未就绪时等待30秒，随后在该页签显示可见失败及「重新加载」。超时不会导航或发送业务请求；用户显式重试后只替换目标iframe与instance。未保存内容、附件或已监测的未确认操作会阻止重载并保留现场。原iframe探针另有独立提交。

仓库wego-ai/dingwei；分支`coder56solzzc/console-view-startup-guard-20261129`；基`3ee430cfc95f11b1543e060eb227d0e4793241aa`。整门固定源码`b5a3816d3e4b50e44e5eb3d62408b9a1e04e1950`，tree`db458efebff6d18dae4075455fedf3e53d647167`。最终交件tip见Git/交件回执；其后仅追加报告/证据及OpenSpec任务收口，运行时、测试、runner、依赖与固定源码逐字节相同。

目标r69，不并r68、不部署、不改VERSION/helper/协议/数据库；r68-v2及三个冻结分支未动。现网触发因素VDS-O1继续开放，本件守卫不依赖某个网络假设。

## 实现与边界

- 产品只改`internal/m8/console_auth.go`。父页复用现有`dw-view-refresh/v1 ready`，校验origin、当前iframe WindowProxy及当前随机instance；未收到ready才按期限判失败。`load`、请求状态、CSP事件均不是判据。
- arm/complete/retry/setup分别约在728/737/769/783行（固定源码）；CSS显式明暗配色，不透明、文字对比度≥4.5。切换只显示当前页提示，不改src或重置期限，不切走用户当前页。
- 重试检查当前map条目、失败/就绪状态；目标输入、附件、表单差异或PWA监测的pendingWrites存在时先拒绝。否则释放该目标旧mux订阅，创建新iframe与nonce，替换原位，保持离线pointer-events和可见性。五邻页的iframe/文档、草稿保持不变。
- 有效迟到ready可以撤提示而不重载。旧source/instance不能清新实例状态；关闭/离页清timer，BFCache恢复只为仍等待的条目重启期限。守卫不授权写入，不自动发送或重放input/control；新文档自身既有page/capability/feed鉴权流程保持。
- 页面必须载入本版Console才能获得守卫；不会给长驻r66文档自动注入代码。浏览器挂起或父页JS阻塞时，timer只能在恢复调度后运行，不将30秒宣称为跨浏览器墙钟SLO。

## 期限依据与里程碑

复用既有ready，不新增「boot」消息。renderer startApp先更新时钟，等待事件流最多2.1秒、首历史2.1秒、初status含JSON解析5秒；页身份恢复拒绝后重建最多5+5秒，capability5秒。单条初始控制流预算合计24.2秒，30秒余5.8秒，等待组长复核确认取值。

ready发生在首次状态/身份尝试结束之后；状态读失败但已有明确「资源暂不可用」等子页提示时，仍可ready，避免把可见的资源故障误报成文档未启动。30秒不是网络读取超时，也不要求失败的资源读假装成功。

## 四档与五邻页

原Go Console handler、仓内renderer与隔离TLS HTTP/2夹具，Linux/Chromium141及WPE WebKit26.6。内部状态/历史/授权为合成，不冒充Mac或生产完整鉴权。每档五个正常邻页实际填入未发送草稿；验证其文档timeOrigin、草稿值不变，目标恢复仍只读。新脚本注册两腿，runner实际清单main74+2=76，未合入r68独有两套。

| 场景 | Chromium | WebKit | 判据 |
|---|---:|---:|---|
| HTML截断 | 绿 / 30795ms | 绿 / 31167ms | 期限后失败可见，显式重试恢复 |
| CSP拦inline | 绿 / 30717ms | 绿 / 31169ms | 期限后失败可见，显式重试恢复 |
| iframe从不导航 | 绿 / 30650ms | 绿 / 31005ms | 期限后失败可见，显式重试恢复 |
| 导航延迟1.2秒 | 绿 / 1765ms | 绿 / 2124ms | 无误报，正常就绪 |

前三档均按真实30秒墙钟等待，不使用虚拟时钟；超时前后原src不变，显式点击后新nonce/新导航恢复。CSP格另模拟目标残存草稿，点击不能清空/导航，清理草稿后才可重载。第四档记录整个等待期间提示可见历史，不能仅因最后隐藏就算无误报。每档检查所有请求HTTP/2、没有守卫发出的业务POST、关闭目标删除其提示。

## 撤修与对照

| 对照 | 读数 | 红点 |
|---|---|---|
| 固定3ee基线四档 | rc1；前三红，延迟绿 | 期限后没有可见失败 |
| 去守卫 | rc1；3格红 | 三档期限后没有可见失败 |
| 去source校验 | rc1；1格红 | 错误ready提前解除守卫 |
| 去origin校验 | rc1；1格红 | 错误ready提前解除守卫 |
| 去instance校验 | rc1；1格红 | 错误ready提前解除守卫 |
| 去草稿保护 | rc1；1格红 | 草稿存在时src改变 |
| 重试不导航 | rc1；1格红 | 目标身份DOM不能恢复，等待超时 |
| 透明失败遮罩 | rc1；1格红 | 背景不透明断言 |

去掉守卫后三档均明确红在「期限后没有可见失败」；移除来源/实例门会错误接受伪造ready并导致同一业务断言红。移除草稿检查红在src不应改变；不真实导航的刀红在目标身份DOM未恢复的等待检查，不是依赖或编译失败。透明背景刀红在不透明度；所有负例原始日志保留。

## 原探针独立提交

`55ff3b79158ef624c620c7c4b8f5f0694c811fdc`只改原探针及任务记录：等待iframe真正提交/View路径、文档结束加载并有renderer DOM后，重取当前Frame；保留原几何、配色与授权断言，不加固定sleep。`f237bee24`为此前守卫实现，`b5a3816d3`为主题可读性修正。

1.2秒文档延迟夹具：固定3ee原探针0/3 rc1，均为原「没找到frame」；新探针3/3 rc0。延期装置只延迟测试HTTP服务器的View文档响应，不改产品或断言。两轮源码/原始日志/精确命令见证据。该测试竞态不被当作生产VDS-O1原因。

## 整门与跳过

| 门 | 源码/读数 | 证据 |
|---|---|---|
| run-build-tests | rc0；helper claude/codex各1368；Python27文件、shell2 | accepted-positive/candidate/build-final |
| m8＋cmd/workpulse整包PG strict | 候选与3ee均2176 pass /37 skip /0 fail事件；顶层1267/19；rc0 | PG-SKIP-DIFF.json及两轮原日志 |
| SKIP双向差集 | 候选独有0、3ee独有0，37项条件逐名保留 | PG-SKIP-DIFF.json |
| 全量浏览器runner，未选格 | 76/76 rc0，含新增Chromium/WebKit两腿；固定b5源码、首尾clean | BROWSER-RECEIPT.txt、accepted-positive/candidate/browser-final |
| OpenSpec全部strict | 71通过、0失败，rc0；任务收口后再跑仍71/0 | accepted-positive/candidate/strict-final、post-docs/strict-delivery |
| iframe探针延迟1.2秒 | 3ee 0/3 rc1；修后3/3 rc0 | baseline/base/iframe-delay-before-final及accepted-positive/candidate/iframe-delay-final |

PG用专用临时数据库，`HUB_TEST_PG_STRICT=1`、`HUB_TEST_PG_SKIP_OK=0`、短TMPDIR；两个完整包，无-run过滤。SKIP逐名、条件及对3ee双向差集见PG-SKIP-DIFF.json；保留父/子测试总数及顶层计数，不混淆package完成事件。

浏览器全量未选格，包含已注册Chromium与WebKit腿，不宣称每个历史脚本都独立支持两引擎。实际运行库：Chromium Playwright1.56.1/141，WebKit Playwright1.63.0/WPE26.6；使用既有用户态libxslt/GIO封装，无系统包安装。Node22.23.1、Go1.22.2、Python3.12.3、OpenSpec1.16.0。

所有启动Hub/helper的子进程使用允许列表环境，剥继承SH_/DINGWEI_；HOME、WP_DB_PATH、WP_ADDR和WP_INTERNAL_ADDR显式隔离。源码、临时key/state不打包上传；证据无真实凭据/env。

## 如实保留的开发失败

- 初版夹具错误地取第一个邻页提示、提前绑定about:blank Frame，以及解除拦截时旧导航先自行完成，造成无效失败；修正夹具后业务格重跑，旧日志保留，不冒充产品红。
- 最初无守卫基线的正常格错误地要求存在五个新guard节点，不适用于旧版；最终基线四档已修为前三红、第四绿。
- 目视发现新遮罩误用Console未定义--bg，暗色不可读。这是实际产品问题：主动停止旧SOURCE55候选三门（143/-15/-15），全部保留，不作为最终门。补不透明/对比度断言并修显式配色后，以干净新SOURCE重跑候选全部门；基线PG不受影响。
- 首个WebKit截图包装碰到已有引擎Proxy导致递归，是采图装置失败；正式WebKit四档本身可启动且通过。改成包装模块返回值后成功采图，不改产品或断言。
- 清单口误78已纠正：实际base74+新2=76，完整runner未选格，未合r68。

原始stdout/stderr按原字节gzip，INDEX记录原始长度/摘要与压缩件摘要，不清理空白、不补造缺失读数。明暗截图为本地合成，旧不可读图与修正后图分开保存。任务到此为作者候选交件，独立复核和r69发布由组长另行安排。

## 复核入口与证据完整性

所有相对证据路径均在本目录`evidence/`下。`evidence/RESULTS.json`列最终四档/负例的逐格读数，`evidence/INDEX.json`列每个原始件长度/SHA256及gzip摘要；`evidence/SOURCE-FILES.json`固定运行输入。`SHA256SUMS`覆盖本报告与本目录全部证据（不含自身）。解压raw.log.gz得到未裁剪stdout/stderr。development明确保留主动取消/装置失败，不能作为最终门通过。

复现命令原文及隔离环境说明在每个START.json；运行器`evidence/harness/run-isolated-gate.py`为本机路径快照，独立复核需将工作树、工具路径重绑定到自己的隔离环境，不要求依赖作者本地/tmp。新增回归可用`node view-service/console-view-startup-regression.js --engine chromium`或`--engine webkit`；完整浏览器仍用`python3 tools/run-browser-regressions.py --receipt <path>`且不选格。负例参数及确切命令同START.json。
