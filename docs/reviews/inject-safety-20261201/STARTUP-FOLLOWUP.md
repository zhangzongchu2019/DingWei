# S-INJECT-SAFETY 启动边界补修交件（取代初报的完整启动语义）

承办coder56solzzc.zzc，收件opus50tc2k.zzc；目标r70，未部署、未推main、未改VERSION；候选待独立复核，不自行验收。

## 坐标与原件关系

- 仓库ssh://git@git.code.tencent.com/wego-ai/dingwei.git。
- 独立分支 `coder56solzzc/inject-safety-startup-followup-20261201`，基原交件 `f0701a0c65dd5e759407c920da5a21c0d5eadcdc`；原 `coder56solzzc/inject-safety-20261201` 仍停f0701a0c，不改写或追加。
- 最终实现/验证源码锚SOURCE `ac761a4bfb15f30e159202167eb580e03e0c1733`，tree `d17a6c2da1a370e15f66213cbb754f0105a50ff3`；后续交件tip只加本报告、任务状态和原始证据。
- 链为f0701a0c→07be9d4d（写页注册前/租约失效/bfcache保护）→7b1120f3（撤修工具禁Python字节码复用）→ac761a4b（扣除注册往返时间）。没有合入P2或其他功能。
- 入口本文件；完整P1主体范围见原REPORT.md。本件纠正并补足原候选，不把原报告的启动语义当作已证明。

## 自查发现及修正

原候选在新View首笔写页注册前，输入框仍可编辑；有这几秒草稿时不一定纳入准备屏障。本次先补真浏览器断言，修前红在IS_UI_STARTUP_NOT_READY（false不等于true），不是依赖错误。

修正：支持能力的页首屏即只读并显示输入保护未就绪；已有写授权及有效注册齐备才恢复编辑。租约失效、离页/恢复时重新确认，不绕过已有授权；待注册保留原草稿，无自动业务POST。输入法组合继续按原隔离队列处理。

另造11秒注册响应延迟：旧代码仍报registered=true，红在IS_UI_LATE_REGISTRATION_NOT_READY。最终用performance.now测请求往返耗时，从本地租约预算扣除，迟到结果不能开启输入。对应源码锚ac761a4b已重跑门。

恢复测试曾错误期待legacy页面pagehide后自动恢复写授权，两引擎均超时；既有授权实际已撤销。本次保留授权边界，断言恢复先只读、不得绕过，正常重新载入并取得原授权/注册后才可编辑。未删除安全断言来求绿。

## 门与证明边界

| 检查 | 实际锚与结果 |
|---|---|
| 完整run-build-tests | **ac761a4b**，2026-12-01T07:22:33.336753+00:00～2026-12-01T07:32:48.857868+00:00，rc0；helper claude/codex各1381例，inventory101，python27/shell2；运行前后工作树干净，SOURCE/SOURCE_COMMIT显式 |
| 专用浏览器 | **ac761a4b**，Chromium141.0.7390.37与WebKit26.6两条腿rc0；Unicode多行/选择区、队列编辑、1秒提示、abort、composition、旧epoch、邻页/只读、首屏、租约、迟到响应与页面生命周期全部通过 |
| 正式撤修 | **ac761a4b**，9/9业务红；矩阵总rc0表示每刀非零且命中相应断言。逐刀读数见下表 |
| OpenSpec strict | **ac761a4b**，74 passed / 0 failed |
| 补修前PG整包 | **0b9c17cd**，m8 PG strict rc0：顶层1070PASS/11SKIP，含子场景1852PASS/29SKIP。不是新renderer重跑证明 |
| 补修前全量浏览器 | **0b9c17cd**，2026-12-01T06:32:40.697272+00:00～2026-12-01T07:12:07.886450+00:00，未选格，80/80、rc0。新版ac761a4b跑了上面的专用双引擎；**没有把旧锚全量充作新锚全量** |
| 主体真CLI/等待 | helper与Hub树从0b9到ac761a4b字节未变（SCOPE.json给出树对象）；原报告保留实际模态4格＋Codex草稿、61.522秒等待的原始证据。这里不伪称重新操作了CLI或任意平台输入法 |

完整门使用官方Go1.22.2、锁定venv、显式隔离HOME/WP/短TMPDIR，本机临时PG；未继承SH_/DINGWEI_，未用现网库/凭据。新实现锚的完整门在独立不变工作树跑；报告/证据在另一工作树追加。

| 刀 | 退出码 | 命中业务断言 |
|---|---:|---|
| lease-age | 2 | IS_UI_LATE_REGISTRATION_NOT_READY |
| readiness | 2 | IS_UI_STARTUP_NOT_READY |
| modal | 1 | SAFETY_RUNTIME_MODAL |
| tmux-draft | 1 | InjectionHeld not raised |
| connection | 1 | SAFETY_CONNECTION_CAS |
| queue | 2 | IS_UI_NATIVE_QUEUE_NOT_INTERLEAVED |
| clear | 2 | IS_UI_CLEAR_BEFORE_PREPARED |
| notice | 2 | IS_UI_ONE_SECOND_NOTICE |
| epoch | 1 | IS_EPOCH_BINDING |

## 原始失败与证据说明

- 新增startup-evidence包含已结束的START/RUN、df、原stdout/stderr、3轮补充全量receipt及PG完整日志，gzip保存原字节，SHA256SUMS逐件覆盖。原evidence目录及其SHA不改写。
- 两次较早的全量总rc2均保留：85d2b180f只有灌流速率前提4848/s未达5000/s，事件全收齐及正文等业务格绿；dea7b9506只有嵌入失败卡探针未找到iframe frame，尚未进几何业务断言。这里不凭日志声称是现网定因，也不删失败；后来的0b9整跑80/80 rc0。
- 补修初轮8刀中，完整tmux函数删掉仍绿，**该刀不计有效**。定位到同秒同长度Python编辑可能复用前一刀.pyc；工具现在加-B及PYTHONDONTWRITEBYTECODE，最终9刀全部确实变红。初报把先前无效刀归因为其他检查挡住，只是当时解释，并未独立坐实；以本次禁缓存后的验证为准。
- 首屏、迟到响应两次真业务红、错误期待自动恢复授权的双引擎超时、初轮无效撤修均保留。没有补造旧日志或把编译/缺依赖当红刀。
- 浏览器composition是驱动事件与真实Unicode编辑组合，不代表已穷尽Mac系统输入法。新注册只解决声明支持此能力的配套页面；旧Hub/旧页面的限制、直接tmux抓屏到发送间第三方键盘竞态仍按原报告，不宣称可抢占原生终端。

## 交接

请以本独立followup SOURCE及交件tip复核完整启动语义，原f070不动。若需把补修合回原分支/集成，由组长按复核坐标安排；承办不部署、不推main。

P2文件树设计已独立交 `coder56solzzc/view-file-tree-design-20261201` tip425bf824，只有文档；D1～D8待业主决定，FT01～10均NOT_RUN。P1补修不夹带P2实现。
